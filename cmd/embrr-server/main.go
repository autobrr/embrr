package main

import (
	"os"

	"github.com/autobrr/embrr/internal/servercmd"
)

func main() {
	if err := servercmd.Execute(); err != nil {
		os.Exit(1)
	}
}
