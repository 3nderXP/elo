// Package cli turns command-line arguments into calls to Elo's core and prints
// the results.
package cli

import (
	"errors"
	"fmt"
	"io"
)

const (
	exitOK             = 0
	exitFailure        = 1
	exitUnknownCommand = 2
)

type App struct {
	Version string
	Stdout  io.Writer
	Stderr  io.Writer
}

// Run executes one command and returns the process exit code.
func (a App) Run(args []string) int {
	root := newRootCommand(a.Version)
	root.SetArgs(args)
	root.SetOut(a.Stdout)
	root.SetErr(a.Stderr)

	err := root.Execute()
	if err == nil {
		return exitOK
	}

	fmt.Fprintf(a.Stderr, "error: %v\n", err)

	if unknown, ok := errors.AsType[unknownCommandError](err); ok {
		fmt.Fprintf(a.Stderr, "Run '%s --help' to see the available commands.\n", unknown.parent)
		return exitUnknownCommand
	}
	return exitFailure
}
