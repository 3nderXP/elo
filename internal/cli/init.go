package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/settings"
)

const (
	minecraftPathFlag = "minecraft-path"
	initExamples      = `  elo init --minecraft-path "$HOME/.minecraft"
  elo init --without-minecraft`
)

func (a App) newInitCommand() *cobra.Command {
	var minecraftPath string
	var withoutMinecraft bool
	command := &cobra.Command{
		Use:     "init",
		Short:   a.Messages.Commands.Init.Summary,
		Long:    a.Messages.Commands.Init.Details,
		Example: initExamples,
		Args:    rejectArguments,
		RunE: func(*cobra.Command, []string) error {
			if withoutMinecraft && minecraftPath != "" {
				return minecraftOrNoneError{}
			}
			if withoutMinecraft {
				return a.initializeWithoutMinecraft()
			}
			return a.initialize(minecraftPath)
		},
	}
	command.Flags().StringVar(&minecraftPath, minecraftPathFlag, "", a.Messages.Flags.MinecraftPath)
	command.Flags().BoolVar(&withoutMinecraft, "without-minecraft", false, a.Messages.Flags.WithoutMinecraft)
	return command
}

func (a App) initializeWithoutMinecraft() error {
	if err := settings.InitializeWithoutMinecraft(a.Home); err != nil {
		return err
	}
	a.succeed(a.Messages.Setup.WithoutMinecraft)
	return nil
}

func (a App) initialize(minecraftPath string) error {
	if minecraftPath == "" && a.canOpenInterface() {
		return a.OpenGuide()
	}
	if minecraftPath == "" {
		return missingFlagError{flag: "--" + minecraftPathFlag}
	}
	minecraftPath, err := a.useMinecraft(minecraftPath)
	if err != nil {
		return err
	}
	a.succeed(a.Messages.Setup.Initialized(minecraftPath))
	return nil
}

// useMinecraft also finishes the setup of who started without the game.
func (a App) useMinecraft(path string) (used string, err error) {
	if settings.WaitsForMinecraft(a.Home) {
		return a.links().ChangeMinecraft(path)
	}
	return settings.Initialize(a.Home, path)
}
