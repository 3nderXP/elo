package i18n

import "fmt"

var english = Messages{
	Commands: CommandMessages{
		Root: `Elo — Minecraft instance manager

Elo switches mods, resource packs, shaders, and configuration through
symlinks without depending on a specific launcher.`,
		Help:    "Show general or command-specific help",
		Version: "Show the installed Elo version",
	},
	Help: HelpMessages{
		Usage:       "Usage:",
		Commands:    "Available commands:",
		Examples:    "Examples:",
		Flags:       "Flags:",
		GlobalFlags: "Global flags:",
		MoreAbout:   "More about a command:",
		HelpFlag:    "Show help",
		VersionFlag: "Show the installed Elo version",
		SeeCommands: func(command string) string {
			return fmt.Sprintf("Run '%s --help' to see the available commands.", command)
		},
	},
	Errors: ErrorMessages{
		Prefix: "error:",
		UnknownCommand: func(name string) string {
			return "Unknown command: " + name
		},
		UnexpectedArgument: func(argument string) string {
			return "Unexpected argument: " + argument
		},
		UnknownFlag: func(flag string) string {
			return "Unknown flag: " + flag
		},
		InvalidFlagSyntax: func(flag string) string {
			return "Invalid flag syntax: " + flag
		},
		InvalidFlagValue: func(flag, value string) string {
			return fmt.Sprintf("Invalid value for %s: %s", flag, value)
		},
	},
}
