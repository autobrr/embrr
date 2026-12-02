package clientcmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// maxNumbered bounds the "name (1)" search, so a directory full of them ends in an error and
// not a long loop.
const maxNumbered = 1000

// saved is where saveFile put a file.
type saved struct {
	path string
	// renamed is the name the file was saved under when the sender's name was not safe to save as
	// it is, see localName. It is empty when the name was kept or --output named the file.
	renamed string
}

// saveFile writes data for a file called name, where output says. The secret is already deleted
// from the server, so a write that fails is not the end: the data goes to a fresh file in tempDir
// and primary says why the first try failed. err is set only when both failed.
//
// output is empty for the working directory, a directory (existing, or with a trailing slash and
// made when missing), or the exact path of the file. An existing file is never overwritten unless
// force is set, a numbered name is taken instead: report.pdf, report (1).pdf, report (2).pdf.
func saveFile(name, output string, data []byte, force bool, tempDir string) (s saved, primary, err error) {
	s, primary = writeTarget(name, output, data, force)
	if primary == nil {
		return s, nil, nil
	}

	path, err := writeRescue(tempDir, localName(name, runtime.GOOS), data)
	if err != nil {
		return saved{}, primary, err
	}

	return saved{path: path}, primary, nil
}

func writeTarget(name, output string, data []byte, force bool) (saved, error) {
	dir, base, exact, err := splitTarget(name, output)
	if err != nil {
		return saved{}, err
	}

	var renamed string
	if !exact {
		base = localName(name, runtime.GOOS)
		if base != name {
			renamed = base
		}
	}

	if !force {
		path, err := writeNumbered(dir, base, data)

		return saved{path: path, renamed: renamed}, err
	}

	path := filepath.Join(dir, base)

	return saved{path: path, renamed: renamed}, writeFile(path, data, true)
}

// splitTarget turns the --output value into a directory and a file name. exact is set when output
// is the path of the file, and the name is the one the user typed rather than the sender's.
func splitTarget(name, output string) (dir, base string, exact bool, err error) {
	switch {
	case output == "":
		return ".", name, false, nil

	case strings.HasSuffix(output, "/") || strings.HasSuffix(output, string(os.PathSeparator)):
		if err := os.MkdirAll(output, 0o700); err != nil {
			return "", "", false, errors.Wrap(err, "could not create the directory")
		}

		return output, name, false, nil
	}

	if info, err := os.Stat(output); err == nil && info.IsDir() {
		return output, name, false, nil
	}

	return filepath.Dir(output), filepath.Base(output), true, nil
}

// windowsDevices are the names Windows opens as a device whatever the extension, so NUL.txt is the
// null device. The superscript digits count as digits there.
var windowsDevices = []string{
	"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$",
	"COM0", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "COM¹", "COM²", "COM³",
	"LPT0", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9", "LPT¹", "LPT²", "LPT³",
}

// localName returns the name a file the sender named is saved under on goos. SanitizeName has
// already made it a base name without control characters; this is about what the name means once
// it is on disk.
//
// A name that starts with a dot gets a _ in front: run from the home directory, .bash_profile,
// .zshenv or .npmrc is a file another program reads and runs, and a hidden one at that. On Windows
// the characters <>:"|?* become _ (a : names an alternate data stream), trailing dots and spaces
// are dropped as Windows would drop them, and a device name gets a _ in front.
func localName(name, goos string) string {
	if strings.HasPrefix(name, ".") {
		name = "_" + name
	}

	if goos != "windows" {
		return name
	}

	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}

		return r
	}, name)

	name = strings.TrimRight(name, ". ")

	stem, _, _ := strings.Cut(name, ".")
	if slices.Contains(windowsDevices, strings.ToUpper(strings.TrimRight(stem, " "))) {
		name = "_" + name
	}

	return name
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
