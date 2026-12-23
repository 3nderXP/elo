package main

import (
	"fmt"
	"os"
	"time"

	"github.com/3nderXP/elo/internal/cli"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/storage"
)

// Set at build time with -ldflags "-X main.version=v1.2.3".
var version = "development"

func main() {
	home, err := storage.LocateHome(os.Getenv("ELO_HOME"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	app := cli.App{
		Version:  version,
		Messages: i18n.MessagesIn(i18n.Detect(os.Getenv)),
		Home:     home,
		Now:      time.Now,
		Files:    platform.Files{},
		Console: cli.Console{
			Input:  cli.FileInput{File: os.Stdin},
			Stdout: os.Stdout,
			Stderr: os.Stderr,
		},
	}
	os.Exit(app.Run(os.Args[1:]))
}
