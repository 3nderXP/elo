package cli

import "github.com/spf13/cobra"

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

func requireOne(argument string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) == 0 {
			return missingArgumentError{argument: argument}
		}
		if len(args) > 1 {
			return unexpectedArgumentError{argument: args[1]}
		}
		return nil
	}
}
