// Package cli turns command-line arguments into calls to Elo's core and prints
// the results.
package cli

import (
	"context"
	"errors"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	exitOK             = 0
	exitFailure        = 1
	exitUnknownCommand = 2
)

// Files changes files for every part of the core.
type Files interface {
	link.Files
	addon.Files
}

type App struct {
	Version  string
	Messages i18n.Messages
	Home     storage.Home
	Now      func() time.Time
	Files    Files
	// Providers has the public catalogs of addons.
	Providers addon.Providers
	// ModpackHosts have the files of modpacks.
	ModpackHosts modpack.Hosts
	// Publisher finds addons that modpacks can link to.
	Publisher modpack.Publisher
	Launchers launcher.Manager
	Loaders   loader.Manager
	Gifts     gift.Manager
	Console   Console
	Program   Program
	// OpenInterface runs the interactive interface until the user leaves.
	OpenInterface func() error
	// OpenGuide does the same, starting with the questions of the first setup.
	OpenGuide func() error
}

// Run executes one command and returns the process exit code.
func (a App) Run(args []string) int {
	root := a.newRootCommand()
	root.SetArgs(args)
	root.SetOut(a.Console.Stdout)
	root.SetErr(a.Console.Stderr)

	command, _, _ := root.Find(args)
	defer a.lookForNewer(command)()

	err := root.ExecuteContext(context.Background())
	if err == nil {
		return exitOK
	}
	if cancelled, ok := errors.AsType[cancelledError](err); ok {
		a.warn(cancelled.message)
		return exitFailure
	}

	for _, problem := range explain.Separate(err) {
		a.Console.Stderr.say(failure, a.Messages.Prefixes.Error, describe(problem, a.Messages))
	}

	if unknown, ok := errors.AsType[unknownCommandError](err); ok {
		a.Console.Stderr.point(a.Messages.Help.SeeCommands(unknown.parent))
		return exitUnknownCommand
	}
	return exitFailure
}

func (a App) library() instance.Library {
	return instance.NewLibrary(a.Home, a.Now)
}

func (a App) links() link.Manager {
	return link.NewManager(a.Home, a.library(), a.Files)
}

func (a App) inform(text string) {
	a.Console.Stdout.say(notice, a.Messages.Prefixes.Info, text)
}

// succeed says that what the user asked for is done. A program reads it as any other information.
func (a App) succeed(text string) {
	a.Console.Stdout.say(done, a.Messages.Prefixes.Info, text)
}

func (a App) warn(text string) {
	a.Console.Stderr.say(warning, a.Messages.Prefixes.Warning, text)
}

// confirm returns nil only when the user, or --yes, accepted the question.
func (a App) confirm(question string, assumeYes bool, cancelled string) error {
	if assumeYes {
		return nil
	}
	accepted, err := a.Console.ask(question, a.Messages.Confirmation)
	if err != nil {
		return err
	}
	if !accepted {
		return cancelledError{message: cancelled}
	}
	return nil
}
