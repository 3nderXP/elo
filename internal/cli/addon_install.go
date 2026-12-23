package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const installExamples = `  elo addons install fabric-1_21 sodium
  elo addons install fabric-1_21 complementary-reimagined --platform iris`

type installOptions struct {
	provider  string
	platform  string
	dryRun    bool
	assumeYes bool
}

func (a App) newInstallAddonCommand() *cobra.Command {
	var options installOptions
	command := &cobra.Command{
		Use:     "install <instance> <id-or-slug>",
		Short:   a.Messages.Commands.InstallAddon.Summary,
		Long:    a.Messages.Commands.InstallAddon.Details,
		Example: installExamples,
		Args:    requireAll("<instance>", "<id-or-slug>"),
		RunE: func(command *cobra.Command, args []string) error {
			return a.installAddon(command.Context(), args[0], args[1], options)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.provider, "provider", "", a.Messages.Flags.Provider)
	flags.StringVar(&options.platform, "platform", "", a.Messages.Flags.Platform)
	flags.BoolVar(&options.dryRun, "dry-run", false, a.Messages.Flags.DryRun)
	flags.BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) installAddon(ctx context.Context, nameText, requested string, options installOptions) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	platform, err := addon.ParsePlatform(options.platform)
	if err != nil {
		return err
	}
	order := addon.Order{Instance: name, Addon: requested, Provider: options.provider, Platform: platform}
	installation, err := a.addons().PlanInstallation(ctx, order)
	if err != nil {
		return err
	}
	a.showPlan(requested, installation)
	if collisions := installation.Collisions(); len(collisions) > 0 {
		return addon.CollisionError{Files: collisions}
	}
	if options.dryRun {
		return nil
	}
	messages := a.Messages.Addons
	if err := a.confirm(messages.ConfirmInstall(requested, nameText), options.assumeYes, messages.InstallCancelled); err != nil {
		return err
	}
	return a.applyInstallation(ctx, installation)
}

func (a App) showPlan(requested string, installation addon.Installation) {
	text := a.Messages.Addons
	fmt.Fprintf(a.Console.Stdout, "%s\n\n", text.Plan(requested, string(installation.Instance)))
	columns := table{
		{text.KindColumn, 12}, {text.NameColumn, 34}, {text.VersionColumn, 24},
		{text.TypeColumn, 12}, {text.ActionColumn, 18},
	}
	columns.writeHeader(a.Console.Stdout)
	columns.writeRule(a.Console.Stdout)
	for i, step := range installation.Steps {
		kind := text.Dependency
		if i == 0 {
			kind = text.Requested
		}
		columns.writeRow(a.Console.Stdout,
			kind, step.Name, step.ReleaseNumber, string(step.File.Type), explain.AddonAction(step.Action, text))
	}
	fmt.Fprintln(a.Console.Stdout)
}

func (a App) applyInstallation(ctx context.Context, installation addon.Installation) error {
	// Without this, ctrl+c would leave the unfinished downloads in the instance.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	text := a.Messages.Addons
	err := installation.Apply(ctx, func(progress addon.Progress) {
		if progress.Done < progress.Total {
			a.inform(text.Downloading(progress.Name, progress.Done+1, progress.Total))
		}
	})
	if err != nil {
		return err
	}
	for _, step := range installation.Steps {
		switch step.Action {
		case addon.Reuse:
			a.warn(text.Reused(step.File.Name))
		case addon.Download:
			a.inform(text.Installed(step.Name, step.File.Name))
		}
	}
	return nil
}
