package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
)

func (a App) newChannelCommand() *cobra.Command {
	return &cobra.Command{
		Use:       "channel [release|beta|alpha]",
		Short:     a.Messages.Commands.Channel.Summary,
		Long:      a.Messages.Commands.Channel.Details,
		Args:      requireBetween("", 0, 1),
		ValidArgs: []string{string(addon.Stable), string(addon.Beta), string(addon.Alpha)},
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 1 {
				return a.setChannel(args[0])
			}
			return a.showChannel()
		},
	}
}

func (a App) showChannel() error {
	channel, err := a.addons().PreferredChannel()
	if err != nil {
		return err
	}
	a.inform(a.Messages.Updates.Channel(string(channel)))
	return nil
}

func (a App) setChannel(text string) error {
	channel, err := addon.ParseChannel(text)
	if err != nil {
		return err
	}
	if err := a.addons().SetPreferredChannel(channel); err != nil {
		return err
	}
	return a.showChannel()
}
