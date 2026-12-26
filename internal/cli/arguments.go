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

func requireAll(arguments ...string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) < len(arguments) {
			return missingArgumentError{argument: arguments[len(args)]}
		}
		if len(args) > len(arguments) {
			return unexpectedArgumentError{argument: args[len(arguments)]}
		}
		return nil
	}
}

func requireFirst(argument string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) == 0 {
			return missingArgumentError{argument: argument}
		}
		return nil
	}
}

func requireBetween(first string, minimum, maximum int) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) < minimum {
			return missingArgumentError{argument: first}
		}
		if len(args) > maximum {
			return unexpectedArgumentError{argument: args[maximum]}
		}
		return nil
	}
}
