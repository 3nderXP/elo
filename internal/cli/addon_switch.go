package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const (
	disableAddonExamples = `  elo addons disable fabric-1_21 sodium
  elo addons disable fabric-1_21 --file mods/example.jar`
	enableAddonExamples = `  elo addons enable fabric-1_21 sodium
  elo addons enable fabric-1_21 --file mods/example.jar`
)

type switchOptions struct {
	provider  string
	file      string
	force     bool
	assumeYes bool
}

func (o switchOptions) accepted() acceptance {
	return acceptance{force: o.force, assumeYes: o.assumeYes}
}

func (a App) newDisableAddonCommand() *cobra.Command {
	command := a.newSwitchCommand(a.disableAddons)
	command.Use = "disable <instance> [id-or-slug...]"
	command.Short = a.Messages.Commands.DisableAddon.Summary
	command.Long = a.Messages.Commands.DisableAddon.Details
	command.Example = disableAddonExamples
	return command
}

func (a App) newEnableAddonCommand() *cobra.Command {
	command := a.newSwitchCommand(a.enableAddons)
	command.Use = "enable <instance> [id-or-slug...]"
	command.Short = a.Messages.Commands.EnableAddon.Summary
	command.Long = a.Messages.Commands.EnableAddon.Details
	command.Example = enableAddonExamples
	return command
}

type switchAddons func(ctx context.Context, name instance.Name, chosen []addon.Record, options switchOptions) error

func (a App) newSwitchCommand(run switchAddons) *cobra.Command {
	var options switchOptions
	command := &cobra.Command{
		Args: requireFirst("<instance>"),
		RunE: func(command *cobra.Command, args []string) error {
			if hasAddon := len(args) > 1; hasAddon == (options.file != "") {
				return addonOrFileError{}
			}
			name, err := instance.ParseName(args[0])
			if err != nil {
				return err
			}
			chosen, err := a.findChosen(name, args[1:], options)
			if err != nil {
				return err
			}
			return run(command.Context(), name, chosen, options)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.provider, "provider", "", a.Messages.Flags.Provider)
	flags.StringVar(&options.file, "file", "", a.Messages.Flags.File)
	flags.BoolVar(&options.force, "force", false, a.Messages.Flags.AcceptProblems)
	flags.BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) findChosen(name instance.Name, requested []string, options switchOptions) ([]addon.Record, error) {
	if options.file != "" {
		file, err := addon.ParseFile(options.file)
		return []addon.Record{{Name: file.On().Name, File: file}}, err
	}
	var chosen []addon.Record
	for _, idOrSlug := range requested {
		record, err := a.addons().Installed(name, options.provider, idOrSlug)
		if err != nil {
			return nil, err
		}
		chosen = append(chosen, record)
	}
	return chosen, nil
}

func (a App) disableAddons(ctx context.Context, name instance.Name, chosen []addon.Record, options switchOptions) error {
	if err := a.completeRecords(ctx, name); err != nil {
		return err
	}
	var files []addon.File
	for _, record := range chosen {
		files = append(files, record.File)
	}
	plan, err := a.addons().PlanTurningOff(name, files...)
	if err != nil {
		return err
	}
	text := a.Messages.Switch
	if plan.IsInPlace() {
		a.inform(text.AlreadyOff(explain.Names(chosen)))
		return nil
	}
	if collisions := plan.Collisions(); len(collisions) > 0 {
		return addon.CollisionError{Files: collisions}
	}
	if along := explain.Along(plan); len(along) > 0 {
		a.inform(text.AlsoOff(along))
	}
	a.warnAboutWorlds(recordsOf(plan))
	a.warnAbout(plan.Problems, plan.Unverified)
	if err := a.confirmDespite(len(plan.Problems) > 0, text.ConfirmOff(explain.Requested(plan)), options.accepted(), text.Cancelled); err != nil {
		return err
	}
	return a.applySwitch(ctx, plan)
}

func (a App) enableAddons(ctx context.Context, name instance.Name, chosen []addon.Record, options switchOptions) error {
	var files []addon.File
	for _, record := range chosen {
		// Either name of the file is accepted.
		if options.file != "" {
			record.File = record.File.Off()
		}
		files = append(files, record.File)
	}
	plan, err := a.addons().PlanTurningOn(ctx, name, files...)
	if err != nil {
		return err
	}
	text := a.Messages.Switch
	if plan.IsInPlace() {
		a.inform(text.AlreadyOn(explain.Names(chosen)))
		return nil
	}
	a.showPlan(text.Plan(string(name)), plan)
	if collisions := plan.Collisions(); len(collisions) > 0 {
		return addon.CollisionError{Files: collisions}
	}
	if len(plan.Unsupported) > 0 {
		a.warn(text.Unsupported(plan.Unsupported))
	}
	a.warnAbout(plan.Problems, plan.Unverified)
	isRisky := len(plan.Problems)+len(plan.Unsupported) > 0
	if err := a.confirmDespite(isRisky, text.ConfirmOn(explain.Requested(plan)), options.accepted(), text.Cancelled); err != nil {
		return err
	}
	return a.applySwitch(ctx, plan)
}

func (a App) applySwitch(ctx context.Context, plan addon.Plan) error {
	if err := a.applyPlan(ctx, plan); err != nil {
		return err
	}
	a.inform(a.Messages.Addons.CanUndo)
	return nil
}

func (a App) warnAboutWorlds(leaving []addon.Record) {
	if risk := explain.WorldRisk(leaving, a.Messages.Switch); risk != "" {
		a.warn(risk)
	}
}

func recordsOf(plan addon.Plan) []addon.Record {
	records := make([]addon.Record, len(plan.Steps))
	for i, step := range plan.Steps {
		records[i] = step.Record
	}
	return records
}
