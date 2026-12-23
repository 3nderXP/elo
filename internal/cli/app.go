// Package cli turns command-line arguments into calls to Elo's core and prints
// the results.
package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/3nderXP/elo/internal/i18n"
)

const (
	exitOK             = 0
	exitFailure        = 1
	exitUnknownCommand = 2
)

type App struct {
	Version  string
	Messages i18n.Messages
	Stdout   io.Writer
	Stderr   io.Writer
}

// Run executes one command and returns the process exit code.
func (a App) Run(args []string) int {
	root := newRootCommand(a.Version, a.Messages)
	root.SetArgs(args)
	root.SetOut(a.Stdout)
	root.SetErr(a.Stderr)

	err := root.Execute()
	if err == nil {
		return exitOK
	}

	fmt.Fprintln(a.Stderr, a.Messages.Errors.Prefix, describe(err, a.Messages.Errors))

	if unknown, ok := errors.AsType[unknownCommandError](err); ok {
		fmt.Fprintln(a.Stderr, a.Messages.Help.SeeCommands(unknown.parent))
		return exitUnknownCommand
	}
	return exitFailure
}
