package cli

type unknownCommandError struct {
	parent string
	name   string
}

func (e unknownCommandError) Error() string { return "unknown command: " + e.name }

type unexpectedArgumentError struct {
	argument string
}

func (e unexpectedArgumentError) Error() string { return "unexpected argument: " + e.argument }

type missingArgumentError struct {
	argument string
}

func (e missingArgumentError) Error() string { return "missing argument: " + e.argument }

type missingFlagError struct {
	flag string
}

func (e missingFlagError) Error() string { return "missing flag: " + e.flag }

type confirmationNeededError struct {
	question string
}

func (e confirmationNeededError) Error() string { return "confirmation needed: " + e.question }

// terminalNeededError reports that the interactive interface has nowhere to open.
type terminalNeededError struct{}

func (terminalNeededError) Error() string { return "a terminal is needed" }

// noShortcutError means that there is no terminal to test.
type noShortcutError struct{}

func (noShortcutError) Error() string { return "there is no shortcut" }

// confirmationTerminalError means that nobody can say whether the test worked.
type confirmationTerminalError struct{}

func (confirmationTerminalError) Error() string { return "a test needs somebody to answer" }

// launcherNeededError reports that there is no launcher to open, and nobody to ask.
type minecraftOrNoneError struct{}

func (minecraftOrNoneError) Error() string { return "provide a directory or go on without one" }

type launcherNeededError struct{}

func (launcherNeededError) Error() string { return "a launcher is needed" }

// stillRequiredError reports an addon that others need, when nobody can answer whether
// to remove it anyway.
type stillRequiredError struct{}

func (stillRequiredError) Error() string { return "other addons require it" }

type addonOrFileError struct{}

func (addonOrFileError) Error() string { return "provide an addon or a file" }

type providerNotAllowedError struct{}

func (providerNotAllowedError) Error() string { return "--provider does not apply to a local file" }

// versionNeededError reports that nothing in .minecraft tells which version it is for.
type versionNeededError struct{}

func (versionNeededError) Error() string { return "the version is not known" }

// unknownFormatError reports a file whose name does not tell how to export.
type unknownFormatError struct {
	path string
}

func (e unknownFormatError) Error() string { return "unknown format: " + e.path }

// exportOptionError means that an option does not apply to a .elo file.
type exportOptionError struct{}

func (exportOptionError) Error() string { return "the option does not apply to this export" }

type migrateNeededError struct{}

func (migrateNeededError) Error() string { return "--remove-incompatible needs --migrate" }

// addonsOrAllError means that --all does not go with a list of addons.
type addonsOrAllError struct{}

func (addonsOrAllError) Error() string { return "provide addons or --all" }

type noUpdateError struct {
	addon string
}

func (e noUpdateError) Error() string { return "no update for " + e.addon }

// wouldBreakError means that nobody accepted the problems of a plan.
type wouldBreakError struct{}

func (wouldBreakError) Error() string { return "something would stop working" }

type problemsFoundError struct {
	count int
}

func (problemsFoundError) Error() string { return "the instance has problems" }

type inconsistentError struct{}

func (inconsistentError) Error() string { return "links do not match the records" }

type cancelledError struct {
	message string
}

func (e cancelledError) Error() string { return "cancelled: " + e.message }
