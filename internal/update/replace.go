package update

import (
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

// Replace puts binary in place of the file at path. It writes the new file next to the old one,
// with the old one's mode, and renames it over, so a failed update leaves the old binary as it was.
//
// Windows does not let a running program's file be replaced, but lets it be renamed: there the old
// binary moves aside to path.old first. Windows cannot delete it while it runs either, so the next
// update removes it.
func Replace(path string, binary []byte, goos string) error {
	info, err := os.Stat(path)
	if err != nil {
		return errors.Wrap(err, "could not read the binary to replace")
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.new")
	if err != nil {
		return errors.Wrap(err, "could not write the new binary")
	}

	next := tmp.Name()

	_, err = tmp.Write(binary)
	if err == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}

	if err == nil {
		err = tmp.Sync()
	}

	if cerr := tmp.Close(); err == nil {
		err = cerr
	}

	if err == nil {
		if goos == "windows" {
			err = swapAside(path, next)
		} else {
			err = os.Rename(next, path)
		}
	}

	if err != nil {
		_ = os.Remove(next)

		return errors.Wrap(err, "could not replace the binary")
	}

	return nil
}

// swapAside renames path to path.old and next to path, and puts path back when the second rename
// fails.
func swapAside(path, next string) error {
	old := path + ".old"

	// The binary the last update moved aside, which Windows could not delete while it ran.
	_ = os.Remove(old)

	if err := os.Rename(path, old); err != nil {
		return err
	}

	if err := os.Rename(next, path); err != nil {
		_ = os.Rename(old, path)

		return err
	}

	return nil
}
