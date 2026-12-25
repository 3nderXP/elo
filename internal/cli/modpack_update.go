package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
)

const updateModpackExamples = `  elo instances update adventure --dry-run
  elo instances update adventure --pack-version 2.1.0
  elo instances update adventure ~/Downloads/adventure-2.mrpack`

type packUpdateOptions struct {
	version         string
	channel         string
	replacesChanged bool
	showsNews       bool
	dryRun          bool
	assumeYes       bool
}

func (a App) newUpdateModpackCommand() *cobra.Command {
	var options packUpdateOptions
	command := &cobra.Command{
		Use:     "update <name> [file.mrpack]",
		Short:   a.Messages.Commands.UpdateModpack.Summary,
		Long:    a.Messages.Commands.UpdateModpack.Details,
		Example: updateModpackExamples,
		Args:    requireBetween("<name>", 1, 2),
		RunE: func(command *cobra.Command, args []string) error {
			return a.updateModpack(command.Context(), args[0], strings.Join(args[1:], ""), options)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.version, "pack-version", "", a.Messages.Flags.OtherPackVersion)
	flags.StringVar(&options.channel, "channel", "", a.Messages.Flags.Channel)
	flags.BoolVar(&options.replacesChanged, "replace-changed", false, a.Messages.Flags.ReplaceChanged)
	flags.BoolVar(&options.showsNews, "changelog", false, a.Messages.Flags.Changelog)
	flags.BoolVar(&options.dryRun, "dry-run", false, a.Messages.Flags.DryRun)
	flags.BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) updateModpack(ctx context.Context, nameText, path string, options packUpdateOptions) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	channel, err := addon.ParseChannel(options.channel)
	if err != nil {
		return err
	}
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	a.inform(a.Messages.Updates.Searching)
	order := modpack.UpdateOrder{Instance: name, Path: path, Release: options.version, Channel: channel}
	pack, discard, found, err := a.modpacks().FetchUpdate(ctx, order)
	defer discard()
	if err != nil {
		return err
	}
	if !found {
		return a.explainNewestPack(name)
	}
	planned, err := a.modpacks().PlanUpdate(ctx, name, pack, options.replacesChanged)
	if err != nil {
		return err
	}
	a.showPackUpdate(planned, options)
	if options.dryRun {
		return nil
	}
	return a.applyPackUpdate(ctx, planned, options)
}

func (a App) explainNewestPack(name instance.Name) error {
	installed, err := a.library().Describe(name)
	if err != nil {
		return err
	}
	a.inform(a.Messages.Updates.PackUpToDate(installed.Modpack, installed.Version))
	return nil
}

func (a App) showPackUpdate(planned modpack.Update, options packUpdateOptions) {
	text := a.Messages.Updates
	fmt.Fprintf(a.Console.Stdout, "%s\n\n%s\n\n",
		text.PackPlan(planned.Pack.Name, planned.Installed.Version, planned.Pack.Version),
		explain.PackUpdate(planned, text))
	if options.showsNews {
		a.showChangelog(planned.Pack.Name, planned.Pack.Version, planned.Pack.Changelog)
	}
	for _, warning := range explain.PackWarnings(planned, text) {
		a.warn(warning)
	}
	if planned.Count(modpack.KeptOwn) > 0 {
		a.inform(text.PackHowToKeep)
	}
	if options.replacesChanged {
		a.warn(text.PackReplaces)
	}
}

func (a App) applyPackUpdate(ctx context.Context, planned modpack.Update, options packUpdateOptions) error {
	text, name := a.Messages.Updates, string(planned.Instance)
	err := unlessStopped(ctx, func() error {
		return a.confirm(text.PackConfirm(name, planned.Pack.Version), options.assumeYes, text.Cancelled)
	})
	if err != nil {
		return err
	}
	err = planned.Apply(ctx, a.progressReporter(a.Messages.Modpacks.Progress))
	a.endProgress()
	if err != nil {
		return err
	}
	a.inform(text.PackUpdated(planned.Pack.Name, planned.Pack.Version))
	a.inform(a.Messages.Addons.CanUndo)
	if found, err := a.library().Find(planned.Instance); err == nil && found.Active && planned.BringsNewPaths() {
		a.warn(a.Messages.Modpacks.ActivateAgain(name))
	}
	if planned.Pack.LoaderVersion != planned.Installed.LoaderVersion {
		a.warn(a.Messages.Modpacks.LoaderNotInstalled(planned.Pack.Loader(), string(planned.Pack.Target.Version)))
	}
	a.warnProblems(planned.Instance)
	return nil
}
