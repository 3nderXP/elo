package cli

import (
	"cmp"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const adoptExamples = "  elo addons adopt fabric-1_21 mods/example.jar"

func (a App) newAddonsCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "addons",
		Short: a.Messages.Commands.Addons.Summary,
		Long:  a.Messages.Commands.Addons.Details,
		Args:  rejectUnknownCommand,
		RunE:  showHelp,
	}
	command.AddCommand(
		a.newAdoptAddonCommand(),
		a.newInstallAddonCommand(),
		a.newListAddonsCommand(),
		a.newProviderCommand(),
		a.newRemoveAddonCommand(),
		a.newSearchAddonsCommand(),
	)
	return command
}

func (a App) addons() addon.Manager {
	return addon.NewManager(a.Home, a.library(), a.Providers, a.Files, a.Now)
}

func (a App) newListAddonsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list <instance>",
		Short: a.Messages.Commands.ListAddons.Summary,
		Long:  a.Messages.Commands.ListAddons.Details,
		Args:  requireAll("<instance>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.listAddons(args[0])
		},
	}
}

func (a App) listAddons(nameText string) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	list, err := a.addons().List(name)
	if err != nil {
		return err
	}
	text := a.Messages.Addons
	columns := table{
		{text.SourceColumn, 22}, {text.NameColumn, 36}, {text.TypeColumn, 12},
		{text.VersionColumn, 24}, {text.StateColumn, 10}, {text.FileColumn, 51},
	}
	columns.writeHeader(a.Console.Stdout)
	columns.writeRule(a.Console.Stdout)
	for _, installed := range list {
		columns.writeRow(a.Console.Stdout,
			cmp.Or(string(installed.Key), "-"), installed.Name, string(installed.File.Type),
			cmp.Or(installed.ReleaseNumber, "-"), explain.AddonState(installed.State, text), installed.File.Name)
	}
	if len(list) == 0 {
		a.inform(text.NoneInstalled)
	}
	return nil
}

func (a App) newAdoptAddonCommand() *cobra.Command {
	var assumeYes bool
	command := &cobra.Command{
		Use:     "adopt <instance> <relative-path>",
		Short:   a.Messages.Commands.AdoptAddon.Summary,
		Long:    a.Messages.Commands.AdoptAddon.Details,
		Example: adoptExamples,
		Args:    requireAll("<instance>", "<relative-path>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.adoptAddon(args[0], args[1], assumeYes)
		},
	}
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) adoptAddon(nameText, path string, assumeYes bool) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	file, err := addon.ParseFile(path)
	if err != nil {
		return err
	}
	adoption, err := a.addons().PlanAdoption(name, file)
	if err != nil {
		return err
	}
	messages := a.Messages.Addons
	if err := a.confirm(messages.ConfirmAdoption(file.String()), assumeYes, messages.AdoptionCancelled); err != nil {
		return err
	}
	if err := adoption.Apply(); err != nil {
		return err
	}
	a.inform(messages.Adopted(file.String()))
	return nil
}
