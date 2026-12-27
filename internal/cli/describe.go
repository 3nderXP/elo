package cli

import (
	"runtime"

	"github.com/spf13/pflag"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/launcher"
)

func describe(err error, messages i18n.Messages) string {
	text := messages.Errors
	return explain.Error(err, messages,
		explain.When(func(e unknownCommandError) string { return text.UnknownCommand(e.name) }),
		explain.When(func(e unexpectedArgumentError) string { return text.UnexpectedArgument(e.argument) }),
		explain.When(func(e missingArgumentError) string { return text.MissingArgument(e.argument) }),
		explain.When(func(e missingFlagError) string { return text.MissingFlag(e.flag) }),
		explain.When(func(e confirmationNeededError) string { return messages.Confirmation.NeedsYes(e.question) }),
		explain.When(func(terminalNeededError) string { return text.TerminalNeeded }),
		explain.When(func(noShortcutError) string { return messages.Shortcut.None + " " + messages.Shortcut.HowToChoose }),
		explain.When(func(confirmationTerminalError) string { return text.TestNeedsTerminal }),
		explain.When(func(minecraftOrNoneError) string { return text.MinecraftOrNone }),
		// The interface already shows what to look for.
		explain.When(func(e launcher.NotProgramError) string {
			return text.LauncherNotProgram(e.Path) + "\n\n" + messages.Launchers.WhatToLookFor.In(runtime.GOOS)
		}),
		explain.When(func(launcherNeededError) string { return text.LauncherNeeded }),
		explain.When(func(stillRequiredError) string { return text.StillRequired }),
		explain.When(func(addonOrFileError) string { return text.AddonOrFile }),
		explain.When(func(providerNotAllowedError) string { return text.ProviderNotAllowed }),
		explain.When(func(e unknownFormatError) string { return text.UnknownFormat(e.path) }),
		explain.When(func(exportOptionError) string { return text.ExportOption }),
		explain.When(func(versionNeededError) string { return text.VersionNeeded }),
		explain.When(func(migrateNeededError) string { return text.MigrateNeeded }),
		explain.When(func(addonsOrAllError) string { return text.AddonsOrAll }),
		explain.When(func(e noUpdateError) string { return text.NoUpdate(e.addon) }),
		explain.When(func(wouldBreakError) string { return text.WouldBreak }),
		explain.When(func(e problemsFoundError) string { return text.ProblemsFound(e.count) }),
		explain.When(func(inconsistentError) string { return text.Inconsistent }),

		explain.When(func(e *pflag.NotExistError) string { return text.UnknownFlag(typedFlag(e)) }),
		explain.When(func(e *pflag.InvalidSyntaxError) string { return text.InvalidFlagSyntax(e.GetSpecifiedFlag()) }),
		explain.When(func(e *pflag.ValueRequiredError) string { return text.MissingFlagValue("--" + e.GetFlag().Name) }),
		explain.When(func(e *pflag.InvalidValueError) string {
			return text.InvalidFlagValue("--"+e.GetFlag().Name, e.GetValue())
		}),
	)
}

func typedFlag(unknown *pflag.NotExistError) string {
	if unknown.GetSpecifiedShortnames() != "" {
		return "-" + unknown.GetSpecifiedName()
	}
	return "--" + unknown.GetSpecifiedName()
}
