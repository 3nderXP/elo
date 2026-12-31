package cli

import "github.com/spf13/cobra"

// Cobra refuses a program that starts from a window of Windows, and the shortcut of Elo does.
func init() { cobra.MousetrapHelpText = "" }

func (a App) newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "elo",
		Short:         a.Messages.Commands.Root.Summary,
		Long:          a.Messages.Commands.Root.Details,
		Version:       a.Version,
		Args:          rejectUnknownCommand,
		RunE:          a.openInterface,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolP("help", "h", false, a.Messages.Flags.Help)
	root.Flags().BoolP("version", "v", false, a.Messages.Flags.Version)
	root.SetVersionTemplate(versionTemplate)
	root.SetUsageTemplate(usageTemplate(a.Messages.Help))
	root.SetHelpFunc(a.drawHelp(root.HelpFunc()))
	root.SetHelpCommand(a.newHelpCommand())
	root.AddCommand(
		a.newAddonsCommand(),
		a.newFilesCommand(),
		a.newInitCommand(),
		a.newInstancesCommand(),
		a.newLaunchCommand(),
		a.newLookCommand(),
		a.newSetupCommand(),
		a.newShortcutCommand(),
		a.newStatusCommand(),
		a.newUninstallCommand(),
		a.newUnlockCommand(),
		a.newUpdateCommand(),
		a.newVersionCommand(),
	)
	return root
}

func (a App) openInterface(*cobra.Command, []string) error {
	if !a.canOpenInterface() {
		return terminalNeededError{}
	}
	return a.OpenInterface()
}

func (a App) canOpenInterface() bool {
	return a.Console.Input.IsTerminal() && a.Console.Stdout.IsTerminal
}

func showHelp(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
