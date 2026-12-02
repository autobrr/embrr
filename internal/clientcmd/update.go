package clientcmd

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/update"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"
)

const updateExample = `  embrr update
  embrr update --check`

const updateLong = `Download the latest release of embrr from GitHub and put it in place of this binary.

The archive for this system is checked against the checksums.txt of the release before anything
is replaced. The new binary is written next to the old one and renamed over it, so an update that
fails leaves the old one as it was.

Only a binary from a release archive updates itself. One installed from a deb, rpm, apk or Arch
package is updated with the new package, so the package manager knows the version, and one built
from source, go install included, is built again.`

const (
	releasesPage = "https://github.com/autobrr/embrr/releases"
	goInstall    = "go install github.com/autobrr/embrr/cmd/embrr@latest"

	// releaseBuilder is what the release build stamps into buildinfo.BuiltBy.
	releaseBuilder = "GoReleaser"

	// packageDir is where the deb, rpm, apk and Arch packages install the binary.
	packageDir = "/usr/bin"
)

// install is how this binary got onto the machine, which decides how it updates.
type install string

const (
	installRelease install = "release"
	installPackage install = "package"
	installSource  install = "source"
)

type updateOptions struct {
	check bool
}

func (a *App) commandUpdate() *cobra.Command {
	command := &cobra.Command{
		Use:     "update",
		Short:   "Update embrr to the latest release",
		Long:    updateLong,
		Example: updateExample,
		Args:    noArgs,

		ValidArgsFunction: cobra.NoFileCompletions,
	}

	opts := &updateOptions{}

	command.Flags().BoolVar(&opts.check, "check", false, "only say whether there is a newer release, install nothing")

	command.RunE = func(cmd *cobra.Command, args []string) error {
		return a.runUpdate(cmd.Context(), opts)
	}

	return command
}

func (a *App) runUpdate(ctx context.Context, opts *updateOptions) error {
	current := buildinfo.Version

	path, err := a.executable()
	if err != nil {
		return err
	}

	kind := installKind(path, buildinfo.BuiltBy)

	// Refused before GitHub is asked, so the answer does not depend on reaching it.
	if !opts.check {
		if err := refuseUpdate(kind, path, current); err != nil {
			return err
		}
	}

	api := update.New(a.ReleaseAPI, current)

	release, err := api.Latest(ctx)
	if errors.Is(err, update.ErrNoRelease) {
		return errors.Errorf("no release of embrr is published yet, see %s", releasesPage)
	}

	if err != nil {
		return errors.Wrap(err, "could not find the latest release")
	}

	if opts.check {
		a.printCheck(kind, current, release)

		return nil
	}

	if !update.Newer(release.Version, current) {
		fmt.Fprintln(a.Err, upToDate(current, release))

		return nil
	}

	fmt.Fprintf(a.Err, "Downloading embrr %s for %s/%s\n", release.Version, runtime.GOOS, runtime.GOARCH)

	binary, err := api.Download(ctx, release, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return errors.Wrapf(err, "could not download embrr %s, this binary is unchanged", release.Version)
	}

	if err := update.Replace(path, binary, runtime.GOOS); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return errors.Errorf("no permission to replace %s, run update as a user who can write to %s", path, filepath.Dir(path))
		}

		return errors.Wrapf(err, "could not install embrr %s at %s, the old binary is unchanged", release.Version, path)
	}

	fmt.Fprintf(a.Err, "%s embrr %s to %s at %s\n", a.style(green, "Updated"), current, release.Version, path)
	fmt.Fprintf(a.Err, "Release notes: %s\n", release.URL)

	return nil
}

// executable is the file of the running binary. A symlink to it stays as it is, and the update
// replaces the file it points to.
func (a *App) executable() (string, error) {
	path, err := a.Executable()
	if err != nil {
		return "", errors.Wrap(err, "could not find the file of this embrr")
	}

	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", errors.Wrap(err, "could not find the file of this embrr")
	}

	return resolved, nil
}

// installKind tells a package's binary by where it is, since the packages hold the release build
// too, and a release build by what built it.
func installKind(path, builtBy string) install {
	if filepath.Dir(path) == packageDir {
		return installPackage
	}

	if builtBy == releaseBuilder {
		return installRelease
	}

	return installSource
}

// refuseUpdate is why a binary installed as kind does not update itself, or nil when it does. A
// package manager would go on listing the old version of a file it owns, and a build from source
// has no release archive and maybe a version no release has.
func refuseUpdate(kind install, path, current string) error {
	switch kind {
	case installPackage:
		return errors.Errorf("%s belongs to a package, update it with your package manager: the new deb, rpm, apk and Arch packages are on %s", path, releasesPage)

	case installSource:
		return errors.Errorf("this embrr (%s) was built from source and only a release binary updates itself: run '%s' if you installed it that way, or download a release from %s", current, goInstall, releasesPage)
	}

	return nil
}

func (a *App) printCheck(kind install, current string, release *update.Release) {
	if !update.Newer(release.Version, current) {
		if semver.IsValid(current) {
			fmt.Fprintln(a.Out, upToDate(current, release))

			return
		}

		fmt.Fprintf(a.Out, "The latest release is embrr %s, this is a build from source (%s): %s\n", release.Version, current, release.URL)

		return
	}

	fmt.Fprintf(a.Out, "embrr %s is out, this is %s: %s\n", release.Version, current, release.URL)

	switch kind {
	case installRelease:
		fmt.Fprintln(a.Out, "Run 'embrr update' to install it.")
	case installPackage:
		fmt.Fprintln(a.Out, "Install the new package with your package manager.")
	case installSource:
		fmt.Fprintf(a.Out, "Run '%s', or build it from source again.\n", goInstall)
	}
}

// upToDate says that current, a release, needs no update. It can be newer than the latest release
// when it is a pre-release, which the latest release never is.
func upToDate(current string, release *update.Release) string {
	if semver.Compare(current, release.Version) > 0 {
		return fmt.Sprintf("embrr %s is newer than the latest release, %s.", current, release.Version)
	}

	return fmt.Sprintf("embrr %s is the latest release.", current)
}
