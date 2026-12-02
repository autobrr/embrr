package clientcmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// maxNumbered bounds the "name (1)" search, so a directory full of them ends in an error and
// not a long loop.
const maxNumbered = 1000

// saveFile writes data for a file called name, where output says. The secret is already deleted
// from the server, so a write that fails is not the end: the data goes to a fresh file in tempDir
// and primary says why the first try failed. err is set only when both failed.
//
// output is empty for the working directory, a directory (existing, or with a trailing slash and
// made when missing), or the exact path of the file. An existing file is never overwritten unless
// force is set, a numbered name is taken instead: report.pdf, report (1).pdf, report (2).pdf.
func saveFile(name, output string, data []byte, force bool, tempDir string) (path string, primary, err error) {
	path, primary = writeTarget(name, output, data, force)
	if primary == nil {
		return path, nil, nil
	}

	path, err = writeRescue(tempDir, name, data)
	if err != nil {
		return "", primary, err
	}

	return path, primary, nil
}

func writeTarget(name, output string, data []byte, force bool) (string, error) {
	dir, base, err := splitTarget(name, output)
	if err != nil {
		return "", err
	}

	if !force {
		return writeNumbered(dir, base, data)
	}

	path := filepath.Join(dir, base)

	return path, writeFile(path, data, true)
}

// splitTarget turns the --output value into a directory and a file name.
func splitTarget(name, output string) (dir, base string, err error) {
	switch {
	case output == "":
		return ".", name, nil

	case strings.HasSuffix(output, "/") || strings.HasSuffix(output, string(os.PathSeparator)):
		if err := os.MkdirAll(output, 0o700); err != nil {
			return "", "", errors.Wrap(err, "could not create the directory")
		}

		return output, name, nil
	}

	if info, err := os.Stat(output); err == nil && info.IsDir() {
		return output, name, nil
	}

	return filepath.Dir(output), filepath.Base(output), nil
}

func writeNumbered(dir, base string, data []byte) (string, error) {
	for n := range maxNumbered {
		path := filepath.Join(dir, numbered(base, n))

		err := writeFile(path, data, false)
		if errors.Is(err, fs.ErrExist) {
			continue
		}

		return path, err
	}

	return "", errors.Errorf("%s and %d numbered names after it are taken, use --force or --output", base, maxNumbered)
}

// numbered returns name for 0 and "stem (n).ext" after that. A name that is all extension, like
// .env, gets the number after it.
func numbered(name string, n int) string {
	if n == 0 {
		return name
	}

	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)

	if stem == "" {
		return name + " (" + strconv.Itoa(n) + ")"
	}

	return stem + " (" + strconv.Itoa(n) + ")" + ext
}

// writeFile creates path with mode 0600. Without overwrite it fails with fs.ErrExist when the path
// is taken. A file that was only half written is removed.
func writeFile(path string, data []byte, overwrite bool) error {
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if overwrite {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}

	f, err := os.OpenFile(path, flags, 0o600)
	if err != nil {
		return err
	}

	// O_TRUNC keeps the mode of the file it replaces, which may be wider than a secret should have.
	err = f.Chmod(0o600)
	if err == nil {
		_, err = f.Write(data)
	}

	if cerr := f.Close(); err == nil {
		err = cerr
	}

	if err != nil {
		_ = os.Remove(path)

		return err
	}

	return nil
}

// writeRescue saves data to a new file in dir, the last resort for a secret that is gone from the
// server. CreateTemp makes the file with mode 0600 and a name nobody else has.
func writeRescue(dir, name string, data []byte) (string, error) {
	f, err := os.CreateTemp(dir, "embrr-*-"+name)
	if err != nil {
		return "", errors.Wrap(err, "could not save to the temp directory either")
	}

	_, err = f.Write(data)

	if cerr := f.Close(); err == nil {
		err = cerr
	}

	if err != nil {
		_ = os.Remove(f.Name())

		return "", errors.Wrap(err, "could not save to the temp directory either")
	}

	return f.Name(), nil
}
