package cli

import "github.com/spf13/cobra"

func newHelpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "help [command] [subcommand]",
		Short: "Show general or command-specific help",
		RunE: func(cmd *cobra.Command, path []string) error {
			target, unmatched, err := cmd.Root().Find(path)
			if err != nil {
				return err
			}
			if len(unmatched) > 0 {
				return unknownCommandError{parent: target.CommandPath(), name: unmatched[0]}
			}
			target.InitDefaultHelpFlag()
			return target.Help()
		},
	}
}
