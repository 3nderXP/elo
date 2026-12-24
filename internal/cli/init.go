package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/settings"
)

const (
	minecraftPathFlag = "minecraft-path"
	initExamples      = `  elo init --minecraft-path "$HOME/.minecraft"`
)

func (a App) newInitCommand() *cobra.Command {
	var minecraftPath string
	command := &cobra.Command{
		Use:     "init",
		Short:   a.Messages.Commands.Init.Summary,
		Long:    a.Messages.Commands.Init.Details,
		Example: initExamples,
		Args:    rejectArguments,
		RunE: func(*cobra.Command, []string) error {
			return a.initialize(minecraftPath)
		},
	}
	command.Flags().StringVar(&minecraftPath, minecraftPathFlag, "", a.Messages.Flags.MinecraftPath)
	return command
}

func (a App) initialize(minecraftPath string) error {
	if minecraftPath == "" && a.canOpenInterface() {
		return a.OpenGuide()
	}
	if minecraftPath == "" {
		return missingFlagError{flag: "--" + minecraftPathFlag}
	}
	minecraftPath, err := settings.Initialize(a.Home, minecraftPath)
	if err != nil {
		return err
	}
	a.inform(a.Messages.Setup.Initialized(minecraftPath))
	return nil
}
