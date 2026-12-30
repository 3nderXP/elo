package cli

import (
	"context"
	"errors"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

const installExamples = `  elo addons install fabric-1_21 sodium
  elo addons install fabric-1_21 complementary-reimagined --platform iris
  elo addons install fabric-1_21 adventure.mrpack`

type installOptions struct {
	provider  string
	platform  string
	channel   string
	dryRun    bool
	force     bool
	assumeYes bool
}

func (a App) newInstallAddonCommand() *cobra.Command {
	var options installOptions
	command := &cobra.Command{
		Use:     "install <instance> <id-or-slug|file.mrpack>",
		Short:   a.Messages.Commands.InstallAddon.Summary,
		Long:    a.Messages.Commands.InstallAddon.Details,
		Example: installExamples,
		Args:    requireAll("<instance>", "<id-or-slug|file.mrpack>"),
		RunE: func(command *cobra.Command, args []string) error {
			return a.installAddon(command.Context(), args[0], args[1], options)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.provider, "provider", "", a.Messages.Flags.Provider)
	flags.StringVar(&options.platform, "platform", "", a.Messages.Flags.Platform)
	flags.StringVar(&options.channel, "channel", "", a.Messages.Flags.Channel)
	flags.BoolVar(&options.dryRun, "dry-run", false, a.Messages.Flags.DryRun)
	flags.BoolVar(&options.force, "force", false, a.Messages.Flags.AcceptProblems)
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
	channel, err := addon.ParseChannel(options.channel)
	if err != nil {
		return err
	}
	if isModpackFile(requested) {
		return a.addModpack(ctx, name, requested, options)
	}
	order := addon.Order{Instance: name, Addon: requested, Provider: options.provider, Platform: platform, Channel: channel}
	installation, err := a.addons().PlanInstallation(ctx, order)
	if other, ok := errors.AsType[addon.UnsupportedTypeError](err); ok && other.Type == addon.Modpack {
		return a.addModpack(ctx, name, requested, options)
	}
	if err != nil {
		return err
	}
	messages := a.Messages.Addons
	a.showPlan(messages.Plan(requested, nameText), installation.Plan)
	if collisions := installation.Collisions(); len(collisions) > 0 {
		return addon.CollisionError{Files: collisions}
	}
	if installation.LacksLoader() {
		a.warn(messages.LacksLoader(nameText))
	}
	a.warnAbout(installation.Problems, installation.Unverified)
	if len(installation.Suggestions) > 0 {
		a.inform(a.Messages.Updates.Suggestions(projectNames(installation.Suggestions)))
	}
	if options.dryRun {
		return nil
	}
	accepted := acceptance{force: options.force, assumeYes: options.assumeYes}
	question := messages.ConfirmInstall(requested, nameText)
	if err := a.confirmDespite(len(installation.Problems) > 0, question, accepted, messages.InstallCancelled); err != nil {
		return err
	}
	return a.applyPlan(ctx, installation.Plan)
}

func projectNames(projects []addon.Project) []string {
	names := make([]string, len(projects))
	for i, project := range projects {
		names[i] = project.Name
	}
	return names
}
