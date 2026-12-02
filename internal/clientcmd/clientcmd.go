// Package clientcmd is the command line of embrr, the client of an embrr server.
package clientcmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/update"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Exit codes.
const (
	ExitOK      = 0
	ExitError   = 1
	ExitUsage   = 2
	jsonSchema  = 1
	stdinMarker = "-"
)

const usage = `embrr

Share a secret once. The text or file is encrypted here, the server stores only what it cannot
read and deletes it when it is viewed, and the key stays in the link.

The server comes from --server, then the EMBRR_SERVER environment variable, then the "server" key
of the config file. "view" needs none, the link names the server.
`

// usageError is a mistake in how the command was called, as opposed to a failure while running it.
type usageError struct {
	msg string
}

func (e *usageError) Error() string {
	return e.msg
}

func usagef(format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...)}
}

// App is what the commands run against: the standard streams and the few facts about the
// environment they read, so tests can supply their own.
type App struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer

	InTTY  bool
	OutTTY bool
	ErrTTY bool

	Getenv        func(string) string
	UserConfigDir func() (string, error)
	// TempDir is where a file goes when it could not be saved where the user asked.
	TempDir string

	// Executable is the path of the running binary, which update replaces.
	Executable func() (string, error)
	// ReleaseAPI is the GitHub API of the repository update looks for releases in.
	ReleaseAPI string
}

// Execute runs the command line and returns the exit code.
func Execute() int {
	app := &App{
		In:  os.Stdin,
		Out: os.Stdout,
		Err: os.Stderr,

		InTTY:  term.IsTerminal(int(os.Stdin.Fd())),
		OutTTY: term.IsTerminal(int(os.Stdout.Fd())),
		ErrTTY: term.IsTerminal(int(os.Stderr.Fd())),

		Getenv:        os.Getenv,
		UserConfigDir: os.UserConfigDir,
		TempDir:       os.TempDir(),

		Executable: os.Executable,
		ReleaseAPI: update.DefaultAPI,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	return app.Run(ctx, os.Args[1:])
}

// Run runs the command line with args, without the program name, and returns the exit code.
func (a *App) Run(ctx context.Context, args []string) int {
	cmd := a.newRootCommand()
	cmd.SetArgs(args)

	err := cmd.ExecuteContext(ctx)
	if err == nil {
		return ExitOK
	}

	fmt.Fprintf(a.Err, "%s %s\n", a.style(red, "embrr:"), errorLine(err))

	var usageErr *usageError
	if errors.As(err, &usageErr) {
		return ExitUsage
	}

	return ExitError
}

func (a *App) newRootCommand() *cobra.Command {
	command := &cobra.Command{
		Use:           "embrr",
		Short:         "Share a secret once",
		Long:          usage,
		SilenceUsage:  true,
		SilenceErrors: true,
		// Without it cobra would take a mistyped subcommand for an argument and print the help.
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usagef("unknown command '%s', see 'embrr --help'", args[0])
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	command.SetIn(a.In)
	command.SetOut(a.Out)
	command.SetErr(a.Err)
	// The packages ship the scripts it prints, so it stays out of the help that lists what a user types.
	command.CompletionOptions.HiddenDefaultCmd = true
	command.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &usageError{msg: err.Error()}
	})

	global := &globalFlags{}
	command.PersistentFlags().StringVar(&global.server, "server", "", "server URL, overrides EMBRR_SERVER and the config file")
	command.PersistentFlags().StringVar(&global.config, "config", "", "path to the config file (default: the embrr/config.toml in your user config directory)")
	noFileCompletion(command, "server")

	command.AddCommand(a.commandCreate(global), a.commandView(), a.commandUpdate(), a.commandVersion())

	return command
}

func (a *App) commandVersion() *cobra.Command {
	command := &cobra.Command{
		Use:     "version",
		Short:   "Print version info",
		Example: "  embrr version\n  embrr version --json",
		Args:    noArgs,
	}

	var asJSON bool

	command.Flags().BoolVar(&asJSON, "json", false, "print as JSON")

	command.RunE = func(cmd *cobra.Command, args []string) error {
		if asJSON {
			info, err := buildinfo.JSON()
			if err != nil {
				return errors.Wrap(err, "could not print buildinfo as json")
			}

			fmt.Fprintf(a.Out, "%s\n", info)

			return nil
		}

		fmt.Fprint(a.Out, buildinfo.String())

		return nil
	}

	return command
}

// noFileCompletion stops the shell from offering file names for flags whose value is not a path.
func noFileCompletion(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		// It fails only for a flag the command lacks or one registered twice, a bug the tests hit.
		if err := cmd.RegisterFlagCompletionFunc(name, cobra.NoFileCompletions); err != nil {
			panic(err)
		}
	}
}

func noArgs(_ *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usagef("unexpected argument '%s'", args[0])
	}

	return nil
}

func maxArgs(n int) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) > n {
			return usagef("too many arguments, expected at most %d", n)
		}

		return nil
	}
}

// errorLine is err as the single line the command promises. An error can carry text from outside:
// the client cleans what a server says, but a host name from a link or a name in a server's TLS
// certificate can still hold control characters, so they are escaped here too.
func errorLine(err error) string {
	line, _ := escapeControls(oneLine(err.Error()))

	return line
}

// oneLine keeps an error to one line.
func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
}
