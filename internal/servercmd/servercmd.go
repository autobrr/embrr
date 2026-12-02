// Package servercmd is the command line of embrr-server.
package servercmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/autobrr/embrr/internal/application"
	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/config"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

const usage = `embrr-server

Self-hosted one-time secret sharing. Runs the API and the web UI.
`

func Execute() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	command := &cobra.Command{
		Use:          "embrr-server",
		Short:        "Run the embrr server",
		Long:         usage,
		Example:      "  embrr-server --config /config\n  embrr-server --config config.toml --log-level debug",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
	}

	var (
		configPath string
		logLevel   string
	)

	command.PersistentFlags().StringVar(&configPath, "config", "", "path to the config file, or a directory with config.toml")
	command.Flags().StringVar(&logLevel, "log-level", "", "log level, overrides logs.level from the config")

	command.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, err := config.New(configPath)
		if err != nil {
			return err
		}

		if logLevel != "" {
			if err := cfg.SetLogLevel(logLevel); err != nil {
				return errors.Wrap(err, "invalid --log-level")
			}
		}

		ctx, cancel := shutdownContext(cmd.Context())
		defer cancel()

		return application.New(cfg).Run(ctx)
	}

	command.AddCommand(commandVersion())

	return command
}

func commandVersion() *cobra.Command {
	command := &cobra.Command{
		Use:     "version",
		Short:   "Print version info",
		Example: "  embrr-server version\n  embrr-server version --output=json",
		Args:    cobra.NoArgs,
	}

	var output string

	command.Flags().StringVar(&output, "output", "text", "output as text or json")

	command.RunE = func(cmd *cobra.Command, args []string) error {
		switch output {
		case "json":
			info, err := buildinfo.JSON()
			if err != nil {
				return errors.Wrap(err, "could not print buildinfo as json")
			}

			fmt.Fprintf(cmd.OutOrStdout(), "%s\n", info)

		case "text", "":
			fmt.Fprint(cmd.OutOrStdout(), buildinfo.String())

		default:
			return errors.Errorf("unsupported output '%s': must be text or json", output)
		}

		return nil
	}

	return command
}

// shutdownContext is cancelled by the first termination signal. A second signal is left to the
// runtime and kills the process, so a hung shutdown can still be interrupted.
func shutdownContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)

	context.AfterFunc(ctx, stop)

	return ctx, stop
}
