package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const removeAddonExamples = `  elo addons remove fabric-1_21 sodium
  elo addons remove fabric-1_21 --file mods/example.jar`

type removeOptions struct {
	provider         string
	file             string
	keepDependencies bool
	force            bool
	assumeYes        bool
}

func (a App) newRemoveAddonCommand() *cobra.Command {
	var options removeOptions
	command := &cobra.Command{
		Use:     "remove <instance> [id-or-slug]",
		Short:   a.Messages.Commands.RemoveAddon.Summary,
		Long:    a.Messages.Commands.RemoveAddon.Details,
		Example: removeAddonExamples,
		Args:    requireBetween("<instance>", 1, 2),
		RunE: func(command *cobra.Command, args []string) error {
			if hasAddon := len(args) == 2; hasAddon == (options.file != "") {
				return addonOrFileError{}
			}
			return a.removeAddon(command.Context(), args, options)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.provider, "provider", "", a.Messages.Flags.Provider)
	flags.StringVar(&options.file, "file", "", a.Messages.Flags.File)
	flags.BoolVar(&options.keepDependencies, "keep-dependencies", false, a.Messages.Flags.KeepDependencies)
	// Until v0.8.0 it asked for what happens now by default.
	flags.Bool("remove-orphans", true, "")
	_ = flags.MarkHidden("remove-orphans")
	flags.BoolVar(&options.force, "force", false, a.Messages.Flags.Force)
	flags.BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) removeAddon(ctx context.Context, args []string, options removeOptions) error {
	name, err := instance.ParseName(args[0])
	if err != nil {
		return err
	}
	if err := a.completeRecords(ctx, name); err != nil {
		return err
	}
	removal, err := a.planRemoval(name, args[1:], options)
	if err != nil {
		return err
	}
	if options.keepDependencies {
		removal = removal.KeepingDependencies()
	}
	if err := a.confirmRemoval(removal, options); err != nil {
		return err
	}
	if err := removal.Apply(); err != nil {
		return err
	}
	text := a.Messages.Addons
	a.succeed(text.Removed(explain.Names(removal.Records)[0]))
	if len(removal.Unused) > 0 {
		a.succeed(text.RemovedTogether(explain.Names(removal.Unused)))
	}
	a.inform(text.CanUndo)
	return nil
}

// completeRecords may find more addons that need the one that leaves. Without internet, the files
// still tell what they need.
func (a App) completeRecords(ctx context.Context, name instance.Name) error {
	err := a.addons().CompleteRecords(ctx, name)
	if _, isOffline := errors.AsType[addon.ProviderError](err); isOffline {
		return nil
	}
	return err
}

func (a App) planRemoval(name instance.Name, requested []string, options removeOptions) (addon.Removal, error) {
	if options.file == "" {
		return a.addons().PlanRemoval(name, options.provider, requested[0])
	}
	file, err := addon.ParseFile(options.file)
	if err != nil {
		return addon.Removal{}, err
	}
	return a.addons().PlanFileRemoval(name, file)
}

func (a App) confirmRemoval(removal addon.Removal, options removeOptions) error {
	messages := a.Messages.Addons
	name := cmp.Or(removal.Records[0].Name, string(removal.Records[0].Key))
	if len(removal.Dependents) > 0 {
		a.warn(messages.Dependents(name))
		a.listRecords(removal.Dependents)
	}
	if len(removal.Dependents) > 0 && !options.force {
		if options.assumeYes || !a.Console.Input.IsTerminal() {
			return stillRequiredError{}
		}
		if err := a.confirm(messages.ConfirmDependents, false, messages.RemovalCancelled); err != nil {
			return err
		}
	}
	a.explainDependencies(removal)
	return a.confirm(messages.ConfirmRemoval(name), options.assumeYes, messages.RemovalCancelled)
}

func (a App) explainDependencies(removal addon.Removal) {
	for _, line := range explain.Dependencies(removal, a.Messages) {
		a.inform(line)
	}
	if len(removal.Unverified) > 0 {
		a.warn(a.Messages.Addons.MayNeed(removal.Unverified))
	}
}

func (a App) listRecords(records []addon.Record) {
	for _, record := range records {
		a.Console.Stderr.hang(fmt.Sprintf("%s (%s)", record.Name, record.Key))
	}
}
