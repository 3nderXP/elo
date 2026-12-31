package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
)

func (a App) newUndoCommand() *cobra.Command {
	var dryRun, assumeYes bool
	command := &cobra.Command{
		Use:   "undo <instance>",
		Short: a.Messages.Commands.UndoChange.Summary,
		Long:  a.Messages.Commands.UndoChange.Details,
		Args:  requireAll("<instance>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.undoChange(args[0], dryRun, assumeYes)
		},
	}
	command.Flags().BoolVar(&dryRun, "dry-run", false, a.Messages.Flags.DryRun)
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) undoChange(nameText string, dryRun, assumeYes bool) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	undo, err := a.addons().PlanUndo(name)
	if err != nil {
		return err
	}
	text := a.Messages.History
	for _, warning := range explain.Reversal(undo.Reversal, text) {
		a.warn(warning)
	}
	if dryRun {
		a.showHistory([]history.Point{undo.Point})
		return nil
	}
	change := explain.ChangeSummary(undo.Summary, text)
	if err := a.confirm(text.Confirm(change, undo.At.Local().Format(text.DateLayout)), assumeYes, text.Cancelled); err != nil {
		return err
	}
	if err := undo.Apply(); err != nil {
		return err
	}
	a.succeed(text.Undone(change))
	return nil
}

func (a App) newHistoryCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "history <instance>",
		Short: a.Messages.Commands.ListChanges.Summary,
		Long:  a.Messages.Commands.ListChanges.Details,
		Args:  requireAll("<instance>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.listChanges(args[0])
		},
	}
}

func (a App) listChanges(nameText string) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	points, err := a.addons().History(name)
	if err != nil {
		return err
	}
	if len(points) == 0 {
		a.inform(a.Messages.History.None)
		return nil
	}
	a.showHistory(points)
	return nil
}

func (a App) showHistory(points []history.Point) {
	text := a.Messages.History
	shown := table{columns: []column{{text.WhenColumn, 14}, {text.SizeColumn, 10}, {text.ChangeColumn, 90}}}
	for _, point := range points {
		shown.add(plain(point.At.Local().Format(text.DateLayout)),
			plain(a.Messages.Replicas.Size(point.Size)), plain(explain.ChangeSummary(point.Summary, text)))
	}
	a.Console.Stdout.show(shown)
}

// warnInterrupted finds a change that the computer did not finish.
func (a App) warnInterrupted() error {
	instances, err := a.library().List()
	if err != nil {
		return err
	}
	for _, listed := range instances {
		if a.addons().IsInterrupted(listed.Name) {
			a.warn(a.Messages.Errors.ChangeInterrupted(string(listed.Name)))
		}
	}
	return nil
}
