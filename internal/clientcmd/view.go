package clientcmd

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/client"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/dustin/go-humanize"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

const viewExample = `  printf '%s' "$url" | embrr view
  embrr view 'https://example.com/s/Kx7mP2nQa81Z#iZcj...'
  embrr view --output ~/Downloads/ "$url"
  embrr view --output - "$url" > out.bin
  embrr view --peek "$url"`

const viewLong = `Fetch a secret, decrypt it and print it. The server deletes the secret when it hands it over,
so a link opens once. The link is an argument, or comes from stdin.

Text goes to stdout. On a terminal, control characters in it are shown escaped, \x1b, so the
terminal does not act on them. Piped or redirected, the text is byte for byte.

A file is saved with mode 0600, in the current directory under its own name unless --output says
otherwise, and the path is printed on stderr. A file that exists is never overwritten: the new one
gets a number, report (1).pdf, unless --force is set. A name that starts with a dot is saved with
a _ in front, .env as _.env, since it could be a config file another program runs. --output with
the exact path of the file keeps the name you give.

If the file cannot be written where it should go, it is saved in the temp directory instead and
the path is printed, because the secret cannot be fetched again.`

const notFoundMessage = "secret not found: it was already viewed, it expired, or the key in the link is wrong"

type viewOptions struct {
	output  string
	force   bool
	peek    bool
	asJSON  bool
	maxSize sizeFlag
}

type viewFile struct {
	Path string `json:"path"`
	Name string `json:"name"`
	MIME string `json:"mime"`
	Size int    `json:"size"`
}

type viewResult struct {
	Schema int       `json:"schema"`
	Text   string    `json:"text"`
	File   *viewFile `json:"file"`
}

type peekResult struct {
	Schema    int    `json:"schema"`
	Available bool   `json:"available"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

func (a *App) commandView() *cobra.Command {
	command := &cobra.Command{
		Use:     "view [link]",
		Short:   "Fetch a secret once, decrypt it, print or save it",
		Long:    viewLong,
		Example: viewExample,
		Args:    maxArgs(1),

		ValidArgsFunction: cobra.NoFileCompletions,
	}

	opts := &viewOptions{maxSize: client.DefaultMaxResponse}

	command.Flags().StringVarP(&opts.output, "output", "o", "", "where to save a file: a directory, a path, or - for stdout (then text goes to stderr)")
	command.Flags().BoolVar(&opts.force, "force", false, "overwrite an existing file instead of numbering the new one")
	command.Flags().BoolVar(&opts.peek, "peek", false, "only check that the secret is there and when it expires, without consuming it")
	command.Flags().BoolVar(&opts.asJSON, "json", false, "print the result as one JSON object")
	command.Flags().Var(&opts.maxSize, "max-size", "the largest secret to download, like 64MiB or 1GiB")
	noFileCompletion(command, "max-size")

	command.RunE = func(cmd *cobra.Command, args []string) error {
		return a.runView(cmd.Context(), args, opts)
	}

	return command
}

func (a *App) runView(ctx context.Context, args []string, opts *viewOptions) error {
	if opts.asJSON && opts.output == stdinMarker {
		return usagef("--json and --output - both want stdout, pick one")
	}

	link, err := a.readLink(args)
	if err != nil {
		return err
	}

	api := client.New(link.Server, buildinfo.Version)
	token := link.Key.AccessToken()

	if opts.peek {
		return a.runPeek(ctx, api, link, opts)
	}

	// The size first, since the download deletes the secret: one over the limit stays on the server.
	info, err := api.Peek(ctx, link.ID, token)
	if err != nil {
		return viewError(err)
	}

	if info.Size > int64(opts.maxSize) {
		return errors.Errorf("the secret is %s, larger than %s, the limit --max-size sets: it is still on the server, raise --max-size to fetch it", humanize.IBytes(uint64(info.Size)), opts.maxSize)
	}

	// The check after the download stays for a server that announced a smaller size than it sends.
	blob, _, err := api.Take(ctx, link.ID, token, int64(opts.maxSize))
	if errors.Is(err, client.ErrTooLarge) {
		return errors.Errorf("the secret is larger than %s, the limit --max-size sets, and the server has deleted it", opts.maxSize)
	}

	if err != nil {
		return viewError(err)
	}

	// From here on the secret exists nowhere but in memory, so nothing below may fail without
	// saying where the data went.
	plaintext, err := secret.Open(link.Key, blob)
	if err != nil {
		return errors.Wrap(err, "could not decrypt the secret, the key in the link does not match and the secret is now deleted from the server")
	}

	envelope, err := secret.DecodeEnvelope(plaintext)
	if err != nil {
		return errors.Wrap(err, "could not read the secret, the secret is now deleted from the server")
	}

	return a.deliver(opts, envelope)
}

// sizeFlag is a size in bytes written the way the server config writes one: 64MiB, 1GB, 1048576.
type sizeFlag int64

func (s *sizeFlag) Set(value string) error {
	n, err := humanize.ParseBytes(strings.TrimSpace(value))
	if err != nil {
		return errors.Errorf("invalid size '%s', use a size like 64MiB", value)
	}

	if n == 0 {
		return errors.Errorf("invalid size '%s', it must be more than 0", value)
	}

	if n > math.MaxInt64 {
		return errors.Errorf("invalid size '%s', it is too large", value)
	}

	*s = sizeFlag(n)

	return nil
}

func (s sizeFlag) String() string {
	return humanize.IBytes(uint64(s))
}

func (s sizeFlag) Type() string {
	return "size"
}

func (a *App) readLink(args []string) (*secret.Link, error) {
	var raw string

	if len(args) == 1 {
		raw = args[0]
	} else {
		if a.InTTY {
			return nil, usagef("no link given: pass it as an argument or pipe it in")
		}

		data, err := io.ReadAll(io.LimitReader(a.In, 64<<10))
		if err != nil {
			return nil, errors.Wrap(err, "could not read stdin")
		}

		raw = string(data)
	}

	link, err := secret.ParseLink(strings.TrimSpace(raw))
	if err != nil {
		return nil, usagef("not a valid share link: %s", strings.TrimSuffix(err.Error(), ": "+secret.ErrInvalidLink.Error()))
	}

	return link, nil
}

func viewError(err error) error {
	if errors.Is(err, client.ErrNotFound) {
		return errors.New(notFoundMessage)
	}

	if refusedForLoad(err) {
		return apiError(err, "could not fetch the secret, it is still on the server")
	}

	return apiError(err, "could not fetch the secret")
}

func (a *App) runPeek(ctx context.Context, api *client.Client, link *secret.Link, opts *viewOptions) error {
	info, err := api.Peek(ctx, link.ID, link.Key.AccessToken())
	if err != nil {
		if opts.asJSON && errors.Is(err, client.ErrNotFound) {
			if err := a.printJSON(peekResult{Schema: jsonSchema}); err != nil {
				return err
			}
		}

		return viewError(err)
	}

	expiresAt := info.ExpiresAt

	if opts.asJSON {
		result := peekResult{Schema: jsonSchema, Available: true}
		if !expiresAt.IsZero() {
			result.ExpiresAt = expiresAt.UTC().Format(time.RFC3339)
		}

		return a.printJSON(result)
	}

	if expiresAt.IsZero() {
		fmt.Fprintln(a.Out, "The secret is still there.")

		return nil
	}

	fmt.Fprintf(a.Out, "The secret is still there. It expires %s (%s).\n", expiresAt.Local().Format("2006-01-02 15:04 MST"), humanize.Time(expiresAt))

	return nil
}

func (a *App) printJSON(v any) error {
	out, err := json.Marshal(v)
	if err != nil {
		return errors.Wrap(err, "could not encode the result")
	}

	if a.OutTTY {
		out = escapeJSONControls(out)
	}

	fmt.Fprintf(a.Out, "%s\n", out)

	return nil
}

// deliver puts the secret where the options say. The file goes first, since it is the part a
// failure can lose, and the text after it. Each step that fails falls back to a file in the temp
// directory, and the first such failure is the error returned once everything has been delivered.
func (a *App) deliver(opts *viewOptions, envelope secret.Envelope) error {
	var (
		result   = viewResult{Schema: jsonSchema, Text: envelope.Text}
		firstErr error
	)

	if file := envelope.File; file != nil {
		path, err := a.deliverFile(opts, file)
		if err != nil {
			firstErr = err
		}

		if path != "" {
			result.File = &viewFile{Path: path, Name: file.Name, MIME: file.MIME, Size: len(file.Data)}
		}
	}

	var err error

	switch {
	case opts.asJSON:
		// Text that is not valid UTF-8 does not encode, and is saved below like any failed write.
		err = a.printJSON(result)

	case envelope.Text != "":
		err = a.writeText(opts, envelope)
	}

	if err != nil && envelope.Text != "" {
		path, rerr := writeRescue(a.TempDir, "text.txt", []byte(envelope.Text))
		if rerr != nil {
			return errors.Wrap(err, "could not write the text, and it could not be saved either")
		}

		fmt.Fprintf(a.Err, "text saved to %s instead\n", abs(path))

		err = errors.Wrap(err, "could not write the text")
	}

	if firstErr == nil {
		firstErr = err
	}

	return firstErr
}

// writeText prints the text on stdout, or on stderr when the file took stdout. On a terminal the
// control characters in it are escaped and a newline ends it.
func (a *App) writeText(opts *viewOptions, envelope secret.Envelope) error {
	out, isTTY := a.Out, a.OutTTY
	if opts.output == stdinMarker && envelope.File != nil {
		out, isTTY = a.Err, a.ErrTTY
	}

	text, escaped := envelope.Text, false
	if isTTY {
		text, escaped = escapeControls(text)

		if !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
	}

	if _, err := io.WriteString(out, text); err != nil {
		return err
	}

	if escaped {
		fmt.Fprintln(a.Err, escapedNotice)
	}

	return nil
}

// deliverFile returns the path the file ended up at, empty when it went to stdout. A non-nil error
// with a path means it was saved, but not where it was asked.
func (a *App) deliverFile(opts *viewOptions, file *secret.File) (string, error) {
	if opts.output == stdinMarker {
		_, err := a.Out.Write(file.Data)
		if err == nil {
			return "", nil
		}

		return a.rescueFile(file, errors.Wrap(err, "could not write the file to stdout"))
	}

	s, primary, err := saveFile(file.Name, opts.output, file.Data, opts.force, a.TempDir)
	if err != nil {
		return "", errors.Wrapf(primary, "could not save the file, and it could not be saved anywhere else (%s), the secret is lost", err)
	}

	path := abs(s.path)

	if primary != nil {
		fmt.Fprintf(a.Err, "could not save the file where asked (%s)\n", primary)
		fmt.Fprintf(a.Err, "saved to %s instead\n", path)

		return path, errors.Wrap(primary, "could not save the file where asked")
	}

	if s.renamed != "" {
		a.reportRenamed(file.Name, s.renamed)
	}

	fmt.Fprintf(a.Err, "%s %s (%s, %s)\n", a.style(green, "Saved"), path, file.MIME, humanize.IBytes(uint64(len(file.Data))))

	return path, nil
}

// reportRenamed tells the recipient that the file is not under the name it was sent as. The secret
// is gone from the server by now, so the way back to the original name is to rename the file, or
// to name it with --output the next time.
func (a *App) reportRenamed(sent, local string) {
	reason := "it is not a safe file name on this system"
	if strings.HasPrefix(sent, ".") {
		reason = "a name that starts with a dot can be a hidden config file that a program runs"
	}

	fmt.Fprintf(a.Err, "The file was sent as '%s' and is saved as '%s': %s.\n", sent, local, reason)
	fmt.Fprintf(a.Err, "Rename it to keep the original name. --output with the exact path of the file saves it under the name you give.\n")
}

func (a *App) rescueFile(file *secret.File, cause error) (string, error) {
	// The sender picks the name, and here it becomes part of a file name as it does in saveFile.
	path, err := writeRescue(a.TempDir, localName(file.Name, runtime.GOOS), file.Data)
	if err != nil {
		return "", errors.Wrap(cause, "and it could not be saved anywhere else, the secret is lost")
	}

	fmt.Fprintf(a.Err, "saved to %s instead\n", abs(path))

	return abs(path), cause
}

// abs makes a path absolute for the report, and leaves it as it is when that is not possible.
func abs(path string) string {
	if full, err := filepath.Abs(path); err == nil {
		return full
	}

	return path
}
