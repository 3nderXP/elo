package cli

import (
	"errors"

	"github.com/spf13/pflag"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

type description func(error) (text string, matches bool)

// when describes errors of type E.
func when[E error](describe func(E) string) description {
	return func(err error) (string, bool) {
		if match, ok := errors.AsType[E](err); ok {
			return describe(match), true
		}
		return "", false
	}
}

// describe explains an error in the user's language. Errors from the operating
// system have no translation and keep their own text.
func describe(err error, messages i18n.Messages) string {
	for _, describe := range descriptions(messages) {
		if text, matches := describe(err); matches {
			return text
		}
	}
	return err.Error()
}

func descriptions(messages i18n.Messages) []description {
	text := messages.Errors
	return []description{
		when(func(e unknownCommandError) string { return text.UnknownCommand(e.name) }),
		when(func(e unexpectedArgumentError) string { return text.UnexpectedArgument(e.argument) }),
		when(func(e missingArgumentError) string { return text.MissingArgument(e.argument) }),
		when(func(e missingFlagError) string { return text.MissingFlag(e.flag) }),
		when(func(e confirmationNeededError) string { return messages.Confirmation.NeedsYes(e.question) }),

		when(func(e *pflag.NotExistError) string { return text.UnknownFlag(typedFlag(e)) }),
		when(func(e *pflag.InvalidSyntaxError) string { return text.InvalidFlagSyntax(e.GetSpecifiedFlag()) }),
		when(func(e *pflag.ValueRequiredError) string { return text.MissingFlagValue("--" + e.GetFlag().Name) }),
		when(func(e *pflag.InvalidValueError) string {
			return text.InvalidFlagValue("--"+e.GetFlag().Name, e.GetValue())
		}),

		when(func(settings.NotInitializedError) string { return text.NotInitialized }),
		when(func(e settings.AlreadyInitializedError) string { return text.AlreadyInitialized(string(e.Home)) }),
		when(func(e settings.DirectoryNotFoundError) string { return text.DirectoryNotFound(e.Path) }),

		when(func(storage.NewlineInValueError) string { return text.NewlineInValue }),

		when(func(instance.InvalidNameError) string { return text.InvalidInstanceName }),
		when(func(e instance.AlreadyExistsError) string { return text.InstanceExists(string(e.Name)) }),
		when(func(e instance.NotFoundError) string { return text.InstanceNotFound(string(e.Name)) }),
		when(func(e instance.ActiveError) string { return text.InstanceActive(string(e.Name)) }),
	}
}

func typedFlag(unknown *pflag.NotExistError) string {
	if unknown.GetSpecifiedShortnames() != "" {
		return "-" + unknown.GetSpecifiedName()
	}
	return "--" + unknown.GetSpecifiedName()
}
