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

const adoptExamples = `  elo addons adopt fabric-1_21
  elo addons adopt fabric-1_21 mods/example.jar`

func (a App) newAdoptAddonCommand() *cobra.Command {
	var assumeYes bool
	command := &cobra.Command{
		Use:     "adopt <instance> [relative-path]",
		Short:   a.Messages.Commands.AdoptAddon.Summary,
		Long:    a.Messages.Commands.AdoptAddon.Details,
		Example: adoptExamples,
		Args:    requireBetween("<instance>", 1, 2),
		RunE: func(command *cobra.Command, args []string) error {
			name, err := instance.ParseName(args[0])
			if err != nil {
				return err
			}
			if len(args) == 1 {
				return a.recognizeAddons(command.Context(), name, assumeYes)
			}
			return a.adoptAddon(command.Context(), name, args[1], assumeYes)
		},
	}
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) adoptAddon(ctx context.Context, name instance.Name, path string, assumeYes bool) error {
	file, err := addon.ParseFile(path)
	if err != nil {
		return err
	}
	adoption, err := a.addons().PlanAdoption(ctx, name, file)
	if err != nil {
		return err
	}
	a.showRecords(adoption.Records)
	messages := a.Messages.Addons
	if err := a.confirm(messages.ConfirmAdoption(file.String()), assumeYes, messages.AdoptionCancelled); err != nil {
		return err
	}
	if err := adoption.Apply(); err != nil {
		return err
	}
	a.succeed(messages.Adopted(file.String()))
	return nil
}

func (a App) recognizeAddons(ctx context.Context, name instance.Name, assumeYes bool) error {
	found, err := a.addons().PlanRecognition(ctx, name)
	if err != nil {
		return err
	}
	messages := a.Messages.Addons
	if len(found.Unknown) > 0 {
		a.inform(messages.NotRecognized(explain.Names(found.Unknown)))
	}
	if len(found.Repeated) > 0 {
		a.warn(messages.RepeatedFiles(fileNames(found.Repeated)))
	}
	if len(found.Records) == 0 {
		a.inform(messages.NoneRecognized)
		return nil
	}
	a.Console.Stdout.head(messages.Recognized(len(found.Records)))
	a.showRecords(found.Records)
	if err := a.confirm(messages.ConfirmRecognized(len(found.Records)), assumeYes, messages.AdoptionCancelled); err != nil {
		return err
	}
	if err := found.Apply(); err != nil {
		return err
	}
	a.succeed(messages.RecognizedDone(len(found.Records)))
	return nil
}

func (a App) showRecords(records []addon.Record) {
	text := a.Messages.Addons
	shown := table{hasRule: true, columns: []column{{text.NameColumn, 36}, {text.VersionColumn, 28}, {text.FileColumn, 51}}}
	for _, record := range records {
		shown.add(plain(record.Name), plain(cmp.Or(record.ReleaseNumber, nothing)), plain(record.File.String()))
	}
	a.Console.Stdout.show(shown)
	fmt.Fprintln(a.Console.Stdout)
}

func fileNames(records []addon.Record) []string {
	names := make([]string, len(records))
	for i, record := range records {
		names[i] = record.File.String()
	}
	return names
}
