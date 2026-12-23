package main

import (
	"os"

	"github.com/3nderXP/elo/internal/cli"
	"github.com/3nderXP/elo/internal/i18n"
)

// Set at build time with -ldflags "-X main.version=v1.2.3".
var version = "development"

func main() {
	app := cli.App{
		Version:  version,
		Messages: i18n.MessagesIn(i18n.Detect(os.Getenv)),
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
	}
	os.Exit(app.Run(os.Args[1:]))
}
