package cli

import "github.com/spf13/cobra"

func (a App) newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "elo",
		Short:         a.Messages.Commands.Root.Summary,
		Long:          a.Messages.Commands.Root.Details,
		Version:       a.Version,
		Args:          rejectUnknownCommand,
		RunE:          showHelp,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolP("help", "h", false, a.Messages.Flags.Help)
	root.Flags().BoolP("version", "v", false, a.Messages.Flags.Version)
	root.SetVersionTemplate(versionTemplate)
	root.SetUsageTemplate(usageTemplate(a.Messages.Help))
	root.SetHelpCommand(a.newHelpCommand())
	root.AddCommand(a.newInitCommand(), a.newInstancesCommand(), a.newStatusCommand(), a.newVersionCommand())
	return root
}

func showHelp(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
