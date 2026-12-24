package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/update"
)

const updateExamples = `  elo update
  elo update --version v0.7.0`

func (a App) newUpdateCommand() *cobra.Command {
	var version string
	var assumeYes bool
	command := &cobra.Command{
		Use:     "update",
		Short:   a.Messages.Commands.Update.Summary,
		Long:    a.Messages.Commands.Update.Details,
		Example: updateExamples,
		Args:    rejectArguments,
		RunE: func(command *cobra.Command, _ []string) error {
			ctx, stop := stopWhenAsked(command.Context())
			defer stop()
			return a.update(ctx, version, assumeYes)
		},
	}
	command.Flags().StringVar(&version, "version", "", a.Messages.Flags.ReleaseVersion)
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) update(ctx context.Context, version string, assumeYes bool) error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	updater := update.Updater{
		Installation: installed,
		Releases:     a.Program.Releases,
		Runner:       a.Program.Runner,
		System:       a.Program.System,
	}
	planned, err := updater.Plan(ctx, version)
	if err != nil {
		return err
	}
	text, chosen := a.Messages.Program, string(planned.Version)
	if planned.IsInUse {
		a.inform(text.UpToDate(chosen))
		return nil
	}
	err = unlessStopped(ctx, func() error {
		return a.confirm(text.ConfirmUpdate(a.Version, chosen), assumeYes, text.UpdateCancelled)
	})
	if err != nil {
		return err
	}
	a.inform(text.Downloading(chosen))
	return planned.Apply(ctx)
}
