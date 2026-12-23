package cli

import (
	"cmp"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/link"
)

const statusRow = "%-16s %-20s %-12s %s\n"

func (a App) newStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: a.Messages.Commands.Status.Summary,
		Long:  a.Messages.Commands.Status.Details,
		Args:  rejectArguments,
		RunE: func(*cobra.Command, []string) error {
			return a.showStatus()
		},
	}
}

func (a App) showStatus() error {
	status, err := a.links().Status()
	if err != nil {
		return err
	}
	text, stdout := a.Messages.Status, a.Console.Stdout
	fmt.Fprintln(stdout, text.Minecraft(status.Minecraft))
	fmt.Fprintln(stdout, text.ActiveInstance(cmp.Or(string(status.Active), "-")))
	fmt.Fprintf(stdout, statusRow, text.FolderColumn, text.LinkColumn, text.OriginalColumn, text.StateColumn)
	for _, listed := range status.Paths {
		fmt.Fprintf(stdout, statusRow,
			listed.Path,
			cmp.Or(string(listed.Instance), "-"),
			describeOriginal(listed.Original, text.Originals),
			describeState(listed.State, text.States))
	}
	if !status.IsConsistent() {
		return inconsistentError{}
	}
	return nil
}

func describeOriginal(original link.Original, text i18n.OriginalMessages) string {
	known := map[link.Original]string{
		"":            "-",
		link.BackedUp: text.BackedUp,
		link.Absent:   text.Absent,
		link.Removed:  text.Removed,
	}
	return cmp.Or(known[original], string(original))
}

func describeState(state link.State, text i18n.StateMessages) string {
	return map[link.State]string{
		link.Linked:           text.Linked,
		link.BrokenLink:       text.BrokenLink,
		link.DivergentLink:    text.DivergentLink,
		link.MissingLink:      text.MissingLink,
		link.InstanceMismatch: text.InstanceMismatch,
		link.ExternalLink:     text.ExternalLink,
		link.RealDirectory:    text.RealDirectory,
		link.Unmanaged:        text.Unmanaged,
	}[state]
}
