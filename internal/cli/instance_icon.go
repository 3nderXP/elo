package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
)

const iconExamples = `  elo instances icon fabric-1_21 ~/Pictures/castle.png
  elo instances icon fabric-1_21 --remove`

func (a App) newInstanceIconCommand() *cobra.Command {
	var isRemoval bool
	command := &cobra.Command{
		Use:     "icon <name> [<image>]",
		Short:   a.Messages.Commands.InstanceIcon.Summary,
		Long:    a.Messages.Commands.InstanceIcon.Details,
		Example: iconExamples,
		Args: func(command *cobra.Command, args []string) error {
			if isRemoval {
				return requireAll("<name>")(command, args)
			}
			return requireAll("<name>", "<image>")(command, args)
		},
		RunE: func(_ *cobra.Command, args []string) error {
			if isRemoval {
				return a.removeIcon(args[0])
			}
			return a.chooseIcon(args[0], args[1])
		},
	}
	command.Flags().BoolVar(&isRemoval, "remove", false, a.Messages.Flags.RemoveIcon)
	return command
}

func (a App) portraits() icon.Portraits {
	return icon.NewPortraits(a.Home, a.library(), a.Files)
}

func (a App) chooseIcon(text, path string) error {
	name, err := instance.ParseName(text)
	if err != nil {
		return err
	}
	if err := a.portraits().Choose(name, path); err != nil {
		return err
	}
	a.succeed(a.Messages.Instances.IconChosen(text))
	return nil
}

func (a App) removeIcon(text string) error {
	name, err := instance.ParseName(text)
	if err != nil {
		return err
	}
	if err := a.portraits().Remove(name); err != nil {
		return err
	}
	a.succeed(a.Messages.Instances.IconRemoved(text))
	return nil
}
