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
		Addons: CommandHelp{
			Summary: "Search and manage the addons of an instance",
			Details: `Search and manage mods, resource packs, and shaders of an instance.`,
		},
		SearchAddons: CommandHelp{
			Summary: "Search public projects",
			Details: `Search public projects. Types: mod, modpack, resourcepack, shader.

The instance filters by Minecraft version, and also by loader when the type is
mod. Without --instance, the active one is used.`,
		},
		InstallAddon: CommandHelp{
			Summary: "Install an addon and what it needs",
			Details: `Install a compatible addon and the addons it requires. The plan is shown before
anything changes. Existing files are never overwritten, and a file that is
already the right one is reused.

A shader requires --platform iris or --platform optifine.`,
		},
		ListAddons: CommandHelp{
			Summary: "List the addons of an instance",
			Details: `List the addons of an instance. The state is managed, modified, missing, or
external, which is a file that Elo does not manage.`,
		},
		AdoptAddon: CommandHelp{
			Summary: "Start to manage a file that is already in an instance",
			Details: `Start to manage a file directly inside mods, resourcepacks, or shaderpacks. It is
not moved or copied.`,
		},
		RemoveAddon: CommandHelp{
			Summary: "Remove an addon from an instance",
			Details: `Remove an addon that Elo manages. --file removes one exact file, even when it is
external or modified. --remove-orphans also offers to remove dependencies that
nothing needs anymore.

When other addons require it, Elo lists them and asks again. --yes does not
accept this question; --force does, and the other addons may stop working.`,
		},
		Provider: CommandHelp{
			Summary: "Show or change the preferred provider",
			Details: `Show, list, or change the provider used to search and install addons.`,
		},
		ShowProvider: CommandHelp{
			Summary: "Show the preferred provider",
			Details: `Show the preferred provider.`,
		},
		ListProviders: CommandHelp{
			Summary: "List the available providers",
			Details: `List the available providers.`,
		},
		SetProvider: CommandHelp{
			Summary: "Change the preferred provider",
			Details: `Change the preferred provider.`,
		},
		ImportInstance: CommandHelp{
			Summary: "Create an instance from a modpack",
			Details: `Create an instance from a Modrinth modpack: a local .mrpack file, or a project that
Elo downloads. Everything is checked before the instance appears.

Elo records the loader of the modpack, but does not install it.`,
		},
		ChangeVersion: CommandHelp{
			Summary: "Change the Minecraft version of an instance",
			Details: `Change the Minecraft version of an instance. Elo shows first what the change means for
every addon.

With --migrate, the addons are replaced by the ones for the new version, and the old
files are kept in a backup inside the instance. Without it, only the recorded version
changes. A modified file is never touched.`,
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
		Help:               "Show help",
		Version:            "Show the installed Elo version",
		Yes:                "Confirm without asking",
		MinecraftPath:      "`path` of the .minecraft directory (required)",
		MinecraftVersion:   "Minecraft `version`",
		Loader:             "mod `loader`, such as fabric or neoforge",
		Mode:               "what to do with existing directories: backup or replace",
		ResetFirst:         "Restore the original directories first if the instance is active",
		AddonType:          "addon `type`: mod, modpack, resourcepack, or shader",
		Instance:           "`name` of the instance",
		Provider:           "`provider` of the addon",
		Limit:              "`number` of results, from 1 to 100",
		Platform:           "shader `platform`: iris or optifine",
		DryRun:             "Show the plan without changing anything",
		File:               "relative `path` of the file, such as mods/example.jar",
		RemoveOrphans:      "Also remove dependencies that nothing needs anymore",
		Force:              "Remove it even though other addons require it",
		Migrate:            "Replace the addons by the ones for the new version",
		RemoveIncompatible: "With --migrate, also move incompatible addons to the backup",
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
	Addons: AddonMessages{
		IDColumn:        "ID",
		SlugColumn:      "SLUG",
		TypeColumn:      "TYPE",
		NameColumn:      "NAME",
		DownloadsColumn: "DOWNLOADS",
		SourceColumn:    "SOURCE",
		VersionColumn:   "VERSION",
		StateColumn:     "STATE",
		FileColumn:      "FILE",
		KindColumn:      "KIND",
		ActionColumn:    "ACTION",
		NoneFound:       "No addons found.",
		NoneInstalled:   "This instance has no addons.",

		Managed:  "managed",
		Modified: "modified",
		Missing:  "missing",
		External: "external",

		Requested:  "addon",
		Dependency: "dependency",
		Download:   "download",
		Keep:       "already managed",
		Reuse:      "reuse verified",
		Collide:    "collision",

		Plan: func(addon, instance string) string {
			return fmt.Sprintf("Installation plan for %s in %s:", addon, instance)
		},
		ConfirmInstall: func(addon, instance string) string {
			return fmt.Sprintf("Install '%s' and required dependencies into '%s'?", addon, instance)
		},
		InstallCancelled: "Installation cancelled.",
		Downloading: func(name string, number, total, _ int) string {
			return fmt.Sprintf("Downloading %d of %d: %s", number, total, name)
		},
		Reused: func(file string) string {
			return "Reusing existing verified addon file: " + file
		},
		Installed: func(name, file string) string {
			return fmt.Sprintf("Installed: %s (%s)", name, file)
		},

		ConfirmAdoption: func(file string) string {
			return fmt.Sprintf("Adopt external addon file '%s' into Elo management?", file)
		},
		AdoptionCancelled: "Adoption cancelled.",
		Adopted: func(file string) string {
			return "Adopted: " + file
		},

		Dependents: func(name string) string {
			return fmt.Sprintf("Other installed addons require '%s' and may stop working:", name)
		},
		ConfirmDependents: "Remove it even though other addons require it?",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Permanently remove addon '%s'?", name)
		},
		RemovalCancelled: "Removal cancelled.",
		Removed: func(name string) string {
			return "Removed: " + name
		},
		OrphansKept: "Dependencies are kept; use --remove-orphans to remove the ones that nothing needs.",
		NoOrphans:   "No orphaned dependencies found.",
		Orphans:     "Orphaned dependencies:",
		ConfirmOrphans: func(count int) string {
			return fmt.Sprintf("Remove %d orphaned dependencies?", count)
		},
		OrphansRemoved: func(count int) string {
			return fmt.Sprintf("Orphaned dependencies removed: %d", count)
		},
		CleanupCancelled: "The dependencies were kept.",
		KeptOrphan: func(reason string) string {
			return "Dependency kept. " + reason
		},

		Preferred: func(provider string) string {
			return "Preferred provider: " + provider
		},
		Providers: "AVAILABLE PROVIDERS",
		ConfirmProvider: func(provider string) string {
			return fmt.Sprintf("Set '%s' as the preferred provider?", provider)
		},
		ProviderCancelled: "Provider change cancelled.",
	},
	Modpacks: ModpackMessages{
		Plan:           "Modpack installation plan:",
		PackLabel:      "Pack",
		InstanceLabel:  "Instance",
		MinecraftLabel: "Minecraft",
		LoaderLabel:    "Loader",
		DownloadsLabel: "Files to download",
		OptionalLabel:  "Optional client files included",

		Fetching: func(name string) string {
			return "Downloading modpack: " + name
		},
		Confirm: func(instance string) string {
			return fmt.Sprintf("Install this modpack in instance '%s'?", instance)
		},
		Progress: func(name string, number, total, percent int) string {
			return fmt.Sprintf("Modpack progress: %d/%d (%d%%): %s", number, total, percent, name)
		},
		NotEmpty: func(instance string) string {
			return fmt.Sprintf("Instance '%s' is not empty. A modpack may conflict with what it has; using an empty instance is recommended.", instance)
		},
		Extras: func(paths []string) string {
			return "It also brings: " + strings.Join(paths, ", ") + ".\nYours are kept safe and return when you leave the instance."
		},
		Ignored: func(paths []string) string {
			return "Left out, because they belong to the launcher: " + strings.Join(paths, ", ")
		},
		ServerFilesIgnored: "Ignored server-overrides for client instance import.",
		Installed: func(instance string) string {
			return "Modpack installed into instance: " + instance
		},
		ActivateAgain: func(instance string) string {
			return fmt.Sprintf("The modpack brought new files. To use them, activate the instance again: elo instances activate %s", instance)
		},
		LoaderNotInstalled: func(loader, minecraft string) string {
			return fmt.Sprintf("Elo does not install the loader. In your launcher, choose %s for Minecraft %s.", loader, minecraft)
		},
	},
	Migration: MigrationMessages{
		Upgrade:   "upgrade",
		Downgrade: "downgrade",
		Change:    "change",

		Update:      "update",
		Restore:     "restore",
		Keep:        "keep",
		Unavailable: "unavailable",
		Blocked:     "blocked",
		Unmanaged:   "unmanaged",
		Modified:    "modified",
		Collision:   "collision",
		External:    "external",

		StateColumn:   "STATE",
		CurrentColumn: "CURRENT",
		TargetColumn:  "TARGET",
		Analysis:      "Addon migration analysis:",

		AlreadyThere: func(version string) string {
			return "Instance already uses Minecraft " + version + "."
		},
		Warning: func(relation, from, to string) string {
			return fmt.Sprintf("Minecraft version %s: %s -> %s. Existing addons may be incompatible and can break startup or worlds.", relation, from, to)
		},
		ConfirmChange: func(instance, version string) string {
			return fmt.Sprintf("Change '%s' to Minecraft %s without migrating addons?", instance, version)
		},
		ChangeCancelled: "Version change cancelled.",
		OnlyVersionChanged: func(version string) string {
			return "Version changed to " + version + "; addon files were kept unchanged."
		},
		ConfirmMigration: func(instance, version string) string {
			return fmt.Sprintf("Migrate compatible addons and change '%s' to Minecraft %s?", instance, version)
		},
		ConfirmMigrationAndRemoval: func(instance, version string) string {
			return fmt.Sprintf("Migrate compatible addons, remove the unavailable, unmanaged, and blocked ones, and change '%s' to Minecraft %s?", instance, version)
		},
		MigrationCancelled: "Migration cancelled.",
		Migrated: func(version, backup string) string {
			return fmt.Sprintf("Instance version changed to %s. Migration backup: %s", version, backup)
		},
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
			Rewritten:        "saved by the game",
		},
	},
	Interface: InterfaceMessages{
		Instances: "Instances",
		Addons:    "Addons",
		Status:    "Status",
		Theme:     "Theme",
		Help:      "Help",
		Quit:      "Quit",

		HomeHints:   "↑↓ choose · enter open · i tip · ? help · q quit",
		WindowHints: "arrows choose · enter confirm · esc close · i tip",
		AreaHints:   "tab next area · enter confirm · esc close · i tip",
		DialogHints: "tab next · enter confirm · esc cancel",

		Idle: "No active instance",
		Playing: func(name string) string {
			return "● " + name + " is active"
		},
		Attention: func(name string) string {
			return "▲ " + name + ": something is wrong, see Status"
		},

		Working:     "Working… keep this window open.",
		Downloading: "Downloading",
		Cancelled:   "Cancelled",
		HelpText: `An instance has its own mods, settings, and worlds.
Activate one and open Minecraft in your usual launcher.
Deactivate it to get your original files back.

tab next area or window · shift+tab goes back
i tip · esc close · t theme
- minimize · + maximize · n new instance
shift+arrows move · ctrl+arrows resize

With the mouse, drag the title bar to move a window
and its edges to resize it.`,
		Done:    "Done!",
		Problem: "Something went wrong",

		Activate:       "Activate",
		Create:         "New",
		Open:           "Open",
		Import:         "Import",
		RemoveInstance: "Remove instance",
		Deactivate:     "Deactivate",
		Remove:         "Remove",
		Cancel:         "Cancel",
		Accept:         "OK",
		Save:           "Save",

		RestoreOriginals: "Restore original files",
		Activated: func(name string) string {
			return name + " is active. Open Minecraft in your usual launcher."
		},

		Active:             "Active",
		Inactive:           "Inactive",
		SituationLabel:     "Status",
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
	Tips: TipMessages{
		Instances:      "Each instance keeps its own mods, settings, and worlds apart from the others. Here you create, open, and activate them.",
		Addons:         "Search for mods, resource packs, shaders, and modpacks, and install them in an instance.",
		Status:         "Shows whether each folder of .minecraft comes from the active instance or is your original.",
		Theme:          "Changes the colors and the landscape.",
		Activate:       "The game starts to use the folders of this instance. Your original folders go to a backup and come back when you deactivate it. Then open Minecraft in your usual launcher.",
		Deactivate:     "Puts your original folders back in .minecraft. The instance keeps everything it has.",
		Open:           "Shows the data, the addons, and everything you can do with the instance.",
		Create:         "Creates an empty instance. The Minecraft version and the loader tell Elo which addons are compatible.",
		Import:         "Creates an instance from a .mrpack file, the format of Modrinth modpacks. To search for a modpack, use Addons.",
		RemoveInstance: "Deletes the instance with its mods, settings, and worlds. It cannot be undone. Elo asks first.",
		AddAddons:      "Opens the search with only what is compatible with this instance.",
		AddModpackFile: "Puts the content of a .mrpack file in this instance. The version and the loader must be the same.",
		ChangeVersion:  "Changes the Minecraft version of the instance and can update its addons too. Elo does not install Minecraft: choose the same version in your launcher.",
		CleanUp:        "Some mods bring others that they need. This removes the ones that no addon needs anymore. What you added yourself stays.",
		AddonStates:    "Managed: installed by Elo, which knows its version and what it needs.\n\nExternal: added by hand. Manage lets Elo take care of the file, without moving it.\n\nModified: the file changed after it was installed.\n\nMissing: the file is gone, but it can be downloaded again.",
		Search:         "Type a name and press enter. Empty, it shows the most popular.",
		Kind:           "Mods change the game and need a loader. Resource packs change textures and sounds. Shaders change light and shadows. Modpacks bring many mods already configured.",
		Target:         "Choose the instance that will receive the addon. The search then shows only what works with its version and loader.",
		Install:        "Downloads the addon and what it needs to work. Elo shows the list before it starts.",
		NewInstance:    "Creates an instance only for this modpack, with the right version and loader.",
		AddHere:        "Puts the modpack in the chosen instance, together with what is already there.",
		StatusTable:    "Link: the instance that the folder comes from.\n\nOriginal: what happened to the folder you had before.\n\nState: whether everything is as Elo left it.",
		Version:        "The same version that you choose in your launcher, such as 1.21.1.",
		Loader:         "The program that makes mods work. Elo does not install it. For no mods, choose vanilla.",
		PackFile:       "You can drag the file to the terminal.",
		Platform:       "The mod that shows shaders. Iris is for Fabric, Quilt, and NeoForge. OptiFine is an older alternative.",
		Policy:         "Addons made for one version often do not start in another.",
		MinecraftPath:  "The folder where your launcher keeps the game.",
	},
	Workshop: WorkshopMessages{
		About:    "Instance",
		Actions:  "What to do",
		Selected: "Details",
		Addons:   func(count int) string { return fmt.Sprintf("Addons (%d)", count) },
		NoAddons: "No addons yet.",

		AddAddons:      "Add addons",
		AddModpackFile: "Add a modpack file",
		ChangeVersion:  "Change version",
		CleanUp:        "Remove unused addons",
		Adopt:          "Manage",
		DownloadAgain:  "Download again",
		Continue:       "Continue",

		FileLabel:   "File",
		SourceLabel: "Source",
		ReasonLabel: "Why",
		AddedByHand: "Added by hand. Elo does not manage it.",
		ChosenByYou: "You added it.",
		NotNeeded:   "Dependency that no addon needs anymore.",
		NeededBy:    func(names string) string { return "Needed by " + names },

		ConfirmAdoption: "Let Elo manage this file? It stays where it is.",
		ModifiedWarning: "This file was modified. Elo cannot get your changes back.",
		OnlyCopyWarning: "Elo cannot download this file again.",

		PathField:        "Path of the .mrpack file",
		NewVersionField:  "New Minecraft version",
		PolicyField:      "Addons (←→ to change)",
		MigrateAddons:    "Update the compatible ones",
		MigrateAndRemove: "Update and remove the others",
		KeepAddons:       "Leave as they are",
	},
	Browser: BrowserMessages{
		Search:        "Search",
		Kind:          "Type",
		Target:        "Compatible with",
		PlatformField: "Shader mod (←→ to change)",

		Mods:          "Mods",
		ResourcePacks: "Resource packs",
		Shaders:       "Shaders",
		Modpacks:      "Modpacks",
		AnyVersion:    "Any version",

		Results:      func(shown, total int) string { return fmt.Sprintf("Results (%d of %d)", shown, total) },
		Searching:    "Searching…",
		Downloads:    func(count string) string { return count + " downloads" },
		ChooseTarget: "To install it, choose an instance in Compatible with.",

		Install:        "Install",
		NewInstance:    "New instance",
		AddHere:        "Add to instance",
		ConfirmInstall: func(instance string) string { return "Install in " + instance + "?" },
		Installed:      func(name, instance string) string { return name + " is installed in " + instance + "." },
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
		InvalidMinecraftVersion: "Invalid Minecraft version. Use one such as 1.21.4.",
		InvalidInstanceName:     "Invalid instance name: use only letters, numbers, '_' and '-'.",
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

		InvalidAddonType: "Invalid type: use mod, modpack, resourcepack, or shader.",
		InvalidPlatform:  "--platform must be iris or optifine.",
		InvalidLimit:     "--limit must be between 1 and 100.",
		InvalidAddonPath: "Use a file directly inside an addon folder, such as mods/example.jar.",
		UnknownProvider: func(name string) string {
			return "Provider is not available: " + name
		},
		ProviderFailed: func(provider, cause string) string {
			return fmt.Sprintf("%s did not answer as expected. Check your connection and try again. %s", provider, cause)
		},
		ProjectNotFound: func(text string) string {
			return "Not found on the provider: " + text
		},
		NoCompatibleRelease: func(name string) string {
			return name + " has no version compatible with this instance."
		},
		ShaderPlatformNeeded: "A shader requires --platform iris or --platform optifine.",
		PlatformNotAllowed:   "--platform is only for shaders.",
		UnsupportedAddonType: func(name, kind string) string {
			return fmt.Sprintf("Elo cannot install '%s' yet: its type is %s.", name, kind)
		},
		Collision: func(files []string) string {
			return "Other files have the same names and will not be overwritten. Move them elsewhere and try again:\n  " + strings.Join(files, "\n  ")
		},
		CorruptDownload: func(name string) string {
			return fmt.Sprintf("The download of '%s' did not match the file announced by the provider, so it was discarded. Try again.", name)
		},
		AddonChanged: func(file string) string {
			return file + " changed after it was checked. Try again."
		},
		AddonNotInstalled: func(text string) string {
			return "Addon is not installed: " + text
		},
		NotRegularFile: func(file string) string {
			return "There is no regular file in " + file + "."
		},
		AlreadyManaged: func(file string) string {
			return "Elo already manages this file: " + file
		},
		AddonModified: func(file string) string {
			return fmt.Sprintf("%s was modified after it was installed. To remove it anyway, use --file %s.", file, file)
		},
		InvalidRegistryEntry: func(key string) string {
			return "addons.conf has an invalid file name for " + key + "."
		},
		StillRequired: "Other addons require it. Use --force to remove it anyway.",
		AddonOrFile:   "Provide either <id-or-slug> or --file, and not both.",
		Interrupted:   "Interrupted. Nothing was changed.",

		InvalidModpack: func(path string) string {
			return "Not a valid .mrpack file: " + path
		},
		InvalidModpackIndex: "The modpack has an invalid or unsupported modrinth.index.json.",
		UnsafeModpackPath: func(path string) string {
			return "The modpack was refused, because it has an unsafe path: " + path
		},
		UnsupportedModpackPath: func(path string) string {
			return "The modpack has a file in a place that Elo does not manage: " + path
		},
		UntrustedAddress: func(address string) string {
			return "The modpack was refused, because it downloads from an address that Modrinth does not allow: " + address
		},
		NotAModpack: func(name string) string {
			return "Not a modpack: " + name
		},
		IncompatibleModpack: func(required, instance, current string) string {
			return fmt.Sprintf("The modpack needs %s, but instance '%s' has %s. Use an empty instance.", required, instance, current)
		},
		ProviderNotAllowed: "--provider does not apply to a local .mrpack file.",
		MigrateNeeded:      "--remove-incompatible requires --migrate.",
		MigrationFailed: func(backup string) string {
			return "The migration did not finish. Every file it had moved was put back, and a copy of the records is in " + backup + "."
		},
	},
}
