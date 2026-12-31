package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

const unlockExample = "  elo unlock K7QX-9M2D-TR4H"

func (a App) newUnlockCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "unlock <code>",
		Short:   a.Messages.Commands.Unlock.Summary,
		Long:    a.Messages.Commands.Unlock.Details,
		Example: unlockExample,
		Args:    requireFirst("<code>"),
		// Whoever types spaces between the groups sends more than one argument.
		RunE: func(command *cobra.Command, args []string) error { return a.unlock(command, strings.Join(args, "")) },
	}
}

func (a App) unlock(command *cobra.Command, code string) error {
	ctx, stop := stopWhenAsked(command.Context())
	defer stop()
	opened, err := a.Gifts.Unlock(ctx, code)
	if err != nil {
		return err
	}
	text := a.Messages.Gifts
	a.succeed(text.NewTheme(opened.Name))
	a.inform(text.HowToUse)
	return nil
}
