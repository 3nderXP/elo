package cli

import (
	"errors"

	"github.com/spf13/pflag"

	"github.com/3nderXP/elo/internal/i18n"
)

type unknownCommandError struct {
	parent string
	name   string
}

func (e unknownCommandError) Error() string {
	return "unknown command: " + e.name
}

type unexpectedArgumentError struct {
	argument string
}

func (e unexpectedArgumentError) Error() string {
	return "unexpected argument: " + e.argument
}

func describe(err error, messages i18n.ErrorMessages) string {
	if unknown, ok := errors.AsType[unknownCommandError](err); ok {
		return messages.UnknownCommand(unknown.name)
	}
	if unexpected, ok := errors.AsType[unexpectedArgumentError](err); ok {
		return messages.UnexpectedArgument(unexpected.argument)
	}
	if unknown, ok := errors.AsType[*pflag.NotExistError](err); ok {
		return messages.UnknownFlag(typedFlag(unknown))
	}
	if malformed, ok := errors.AsType[*pflag.InvalidSyntaxError](err); ok {
		return messages.InvalidFlagSyntax(malformed.GetSpecifiedFlag())
	}
	if invalid, ok := errors.AsType[*pflag.InvalidValueError](err); ok {
		return messages.InvalidFlagValue("--"+invalid.GetFlag().Name, invalid.GetValue())
	}
	return err.Error()
}

func typedFlag(unknown *pflag.NotExistError) string {
	if unknown.GetSpecifiedShortnames() != "" {
		return "-" + unknown.GetSpecifiedName()
	}
	return "--" + unknown.GetSpecifiedName()
}
