package main

import (
	"os"

	"github.com/autobrr/embrr/internal/clientcmd"
)

func main() {
	os.Exit(clientcmd.Execute())
}
