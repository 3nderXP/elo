package cli

import (
	"cmp"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
)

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
	stdout.fact(text.Minecraft(status.Minecraft))
	stdout.fact(text.ActiveInstance(cmp.Or(string(status.Active), nothing)))
	shown := table{
		columns:     []column{{text.FolderColumn, 16}, {text.LinkColumn, 20}, {text.OriginalColumn, 14}, {text.StateColumn, 0}},
		keepsLonger: true,
	}
	for _, listed := range status.Paths {
		shown.add(
			plain(string(listed.Path)),
			plain(cmp.Or(string(listed.Instance), nothing)),
			plain(explain.Original(listed.Original, text.Originals)),
			tag(explain.State(listed.State, text.States), toneOfLink(listed.State)))
	}
	stdout.show(shown)
	if err := a.warnInterrupted(); err != nil {
		return err
	}
	if !status.IsConsistent() {
		return inconsistentError{}
	}
	return nil
}
