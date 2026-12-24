package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/update"
)

const uninstallExamples = `  elo uninstall
  elo uninstall --purge`

func (a App) newUninstallCommand() *cobra.Command {
	var purges, assumeYes bool
	command := &cobra.Command{
		Use:     "uninstall",
		Short:   a.Messages.Commands.Uninstall.Summary,
		Long:    a.Messages.Commands.Uninstall.Details,
		Example: uninstallExamples,
		Args:    rejectArguments,
		RunE:    func(*cobra.Command, []string) error { return a.uninstall(purges, assumeYes) },
	}
	command.Flags().BoolVar(&purges, "purge", false, a.Messages.Flags.Purge)
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) uninstall(purges, assumeYes bool) error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	removal, err := installed.PlanRemoval(a.Home, purges, a.Program.Desktop)
	if err != nil {
		return err
	}
	text := a.Messages.Program
	if purges && !removal.DeletesData {
		a.warn(text.NoDataFound(string(a.Home)))
	}
	if err := a.confirm(a.removalQuestion(removal), assumeYes, text.UninstallCancelled); err != nil {
		return err
	}
	if err := a.giveMinecraftBack(); err != nil {
		return err
	}
	left, err := removal.Apply()
	if err != nil {
		return err
	}
	a.reportRemoval(removal, left)
	return nil
}

func (a App) removalQuestion(removal update.Removal) string {
	if removal.DeletesData {
		return a.Messages.Program.ConfirmPurge(string(a.Home))
	}
	return a.Messages.Program.ConfirmUninstall(string(a.Home))
}

func (a App) giveMinecraftBack() error {
	reset, err := a.links().PlanReset()
	if _, isNew := errors.AsType[settings.NotInitializedError](err); isNew {
		return nil
	}
	if err != nil || !reset.IsNeeded() {
		return err
	}
	return reset.Apply()
}

func (a App) reportRemoval(removal update.Removal, left []string) {
	text := a.Messages.Program
	for _, folder := range left {
		a.warn(text.LeftBehind(folder))
	}
	if removal.DeletesData {
		a.inform(text.Purged)
		return
	}
	a.inform(text.Uninstalled(string(a.Home)))
}
