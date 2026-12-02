package clientcmd

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/client"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/dustin/go-humanize"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

const createExample = `  embrr create --ttl 1h < token.txt
  pass show db/prod | embrr create
  embrr create --file id_ed25519 --text 'passphrase is in the vault' --ttl 3d
  url=$(embrr create --file report.pdf --quiet)`

const createLong = `Encrypt text and/or one file, upload it, and print the share link.

With no --text and no --file, the text is read from stdin when stdin is not a terminal. With
--file, stdin is read only for --text -. Text is taken byte for byte, so the newline that echo and
most editors add stays in the secret: use printf or echo -n to leave it out.`

type createOptions struct {
	text   string
	file   string
	ttl    string
	lang   string
	quiet  bool
	asJSON bool

	// textSet is true when --text was given, even as an empty string.
	textSet bool
}

type createResult struct {
	Schema     int    `json:"schema"`
	ID         string `json:"id"`
	URL        string `json:"url"`
	ExpiresAt  string `json:"expiresAt"`
	TTLSeconds int64  `json:"ttlSeconds"`
	HasFile    bool   `json:"hasFile"`
}

func (a *App) commandCreate(g *globalFlags) *cobra.Command {
	command := &cobra.Command{
		Use:     "create",
		Short:   "Encrypt and upload a secret, print the share link",
		Long:    createLong,
		Example: createExample,
		Args:    noArgs,

		ValidArgsFunction: cobra.NoFileCompletions,
	}

	opts := &createOptions{}

	command.Flags().StringVar(&opts.text, "text", "", "text to share, or - to read it from stdin")
	command.Flags().StringVar(&opts.file, "file", "", "file to share, one per secret")
	command.Flags().StringVar(&opts.ttl, "ttl", "", "how long the secret lives, like 30m, 24h or 3d (default: the server's)")
	command.Flags().StringVar(&opts.lang, "lang", "", "language of the recipient's page, like en or pt-BR")
	command.Flags().BoolVar(&opts.quiet, "quiet", false, "print only the link")
	command.Flags().BoolVar(&opts.asJSON, "json", false, "print the result as one JSON object")
	noFileCompletion(command, "text", "ttl", "lang")

	command.RunE = func(cmd *cobra.Command, args []string) error {
		opts.textSet = cmd.Flags().Changed("text")

		if opts.quiet && opts.asJSON {
			return usagef("--quiet and --json both decide the output, pick one")
		}

		return a.runCreate(cmd.Context(), g, opts)
	}

	return command
}

func (a *App) runCreate(ctx context.Context, g *globalFlags, opts *createOptions) error {
	server, err := a.resolveServer(g)
	if err != nil {
		return err
	}

	var ttl time.Duration

	if opts.ttl != "" {
		if ttl, err = parseTTL(opts.ttl); err != nil {
			return err
		}
	}

	// A placeholder id and key make the link builder check the server URL and the language alike.
	if _, err := secret.NewLink(server, strings.Repeat("0", secret.IDSize), secret.Key{}, opts.lang); err != nil {
		return usagef("invalid --lang '%s': use a language tag like en or pt-BR", opts.lang)
	}

	readStdin, err := a.wantsStdin(opts)
	if err != nil {
		return err
	}

	api := client.New(server, buildinfo.Version)

	cfg, err := api.Config(ctx)
	if err != nil {
		return apiError(err, "could not get the server's limits")
	}

	if ttl > 0 {
		if err := checkTTL(ttl, cfg.TTL); err != nil {
			return err
		}
	}

	// The largest envelope is the blob limit less what the encryption adds.
	maxEnvelope := cfg.MaxSecretSize - secret.Overhead

	envelope, err := a.buildEnvelope(opts, readStdin, maxEnvelope)
	if err != nil {
		return err
	}

	data, err := envelope.Encode()
	if err != nil {
		if errors.Is(err, secret.ErrInvalidEnvelope) {
			return usagef("%s", strings.TrimSuffix(err.Error(), ": "+secret.ErrInvalidEnvelope.Error()))
		}

		return errors.Wrap(err, "could not encode the secret")
	}

	if int64(len(data)) > maxEnvelope {
		return errSize(int64(len(data))+secret.Overhead, cfg.MaxSecretSize)
	}

	key := secret.NewKey()

	blob, err := secret.Seal(key, data)
	if err != nil {
		return errors.Wrap(err, "could not encrypt the secret")
	}

	created, err := api.Create(ctx, key.AccessToken(), blob, ttl)
	if err != nil {
		return apiError(err, "could not upload the secret")
	}

	link, err := secret.NewLink(server, created.ID, key, opts.lang)
	if err != nil {
		return errors.Wrap(err, "could not build the share link")
	}

	if ttl == 0 {
		ttl = time.Duration(cfg.TTL.Default) * time.Second
	}

	return a.printCreated(opts, link, created, ttl, envelope.File != nil)
}

// wantsStdin decides whether the text comes from stdin, and refuses the calls that have no input.
func (a *App) wantsStdin(opts *createOptions) (bool, error) {
	if opts.text == stdinMarker {
		return true, nil
	}

	if opts.textSet || opts.file != "" {
		return false, nil
	}

	if a.InTTY {
		return false, usagef("nothing to share: pass --text or --file, or pipe the text to embrr create")
	}

	return true, nil
}

func checkTTL(ttl time.Duration, limits client.TTLConfig) error {
	min := time.Duration(limits.Min) * time.Second
	max := time.Duration(limits.Max) * time.Second

	if ttl < min || ttl > max {
		return usagef("--ttl %s is outside what this server allows: at least %s, at most %s", formatTTL(ttl), formatTTL(min), formatTTL(max))
	}

	return nil
}

func errSize(size, limit int64) error {
	return errors.Errorf("the secret is %s, more than the %s this server takes", humanize.IBytes(uint64(size)), humanize.IBytes(uint64(max(limit, 0))))
}

// buildEnvelope gathers the text and the file, refusing what is over maxEnvelope before it is read
// whole where it can tell.
func (a *App) buildEnvelope(opts *createOptions, readStdin bool, maxEnvelope int64) (secret.Envelope, error) {
	text := opts.text

	if readStdin {
		// One byte past the limit is enough to know it is over.
		data, err := io.ReadAll(io.LimitReader(a.In, maxEnvelope+1))
		if err != nil {
			return secret.Envelope{}, errors.Wrap(err, "could not read stdin")
		}

		if int64(len(data)) > maxEnvelope {
			return secret.Envelope{}, errors.Errorf("the text from stdin is more than the %s this server takes", humanize.IBytes(uint64(max(maxEnvelope, 0))))
		}

		text = string(data)
	}

	if !utf8.ValidString(text) {
		return secret.Envelope{}, usagef("the text is not valid UTF-8, send binary data with --file")
	}

	envelope := secret.Envelope{Text: text}

	if opts.file == "" {
		if text == "" {
			return secret.Envelope{}, usagef("nothing to share: the text is empty")
		}

		return envelope, nil
	}

	file, err := readFile(opts.file, maxEnvelope-int64(len(text)))
	if err != nil {
		return secret.Envelope{}, err
	}

	envelope.File = file

	return envelope, nil
}

func readFile(path string, limit int64) (*secret.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.Wrap(err, "could not open the file")
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, errors.Wrap(err, "could not read the file")
	}

	if !info.Mode().IsRegular() {
		return nil, errors.Errorf("%s is not a regular file", path)
	}

	if info.Size() > limit {
		return nil, errors.Errorf("the file is %s, more than the %s this server takes", humanize.IBytes(uint64(info.Size())), humanize.IBytes(uint64(max(limit, 0))))
	}

	// The limit is read once more than the size, so a file that grew meanwhile is caught.
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, errors.Wrap(err, "could not read the file")
	}

	if int64(len(data)) > limit {
		return nil, errors.Errorf("the file is more than the %s this server takes", humanize.IBytes(uint64(max(limit, 0))))
	}

	return &secret.File{
		Name: filepath.Base(path),
		MIME: detectMIME(path, data),
		Data: data,
	}, nil
}

// detectMIME goes by the extension and falls back to sniffing the content. The media type is kept
// without parameters like charset.
func detectMIME(path string, data []byte) string {
	t := mime.TypeByExtension(filepath.Ext(path))
	if t == "" {
		t = http.DetectContentType(data)
	}

	t, _, _ = strings.Cut(t, ";")

	t = strings.TrimSpace(t)
	if t == "" {
		return secret.DefaultMIME
	}

	return t
}

func (a *App) printCreated(opts *createOptions, link *secret.Link, created client.Created, ttl time.Duration, hasFile bool) error {
	switch {
	case opts.asJSON:
		out, err := json.Marshal(createResult{
			Schema:     jsonSchema,
			ID:         created.ID,
			URL:        link.String(),
			ExpiresAt:  created.ExpiresAt.UTC().Format(time.RFC3339),
			TTLSeconds: int64(ttl / time.Second),
			HasFile:    hasFile,
		})
		if err != nil {
			return errors.Wrap(err, "could not encode the result")
		}

		fmt.Fprintf(a.Out, "%s\n", out)

	case opts.quiet || !a.OutTTY:
		fmt.Fprintln(a.Out, link.String())

	default:
		fmt.Fprintf(a.Err, "%s\n", a.style(green, a.style(bold, "Secret created.")))
		fmt.Fprintf(a.Err, "It can be viewed once and expires %s (%s).\n", created.ExpiresAt.Local().Format("2006-01-02 15:04 MST"), humanize.Time(created.ExpiresAt))
		fmt.Fprintf(a.Err, "Send this link, it holds the key:\n\n")
		fmt.Fprintln(a.Out, link.String())
	}

	return nil
}
