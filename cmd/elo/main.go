package main

import (
	"cmp"
	"fmt"
	"os"
	"time"

	"golang.org/x/term"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/cli"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/modrinth"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/tui"
)

// Set at build time with -ldflags "-X main.version=v1.2.3".
var version = "development"

func main() {
	home, err := storage.LocateHome(os.Getenv("ELO_HOME"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	messages := i18n.MessagesIn(i18n.Detect(os.Getenv))
	client := modrinth.NewClient(version, cmp.Or(os.Getenv("ELO_MODRINTH_API"), modrinth.Address))
	app := cli.App{
		Version:     version,
		Messages:    messages,
		Home:        home,
		Now:         time.Now,
		Files:       platform.Files{},
		Providers:   addon.Providers{modrinth.Name: client},
		ModpackHost: client,
		Console: cli.Console{
			Input:        cli.FileInput{File: os.Stdin},
			Stdout:       os.Stdout,
			Stderr:       os.Stderr,
			ShowsScreens: term.IsTerminal(int(os.Stdout.Fd())),
		},
		OpenInterface: newInterface(home, messages).Run,
	}
	os.Exit(app.Run(os.Args[1:]))
}

func newInterface(home storage.Home, messages i18n.Messages) *tui.App {
	library := instance.NewLibrary(home, time.Now)
	return tui.New(tui.Options{
		Version:  version,
		Messages: messages,
		Core: tui.Core{
			Home:    home,
			Library: library,
			Links:   link.NewManager(home, library, platform.Files{}),
		},
		SuggestedMinecraft: platform.DefaultMinecraftDirectory(),
		Animated:           os.Getenv("ELO_MOTION") != "off",
	})
}
