package cli

import (
	"cmp"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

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
		a.newChannelCommand(),
		a.newCheckAddonsCommand(),
		a.newDisableAddonCommand(),
		a.newEnableAddonCommand(),
		a.newHistoryCommand(),
		a.newInstallAddonCommand(),
		a.newListAddonsCommand(),
		a.newPinAddonCommand(),
		a.newProviderCommand(),
		a.newRemoveAddonCommand(),
		a.newSearchAddonsCommand(),
		a.newUndoCommand(),
		a.newUnpinAddonCommand(),
		a.newUpdateAddonsCommand(),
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
	shown := table{hasRule: true, columns: []column{
		{text.SourceColumn, 22}, {text.NameColumn, 36}, {text.TypeColumn, 12},
		{text.VersionColumn, 24}, {text.StateColumn, 20}, {text.FileColumn, 41},
	}}
	for _, installed := range list {
		shown.add(
			plain(cmp.Or(string(installed.Key), nothing)), plain(installed.Name), tag(string(installed.File.Type), news),
			plain(cmp.Or(installed.ReleaseNumber, nothing)),
			tag(explain.InstalledStateInFull(installed, a.Messages), toneOfInstalled(installed)), plain(installed.File.Name))
	}
	a.Console.Stdout.show(shown)
	if len(list) == 0 {
		a.inform(text.NoneInstalled)
	}
	return nil
}
