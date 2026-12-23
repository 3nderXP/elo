package i18n

import "fmt"

var english = Messages{
	Commands: CommandMessages{
		Root: CommandHelp{
			Summary: "Minecraft instance manager",
			Details: `Elo — Minecraft instance manager

Elo switches mods, resource packs, shaders, and configuration through
symlinks without depending on a specific launcher.`,
		},
		Help: CommandHelp{
			Summary: "Show general or command-specific help",
			Details: "Show general help, or explain one command.",
		},
		Version: CommandHelp{
			Summary: "Show the installed Elo version",
			Details: "Show the installed Elo version.",
		},
		Init: CommandHelp{
			Summary: "Configure the .minecraft directory to manage",
			Details: "Initialize Elo with an existing .minecraft directory. No files are moved.",
		},
		Instances: CommandHelp{
			Summary: "Create, list, or remove instances",
			Details: "Create, list, or remove instances.",
		},
		CreateInstance: CommandHelp{
			Summary: "Create an empty instance",
			Details: `Create an empty instance. Names accept letters, numbers, "_", and "-".
Version defaults to "unknown" and loader defaults to "vanilla".

Elo records the version and the loader, but does not install them.`,
		},
		ListInstances: CommandHelp{
			Summary: "List existing instances",
			Details: "List every instance with its version, loader, and active status.",
		},
		RemoveInstance: CommandHelp{
			Summary: "Permanently remove an instance",
			Details: `Permanently remove an instance and its contents, including its worlds.
The active instance cannot be removed.`,
		},
	},
	Help: HelpMessages{
		Usage:       "Usage:",
		Commands:    "Available commands:",
		Examples:    "Examples:",
		Flags:       "Flags:",
		GlobalFlags: "Global flags:",
		MoreAbout:   "More about a command:",
		SeeCommands: func(command string) string {
			return fmt.Sprintf("Run '%s --help' to see the available commands.", command)
		},
	},
	Flags: FlagMessages{
		Help:             "Show help",
		Version:          "Show the installed Elo version",
		Yes:              "Confirm without asking",
		MinecraftPath:    "`path` of the .minecraft directory (required)",
		MinecraftVersion: "Minecraft `version`",
		Loader:           "mod `loader`, such as fabric or neoforge",
	},
	Prefixes: PrefixMessages{
		Info:    "info:",
		Warning: "warning:",
		Error:   "error:",
	},
	Confirmation: ConfirmationMessages{
		Hint:     "[y/N]",
		Accepted: []string{"y", "yes"},
		NeedsYes: func(question string) string {
			return question + " Use --yes for non-interactive execution."
		},
	},
	Setup: SetupMessages{
		Initialized: func(minecraftPath string) string {
			return "Elo initialized. .minecraft: " + minecraftPath
		},
	},
	Instances: InstanceMessages{
		NameColumn:    "NAME",
		VersionColumn: "VERSION",
		LoaderColumn:  "LOADER",
		StatusColumn:  "STATUS",
		Active:        "active",
		None:          "No instances found.",
		Created: func(name string) string {
			return "Instance created: " + name
		},
		Removed: func(name string) string {
			return "Instance removed: " + name
		},
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Permanently remove instance '%s'?", name)
		},
		RemovalCancelled: "Removal cancelled.",
	},
	Errors: ErrorMessages{
		UnknownCommand: func(name string) string {
			return "Unknown command: " + name
		},
		UnexpectedArgument: func(argument string) string {
			return "Unexpected argument: " + argument
		},
		MissingArgument: func(argument string) string {
			return "Missing argument: " + argument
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
		MissingFlagValue: func(flag string) string {
			return fmt.Sprintf("Option %s requires a value.", flag)
		},
		MissingFlag: func(flag string) string {
			return fmt.Sprintf("Provide %s.", flag)
		},
		NewlineInValue: "Configuration values cannot contain newlines.",
		NotInitialized: "Elo is not initialized. Run 'elo init --minecraft-path <path>'.",
		AlreadyInitialized: func(home string) string {
			return fmt.Sprintf("Elo is already initialized in %s.", home)
		},
		DirectoryNotFound: func(path string) string {
			return "Directory not found: " + path
		},
		InvalidInstanceName: "Invalid instance name: use only letters, numbers, '_' and '-'.",
		InstanceExists: func(name string) string {
			return fmt.Sprintf("Instance '%s' already exists.", name)
		},
		InstanceNotFound: func(name string) string {
			return "Instance not found: " + name
		},
		InstanceActive: func(name string) string {
			return fmt.Sprintf("Instance '%s' is active. Run 'elo instances reset' first.", name)
		},
	},
}
