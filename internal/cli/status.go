package cli

import (
	"cmp"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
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
			explain.Original(listed.Original, text.Originals),
			explain.State(listed.State, text.States))
	}
	if err := a.warnInterrupted(); err != nil {
		return err
	}
	if !status.IsConsistent() {
		return inconsistentError{}
	}
	return nil
}
