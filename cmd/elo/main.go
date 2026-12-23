package main

import (
	"os"

	"github.com/3nderXP/elo/internal/cli"
)

// Set at build time with -ldflags "-X main.version=v1.2.3".
var version = "development"

func main() {
	app := cli.App{
		Version: version,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
	}
	os.Exit(app.Run(os.Args[1:]))
}
