package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"path"
	"strings"

	"github.com/pkg/errors"
)

// extract returns the file called binary from the archive called name, a .tar.gz or a .zip.
// GoReleaser puts the binary at the top of the archive, next to the README and the license.
func extract(name string, archive []byte, binary string) ([]byte, error) {
	if strings.HasSuffix(name, ".zip") {
		return extractZip(archive, binary)
	}

	return extractTarGz(archive, binary)
}

func extractTarGz(archive []byte, binary string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, errors.Wrap(err, "could not read the archive")
	}

	tr := tar.NewReader(gz)

	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, errors.Wrap(err, "could not read the archive")
		}

		if header.Typeflag == tar.TypeReg && path.Clean(header.Name) == binary {
			return readBinary(tr)
		}
	}

	return nil, errors.Errorf("the archive holds no %s", binary)
}

func extractZip(archive []byte, binary string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, errors.Wrap(err, "could not read the archive")
	}

	for _, f := range zr.File {
		if !f.Mode().IsRegular() || path.Clean(f.Name) != binary {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return nil, errors.Wrap(err, "could not read the archive")
		}

		data, err := readBinary(rc)
		_ = rc.Close()

		return data, err
	}

	return nil, errors.Errorf("the archive holds no %s", binary)
}

// readBinary reads an archive entry, up to maxBinary.
func readBinary(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBinary+1))
	if err != nil {
		return nil, errors.Wrap(err, "could not read the archive")
	}

	if len(data) > maxBinary {
		return nil, errors.Errorf("the binary in the archive is larger than %d bytes", maxBinary)
	}

	if len(data) == 0 {
		return nil, errors.New("the binary in the archive is empty")
	}

	return data, nil
}
