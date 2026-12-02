// Package web holds the build of the web client.
package web

import (
	"embed"
	"io/fs"
)

// The all: prefix takes dist/.gitkeep too, which lets this package build before the client is
// built.
//
//go:embed all:dist
var dist embed.FS

// DistDirFS is the build output of the web client. It has no index.html until the client is built.
var DistDirFS = mustSub(dist, "dist")

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}

	return sub
}
