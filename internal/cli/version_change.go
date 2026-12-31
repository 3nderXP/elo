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

const changeVersionExamples = `  elo instances version fabric-1_21 1.21.4 --dry-run
  elo instances version fabric-1_21 1.21.4 --migrate`

type migrationOptions struct {
	migrate            bool
	removeIncompatible bool
	dryRun             bool
	force              bool
	assumeYes          bool
}

func (a App) newChangeVersionCommand() *cobra.Command {
	var options migrationOptions
	command := &cobra.Command{
		Use:     "version <name> <version>",
		Short:   a.Messages.Commands.ChangeVersion.Summary,
		Long:    a.Messages.Commands.ChangeVersion.Details,
		Example: changeVersionExamples,
		Args:    requireAll("<name>", "<version>"),
		RunE: func(command *cobra.Command, args []string) error {
			return a.changeVersion(command.Context(), args[0], instance.MinecraftVersion(args[1]), options)
		},
	}
	flags := command.Flags()
	flags.BoolVar(&options.migrate, "migrate", false, a.Messages.Flags.Migrate)
	flags.BoolVar(&options.removeIncompatible, "remove-incompatible", false, a.Messages.Flags.RemoveIncompatible)
	flags.BoolVar(&options.dryRun, "dry-run", false, a.Messages.Flags.DryRun)
	flags.BoolVar(&options.force, "force", false, a.Messages.Flags.AcceptProblems)
	flags.BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) changeVersion(ctx context.Context, nameText string, version instance.MinecraftVersion, options migrationOptions) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	if options.removeIncompatible && !options.migrate {
		return migrateNeededError{}
	}
	migration, err := a.addons().PlanMigration(ctx, name, version)
	if err != nil {
		return err
	}
	text := a.Messages.Migration
	relation := migration.From.RelationTo(version)
	if relation == instance.Same {
		a.inform(text.AlreadyThere(string(version)))
		return nil
	}
	a.warn(text.Warning(explain.Relation(relation, text), string(migration.From), string(version)))
	a.showMigration(migration)
	if options.migrate || options.dryRun {
		a.tellWhatTurnsOff(migration, options.removeIncompatible)
		a.warnAbout(migration.Problems, migration.Unverified)
	}
	if options.dryRun {
		return nil
	}
	if !options.migrate {
		return a.changeOnlyVersion(migration, options.assumeYes)
	}
	return a.migrate(ctx, migration, options)
}

func (a App) showMigration(migration addon.Migration) {
	if len(migration.Changes) == 0 {
		return
	}
	text := a.Messages.Migration
	a.Console.Stdout.head(text.Analysis)
	shown := table{columns: []column{
		{text.StateColumn, 14}, {a.Messages.Addons.SourceColumn, 24}, {a.Messages.Addons.NameColumn, 30},
		{text.CurrentColumn, 22}, {text.TargetColumn, 22}, {a.Messages.Addons.TypeColumn, 12},
	}}
	for _, change := range migration.Changes {
		current := change.Current
		shown.add(tag(explain.Fate(change.Fate, text), toneOfFate(change.Fate)),
			plain(cmp.Or(string(current.Key), nothing)), plain(current.Name), plain(cmp.Or(current.ReleaseNumber, nothing)),
			plain(cmp.Or(change.Target.ReleaseNumber, nothing)), tag(string(current.File.Type), news))
	}
	a.Console.Stdout.show(shown)
	fmt.Fprintln(a.Console.Stdout)
}

func (a App) tellWhatTurnsOff(migration addon.Migration, isRemoving bool) {
	leaving := migration.TurnedOff()
	if len(leaving) > 0 && !isRemoving {
		a.inform(a.Messages.Migration.TurnsOff(explain.Names(leaving), string(migration.To)))
	}
	a.warnAboutWorlds(leaving)
}

func (a App) changeOnlyVersion(migration addon.Migration, assumeYes bool) error {
	text := a.Messages.Migration
	name, version := string(migration.Instance), string(migration.To)
	if err := a.confirm(text.ConfirmChange(name, version), assumeYes, text.ChangeCancelled); err != nil {
		return err
	}
	if err := a.addons().ChangeVersion(migration.Instance, migration.To); err != nil {
		return err
	}
	a.warn(text.OnlyVersionChanged(version))
	return nil
}

func (a App) migrate(ctx context.Context, migration addon.Migration, options migrationOptions) error {
	text, accepted := a.Messages.Migration, acceptance{force: options.force, assumeYes: options.assumeYes}
	question := explain.MigrationQuestion(migration, options.removeIncompatible, text)
	if err := a.confirmDespite(len(migration.Problems) > 0, question, accepted, text.MigrationCancelled); err != nil {
		return err
	}
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	err := migration.Apply(ctx, options.removeIncompatible, a.progressReporter(a.Messages.Addons.Downloading))
	a.endProgress()
	if err != nil {
		return err
	}
	a.succeed(text.Migrated(string(migration.To)))
	a.inform(a.Messages.Addons.CanUndo)
	a.warnProblems(migration.Instance)
	return nil
}
