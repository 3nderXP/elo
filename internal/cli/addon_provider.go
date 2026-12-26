package cli

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
)

func (a App) newProviderCommand() *cobra.Command {
	show := func(*cobra.Command, []string) error { return a.showProvider() }
	command := &cobra.Command{
		Use:   "provider",
		Short: a.Messages.Commands.Provider.Summary,
		Long:  a.Messages.Commands.Provider.Details,
		Args:  rejectUnknownCommand,
		RunE:  show,
	}
	command.AddCommand(
		&cobra.Command{
			Use:   "show",
			Short: a.Messages.Commands.ShowProvider.Summary,
			Long:  a.Messages.Commands.ShowProvider.Details,
			Args:  rejectArguments,
			RunE:  show,
		},
		&cobra.Command{
			Use:   "list",
			Short: a.Messages.Commands.ListProviders.Summary,
			Long:  a.Messages.Commands.ListProviders.Details,
			Args:  rejectArguments,
			RunE:  func(*cobra.Command, []string) error { return a.listProviders() },
		},
		a.newSetProviderCommand(),
	)
	return command
}

func (a App) newSetProviderCommand() *cobra.Command {
	var assumeYes bool
	command := &cobra.Command{
		Use:   "set <provider>",
		Short: a.Messages.Commands.SetProvider.Summary,
		Long:  a.Messages.Commands.SetProvider.Details,
		Args:  requireAll("<provider>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.setProvider(args[0], assumeYes)
		},
	}
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) showProvider() error {
	name, err := a.addons().PreferredProvider()
	if err != nil {
		return err
	}
	a.inform(a.Messages.Addons.Preferred(name))
	return nil
}

func (a App) listProviders() error {
	fmt.Fprintln(a.Console.Stdout, a.Messages.Addons.Providers)
	known := a.addons().Providers()
	withMods := known.NamesFor(addon.Mod)
	for _, name := range withMods {
		fmt.Fprintln(a.Console.Stdout, name)
	}
	for _, name := range known.Names() {
		if !slices.Contains(withMods, name) {
			fmt.Fprintln(a.Console.Stdout, a.Messages.Addons.ModpacksOnly(name))
		}
	}
	return nil
}

func (a App) setProvider(name string, assumeYes bool) error {
	if err := a.addons().CheckProvider(name); err != nil {
		return err
	}
	messages := a.Messages.Addons
	if err := a.confirm(messages.ConfirmProvider(name), assumeYes, messages.ProviderCancelled); err != nil {
		return err
	}
	if err := a.addons().SetPreferredProvider(name); err != nil {
		return err
	}
	a.inform(messages.Preferred(name))
	return nil
}
