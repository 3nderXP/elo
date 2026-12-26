package cli

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/update"
)

const lookCommand = "look"

// quietAboutNewer has the commands that already deal with the version, or that show it in
// the interface.
var quietAboutNewer = []string{"elo", "elo update", "elo uninstall"}

// newLookCommand is what the other commands leave running. They end before GitHub answers, so
// the answer is for the next one.
func (a App) newLookCommand() *cobra.Command {
	return &cobra.Command{
		Use:    lookCommand,
		Short:  a.Messages.Commands.Look.Summary,
		Long:   a.Messages.Commands.Look.Details,
		Hidden: true,
		Args:   rejectArguments,
		RunE: func(command *cobra.Command, _ []string) error {
			updater, err := a.Program.updater()
			if err != nil {
				return err
			}
			return updater.Look(command.Context(), a.Now())
		},
	}
}

// lookForNewer returns what tells about a new version when the command ends.
func (a App) lookForNewer(command *cobra.Command) (tell func()) {
	if !a.Console.ShowsNotices || command.Hidden || slices.Contains(quietAboutNewer, command.CommandPath()) {
		return func() {}
	}
	updater, err := a.Program.updater()
	if err != nil {
		return func() {}
	}
	if !updater.LookedRecently(a.Now()) {
		_ = a.Program.Leave(updater.Installation.Program(), lookCommand)
	}
	return func() { a.tellNewer(updater) }
}

// tellNewer says nothing when it fails, because nobody asked for it.
func (a App) tellNewer(updater update.Updater) {
	version, err := updater.Newer()
	if err != nil || version == "" {
		return
	}
	fmt.Fprintln(a.Console.Stderr, a.Messages.Prefixes.Info, a.Messages.Program.HowToUpdate(string(version)))
}
