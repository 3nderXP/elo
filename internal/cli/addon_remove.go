package cli

import (
	"cmp"
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const removeAddonExamples = `  elo addons remove fabric-1_21 sodium --remove-orphans
  elo addons remove fabric-1_21 --file mods/example.jar`

type removeOptions struct {
	provider      string
	file          string
	removeOrphans bool
	force         bool
	assumeYes     bool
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
	flags.BoolVar(&options.removeOrphans, "remove-orphans", false, a.Messages.Flags.RemoveOrphans)
	flags.BoolVar(&options.force, "force", false, a.Messages.Flags.Force)
	flags.BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) removeAddon(ctx context.Context, args []string, options removeOptions) error {
	name, err := instance.ParseName(args[0])
	if err != nil {
		return err
	}
	// First, because it may find more addons that need the one to remove.
	if options.removeOrphans {
		if err := a.addons().CompleteDependencies(ctx, name); err != nil {
			return err
		}
	}
	removal, err := a.planRemoval(name, args[1:], options)
	if err != nil {
		return err
	}
	if err := a.confirmRemoval(removal, options); err != nil {
		return err
	}
	if err := removal.Apply(); err != nil {
		return err
	}
	a.inform(a.Messages.Addons.Removed(removal.Record.Name))
	if !options.removeOrphans {
		a.adviseOrphans(removal)
		return nil
	}
	return a.removeOrphans(name, options.assumeYes)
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
	name := cmp.Or(removal.Record.Name, string(removal.Record.Key))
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
	return a.confirm(messages.ConfirmRemoval(name), options.assumeYes, messages.RemovalCancelled)
}

func (a App) listRecords(records []addon.Record) {
	for _, record := range records {
		fmt.Fprintf(a.Console.Stderr, "  %s (%s)\n", record.Name, record.Key)
	}
}

func (a App) adviseOrphans(removal addon.Removal) {
	if len(removal.Record.Dependencies) > 0 {
		a.inform(a.Messages.Addons.OrphansKept)
	}
}

// removeOrphans does not fail when the user keeps the dependencies, because what was
// asked first is already done.
func (a App) removeOrphans(name instance.Name, assumeYes bool) error {
	cleanup, err := a.addons().PlanCleanup(name)
	if err != nil {
		return err
	}
	messages := a.Messages.Addons
	for _, reason := range cleanup.Kept {
		a.warn(messages.KeptOrphan(explain.Error(reason, a.Messages)))
	}
	if len(cleanup.Orphans) == 0 {
		a.inform(messages.NoOrphans)
		return nil
	}
	a.warn(messages.Orphans)
	a.listRecords(cleanup.Orphans)
	err = a.confirm(messages.ConfirmOrphans(len(cleanup.Orphans)), assumeYes, messages.CleanupCancelled)
	if cancelled, ok := err.(cancelledError); ok {
		a.warn(cancelled.message)
		return nil
	}
	if err != nil {
		return err
	}
	removed, err := cleanup.Apply()
	if err != nil {
		return err
	}
	a.inform(messages.OrphansRemoved(removed))
	return nil
}
