package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/i18n"
)

func newRootCommand(version string, messages i18n.Messages) *cobra.Command {
	root := &cobra.Command{
		Use:           "elo",
		Long:          messages.Commands.Root,
		Version:       version,
		Args:          rejectUnknownCommand,
		RunE:          showHelp,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolP("help", "h", false, messages.Help.HelpFlag)
	root.Flags().BoolP("version", "v", false, messages.Help.VersionFlag)
	root.SetVersionTemplate(versionTemplate)
	root.SetUsageTemplate(usageTemplate(messages.Help))
	root.SetHelpCommand(newHelpCommand(messages.Commands.Help))
	root.AddCommand(newVersionCommand(version, messages.Commands.Version))
	return root
}

func rejectUnknownCommand(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return unknownCommandError{parent: cmd.CommandPath(), name: args[0]}
}

func rejectArguments(_ *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return unexpectedArgumentError{argument: args[0]}
}

func showHelp(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
