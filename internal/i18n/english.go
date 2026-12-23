package i18n

import (
	"fmt"
	"strings"
)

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
			Summary: "Create, activate, list, reset, or remove instances",
			Details: "Create, activate, list, reset, or remove instances.",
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
An active instance requires --reset, so the original Minecraft directories are
restored first.`,
		},
		ActivateInstance: CommandHelp{
			Summary: "Activate or switch to an instance",
			Details: `Activate an instance or switch from the current one. Backup mode preserves the
original directories and is the default. Replace mode permanently removes the
real directories it finds, after confirmation.

If Elo is interrupted, run the same command again to continue.`,
		},
		ResetInstances: CommandHelp{
			Summary: "Stop management and restore original directories",
			Details: `Remove the links made by Elo and restore the preserved original directories.
Data previously removed by replace mode cannot be restored.`,
		},
		Status: CommandHelp{
			Summary: "Diagnose the current managed state",
			Details: `Show the active instance and check the managed links and backups. The exit code
is 1 when something does not match.`,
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
		Mode:             "what to do with existing directories: backup or replace",
		ResetFirst:       "Restore the original directories first if the instance is active",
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

		Activated: func(name string) string {
			return "Active instance: " + name
		},
		ConfirmActivation: func(name string) string {
			return fmt.Sprintf("Activate instance '%s'? Real directories will be backed up.", name)
		},
		ConfirmSwitch: func(previous, name string) string {
			return fmt.Sprintf("Switch the active instance from '%s' to '%s'?", previous, name)
		},
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("Activating '%s' in replace mode permanently deletes:\n  %s\nContinue?", name, strings.Join(paths, "\n  "))
		},
		ActivationCancelled: "Activation cancelled.",
		IgnoredPaths: func(paths []string) string {
			return "Elo cannot link these paths of the instance, so the game will not use them:\n  " + strings.Join(paths, "\n  ")
		},

		Reset:          "Management disabled; original directories restored.",
		NothingToReset: "Nothing to reset; Elo is not managing an instance.",
		ConfirmReset:   "Stop managing this instance and restore the original directories?",
		ResetCancelled: "Reset cancelled.",
	},
	Status: StatusMessages{
		Minecraft: func(path string) string {
			return "Minecraft: " + path
		},
		ActiveInstance: func(name string) string {
			return "Active instance: " + name
		},
		FolderColumn:   "FOLDER",
		LinkColumn:     "LINK",
		OriginalColumn: "ORIGINAL",
		StateColumn:    "STATE",
		Originals: OriginalMessages{
			BackedUp: "backed_up",
			Absent:   "absent",
			Removed:  "removed",
		},
		States: StateMessages{
			Linked:           "ok",
			BrokenLink:       "broken link",
			DivergentLink:    "divergent link",
			MissingLink:      "missing link",
			InstanceMismatch: "instance mismatch",
			ExternalLink:     "external symlink",
			RealDirectory:    "real directory",
			Unmanaged:        "unmanaged",
		},
	},
	Interface: InterfaceMessages{
		Instances: "Instances",
		Status:    "Status",
		Theme:     "Theme",
		Help:      "Help",
		Quit:      "Quit",

		HomeHints:   "↑↓ choose · enter open · ? help · q quit",
		WindowHints: "↑↓ choose · ←→ button · enter confirm · esc close",
		DialogHints: "tab next · enter confirm · esc cancel",

		Idle: "No active instance",
		Playing: func(name string) string {
			return "● " + name + " is active"
		},
		Attention: func(name string) string {
			return "▲ " + name + ": something is wrong, see Status"
		},

		Working: "Working… keep this window open.",
		HelpText: `An instance has its own mods, settings, and worlds.
Activate one and open Minecraft in your usual launcher.
Deactivate it to get your original files back.

tab next window · esc close · t theme
- minimize · + maximize · n new instance
shift+arrows move · ctrl+arrows resize

With the mouse, drag the title bar to move a window
and its edges to resize it.`,
		Done:    "Done!",
		Problem: "Something went wrong",

		Activate:   "Activate",
		Create:     "New",
		Deactivate: "Deactivate",
		Remove:     "Remove",
		Cancel:     "Cancel",
		Accept:     "OK",
		Save:       "Save",

		RestoreOriginals: "Restore original files",
		Activated: func(name string) string {
			return name + " is active. Open Minecraft in your usual launcher."
		},

		Active:             "Active",
		Inactive:           "Inactive",
		VersionLabel:       "Minecraft",
		LoaderLabel:        "Mod loader",
		ModsLabel:          "Mods",
		ResourcePacksLabel: "Resource packs",
		ShadersLabel:       "Shaders",
		WorldsLabel:        "Worlds",

		NewInstance:   "New instance",
		NameField:     "Name (letters, numbers, _ and -)",
		VersionField:  "Minecraft version (optional)",
		LoaderField:   "Mod loader (←→ to change)",
		SetupTitle:    "Welcome to Elo",
		SetupText:     "Where is your Minecraft directory? Nothing in it changes until you activate an instance.",
		MinecraftPath: ".minecraft directory",

		EmptyLibrary: "No instances yet. Choose New to create the first one.",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Permanently remove instance '%s'?\nIts mods, settings, and worlds are deleted.", name)
		},
		ConfirmRemovalInUse: func(name string) string {
			return fmt.Sprintf("Instance '%s' is in use. Deactivate, restore your original files, and permanently remove it?\nIts mods, settings, and worlds are deleted.", name)
		},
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
		TerminalNeeded: "Interactive mode requires a terminal. Run 'elo help' to see the commands.",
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
			return fmt.Sprintf("Instance '%s' is active. Run 'elo instances reset' first or use --reset.", name)
		},

		NoMinecraftPath: func(file string) string {
			return "MINECRAFT_PATH is not defined in " + file + "."
		},
		InvalidManagedPath: func(path string) string {
			return "Invalid managed path: " + path
		},
		InvalidMode: "Invalid mode: use backup or replace.",
		ForeignLink: func(path, target string) string {
			return fmt.Sprintf("%s is a link that Elo did not create, to %s. Move it elsewhere and try again.", path, target)
		},
		ReplacedLink: func(path string) string {
			return path + " is no longer the link made by Elo; the game or another program replaced it. Move it elsewhere and try again."
		},
		UnexpectedFile: func(path string) string {
			return path + " should not exist, according to Elo's records. Move it elsewhere and try again."
		},
		BlockedParent: func(path string) string {
			return path + " is not a real directory, so Elo will not change anything inside it."
		},
		BackupExists: func(path, backup string) string {
			return fmt.Sprintf("%s exists and already has a backup, which will not be overwritten: %s", path, backup)
		},
		BackupMissing: func(path, backup string) string {
			return fmt.Sprintf("The backup of the original files is missing: %s. If it is lost for good, delete the line 'ORIGINAL_%s=backed_up' from state.conf, in Elo's directory.", backup, path)
		},
		UnknownOriginal: func(path, original string) string {
			return fmt.Sprintf("Unknown original state for '%s': %s", path, original)
		},
		ChangedMeanwhile: func(path string) string {
			return path + " changed after it was checked. Close the game, if it is open, and try again."
		},
		Overlap: func(path, other string) string {
			return fmt.Sprintf("%s and %s are the same directory, or one is inside the other. Keep them apart, or files would be lost.", path, other)
		},
		MinecraftChanged: func(recorded, configured string) string {
			return fmt.Sprintf("Elo is still managing %s, but MINECRAFT_PATH in config.conf is now %s. Put the old path back, run 'elo instances reset', and only then change it.", recorded, configured)
		},
		InterruptedMove: func(path, aside string) string {
			return fmt.Sprintf("An interrupted operation left the original files in %s, and something new is in their place: %s. Move the new one elsewhere and try again.", aside, path)
		},
		LinksUnsupported: func(directory, cause string) string {
			return fmt.Sprintf("Links cannot be created in %s, so nothing was changed. %s", directory, cause)
		},
		Busy:         "Another Elo command is running. Wait for it to finish and try again.",
		PartialReset: "Reset incomplete: everything else was restored. Solve the problems above and run 'elo instances reset' again.",
		Incomplete: func(cause string) string {
			return cause + "\nThe operation stopped halfway, but no backup was discarded. Run the same command again to continue, or 'elo instances reset' to go back."
		},
		Inconsistent: "Some links do not match Elo's records. See the STATE column.",
	},
}
