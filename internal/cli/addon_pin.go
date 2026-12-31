package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/instance"
)

func (a App) newPinAddonCommand() *cobra.Command {
	command := a.newPinningCommand(true)
	command.Use = "pin <instance> <id-or-slug>"
	command.Short = a.Messages.Commands.PinAddon.Summary
	command.Long = a.Messages.Commands.PinAddon.Details
	return command
}

func (a App) newUnpinAddonCommand() *cobra.Command {
	command := a.newPinningCommand(false)
	command.Use = "unpin <instance> <id-or-slug>"
	command.Short = a.Messages.Commands.UnpinAddon.Summary
	command.Long = a.Messages.Commands.UnpinAddon.Details
	return command
}

func (a App) newPinningCommand(isPinned bool) *cobra.Command {
	var provider string
	command := &cobra.Command{
		Args: requireAll("<instance>", "<id-or-slug>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.pinAddon(args[0], provider, args[1], isPinned)
		},
	}
	command.Flags().StringVar(&provider, "provider", "", a.Messages.Flags.Provider)
	return command
}

func (a App) pinAddon(nameText, provider, idOrSlug string, isPinned bool) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	record, err := a.addons().Pin(name, provider, idOrSlug, isPinned)
	if err != nil {
		return err
	}
	text := a.Messages.Updates.UnpinnedNow(record.Name)
	if isPinned {
		text = a.Messages.Updates.PinnedNow(record.Name, record.ReleaseNumber)
	}
	a.succeed(text)
	return nil
}
