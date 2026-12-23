package cli

import "github.com/spf13/cobra"

const rootDescription = `Elo — Minecraft instance manager

Elo switches mods, resource packs, shaders, and configuration through
symlinks without depending on a specific launcher.`

func newRootCommand(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "elo",
		Long:          rootDescription,
		Version:       version,
		Args:          rejectUnknownCommand,
		RunE:          showHelp,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetVersionTemplate(versionTemplate)
	root.SetHelpCommand(newHelpCommand())
	root.AddCommand(newVersionCommand(version))
	return root
}

func rejectUnknownCommand(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return unknownCommandError{parent: cmd.CommandPath(), name: args[0]}
}

func showHelp(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
