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
		Update: CommandHelp{
			Summary: "Update Elo",
			Details: `Installs the newest stable version, or the one in --version. If something fails, the
current version stays in use.`,
		},
		Uninstall: CommandHelp{
			Summary: "Remove Elo from the computer",
			Details: `Puts the original Minecraft folders back and removes the program. Your instances stay,
unless you use --purge.`,
		},
		Setup: CommandHelp{
			Summary: "Install this program",
			Details: `Installs this program. The installer and the updater run it.`,
		},
		Launch: CommandHelp{
			Summary: "Open Elo in the chosen terminal",
			Details: `Opens Elo in the terminal chosen during the installation. The shortcut runs it.`,
		},
		InstanceIcon: CommandHelp{
			Summary: "Choose the image of an instance",
			Details: `Use an image from the computer as the icon of an instance. Elo keeps a copy, so the
original file can be moved or deleted. PNG, JPEG, WebP, and GIF are accepted.`,
		},
		RemoveInstance: CommandHelp{
			Summary: "Permanently remove an instance",
			Details: `Permanently remove an instance and its contents, including its worlds.
An active instance requires --reset, so the original Minecraft directories are
restored first.`,
		},
		CaptureMinecraft: CommandHelp{
			Summary: "Create an instance from your current Minecraft",
			Details: `Copy the mods, worlds, settings, and other files that you use now to a new instance.
The originals are only read, and stay where they are. The version and the mod loader come
from what your mods need or, without mods, from the last game that you played, unless you
use --version and --loader.`,
		},
		DuplicateInstance: CommandHelp{
			Summary: "Copy an instance to a new one",
			Details: "Copy everything that an instance has, including its worlds. The two do not share files.",
		},
		ExportInstance: CommandHelp{
			Summary: "Save an instance in a file",
			Details: `The name of the file decides the format:

  .elo     the whole instance with its mods, which another computer imports without
           internet. Use --share to send it to friends without your worlds and personal files
  .mrpack  a modpack for other people, which most launchers can open. Worlds and personal
           files stay out unless you include them

Elo shows what goes in the file first, and never overwrites another one.`,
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
		Files: CommandHelp{
			Summary: "Choose what each instance has for itself",
			Details: `Lists what is in Minecraft beside the standard folders, such as options.txt and the maps
of a mod, and who has it: each instance, or all of them. What Elo does not know is
shared until you choose.`,
		},
		SeparateFile: CommandHelp{
			Summary: "Give each instance its own file or folder",
			Details: `From the next activation, each instance has its own. One that has none starts with a
copy of what you had before Elo.`,
		},
		ShareFile: CommandHelp{
			Summary: "Use the same file or folder in every instance",
			Details: `From the next activation, every instance uses the one in Minecraft. The ones that the
instances already have are kept, and come back if you separate it again.`,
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
			Details: `Create an instance from a Modrinth modpack, which is a local .mrpack file or a project that
Elo downloads, or from a .elo file that Elo exported. Everything is checked before the
instance appears.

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
		MinecraftPath:      "`path` of the .minecraft directory (without it, the setup guide opens)",
		MinecraftVersion:   "Minecraft `version`",
		Loader:             "mod `loader`, such as fabric or neoforge",
		DefaultSettings:    "start with the default settings of the game, instead of a copy of yours",
		IncludeUnknown:     "also copy the files that Elo does not know",
		PackVersion:        "`version` of the modpack (default 1.0.0)",
		LoaderVersion:      "`version` of the mod loader, when Elo does not know it",
		Share:              "make a .elo file for friends, without your worlds and personal files",
		IncludeWorlds:      "include the worlds in what you share",
		IncludePersonal:    "include your settings, servers, and maps in what you share",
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
		RemoveIcon:         "Go back to the default icon",
		Force:              "Remove it even though other addons require it",
		Migrate:            "Replace the addons by the ones for the new version",
		RemoveIncompatible: "With --migrate, also move incompatible addons to the backup",
		ReleaseVersion:     "exact `version`, such as v0.7.0",
		Purge:              "Also delete every instance, forever",
		InstallFolder:      "`folder` where Elo is installed",
		CommandFolder:      "`folder` of the elo command",
		Repository:         "GitHub `repository` with the releases",
		InstalledVersion:   "`version` being installed",
		Terminal:           "`command` of the terminal that the shortcut opens",
		ConfigureShortcut:  "Choose the terminal of the shortcut again",
		NoShortcut:         "Do not create a shortcut",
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
	Program: ProgramMessages{
		ChooseTerminal:  "Which terminal should the Elo shortcut open?",
		ChoiceHint:      "Number (Enter for 1):",
		OtherTerminal:   "Another one",
		TerminalCommand: "Command of the terminal:",
		WithoutShortcut: "No shortcut",
		Installed: func(version, command string) string {
			return "Elo " + version + " is installed. Run it with: " + command
		},
		ShortcutCreated: func(path string) string {
			return "Shortcut created: " + path
		},
		ShortcutFailed: func(cause string) string {
			return "Elo works, but the shortcut could not be finished: " + cause
		},
		NotInSearchPath: func(folder string) string {
			return folder + " is not in your PATH. Add it to run elo from any folder."
		},

		UpToDate: func(version string) string {
			return "Elo " + version + " is already the newest version."
		},
		ConfirmUpdate: func(current, version string) string {
			return "Update Elo from " + current + " to " + version + "?"
		},
		UpdateCancelled: "Update cancelled.",
		Downloading: func(version string) string {
			return "Downloading Elo " + version + "..."
		},

		Update:           "Update",
		LookForUpdate:    "Look for updates",
		RestartsAfter:    "Your instances are not touched, and Elo opens again when it finishes.",
		WhereToUpdate:    "To install it, use the button in the main menu.",
		Uninstall:        "Uninstall",
		DeleteEverything: "Delete everything",
		UpdateTo: func(version string) string {
			return "Update to " + version
		},
		Available: func(version string) string {
			return "Elo " + version + " is out"
		},

		NoDataFound: func(home string) string {
			return "There is no Elo data in " + home + ", so nothing there will be deleted."
		},
		ConfirmUninstall: func(home string) string {
			return "Uninstall Elo? Your instances stay in " + home + "."
		},
		ConfirmPurge: func(home string) string {
			return "Uninstall Elo and delete every instance in " + home + " forever, worlds included?"
		},
		UninstallCancelled: "Uninstall cancelled.",
		Uninstalled: func(home string) string {
			return "Elo was uninstalled. Your instances are still in " + home + "."
		},
		Purged: "Elo and its data were removed.",
		LeftBehind: func(folder string) string {
			return folder + " was kept because it has files that Elo did not create."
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
		IconChosen: func(name string) string {
			return "'" + name + "' has a new icon."
		},
		IconRemoved: func(name string) string {
			return "'" + name + "' has the default icon again."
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
		LacksLoader: func(instance string) string {
			return "Instance '" + instance + "' is vanilla, so the game will not load mods. To use them, create an instance with the loader that they need."
		},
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
			return fmt.Sprintf("The modpack brought new files. Activate '%s' again so the game uses them.", instance)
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
			Shared:           "shared until the next switch",
		},
	},
	Files: FileMessages{
		FileColumn:   "FILE",
		OwnerColumn:  "WHO HAS IT",
		None:         "There is nothing beside the standard folders.",
		EachInstance: "each instance",
		AllInstances: "all instances",
		NotChosen:    "all instances (unknown to Elo)",
		Chosen: func(path, owner string) string {
			return path + " now belongs to " + owner + ". It applies the next time you activate an instance."
		},
	},
	Replicas: ReplicaMessages{
		MyMinecraft:   "My Minecraft",
		FromMinecraft: "Copy my Minecraft",
		Copy:          "Copy",
		Duplicate:     "Duplicate",
		Copying:       "Copying",

		UnknownField: "Files that Elo does not know",
		LeaveUnknown: "Leave out",
		CopyUnknown:  "Copy too",

		Contents: "What will be copied:",
		Files: func(count int) string {
			return fmt.Sprintf("%d %s", count, plural(count, "file", "files"))
		},
		Size: sizeOf,
		Unknown: func(paths []string) string {
			return "Left out, because Elo does not know them: " + strings.Join(paths, ", ") + "."
		},
		Shared: func(paths []string) string {
			return "Every instance keeps using: " + strings.Join(paths, ", ") + "."
		},
		OriginalsStay: "Your files stay where they are.",

		Confirm: func(instance, size string) string {
			return fmt.Sprintf("Create '%s' with a copy of %s?", instance, size)
		},
		Progress: func(name string, _, _, percent int) string {
			return fmt.Sprintf("Copying (%d%%): %s", percent, name)
		},
		Cancelled: "Copy cancelled.",
	},
	Exports: ExportMessages{
		Export:     "Export",
		Import:     "Import",
		Complete:   "Everything, for me (.elo)",
		Friends:    "For friends, works offline (.elo)",
		Modpack:    "Modpack, for other launchers (.mrpack)",
		Exporting:  "Exporting",
		Extracting: "Importing",

		PathField:          "Where to save",
		PackVersionField:   "Version of the modpack",
		LoaderVersionField: "Version of the mod loader",
		WorldsField:        "Worlds",
		PersonalField:      "Personal files",
		LeaveOut:           "Leave out",
		Include:            "Include",

		Contents:      "What goes in the file:",
		NothingInside: "  nothing",
		Linked: func(count int) string {
			return fmt.Sprintf("%d %s from Modrinth, as links.", count, plural(count, "addon", "addons"))
		},
		Copied: func(paths []string) string {
			return "Not found on Modrinth, so they go inside: " + strings.Join(paths, ", ") + ". Check if their licenses let you share them."
		},
		LeftOut:         func(paths []string) string { return "Left out: " + strings.Join(paths, ", ") + "." },
		CompleteWarning: "The file has your worlds, servers, and settings. To send it to somebody else, choose the export for friends.",
		SettingsWarning: "The settings of mods may have passwords or addresses of private servers. Check them before you share.",

		Confirm:   func(path, size string) string { return fmt.Sprintf("Save %s in %s?", size, path) },
		Done:      func(path string) string { return "Saved in " + path },
		Cancelled: "Export cancelled.",
		ConfirmImport: func(instance, size string) string {
			return fmt.Sprintf("Create '%s' with %s?", instance, size)
		},
		ImportProgress: func(name string, _, _, percent int) string {
			return fmt.Sprintf("Importing (%d%%): %s", percent, name)
		},
		Progress: func(name string, _, _, percent int) string {
			return fmt.Sprintf("Exporting (%d%%): %s", percent, name)
		},
	},
	Interface: InterfaceMessages{
		Instances: "Instances",
		Addons:    "Addons",
		Settings:  "Settings",
		Help:      "Help",
		Quit:      "Quit",

		HomeHints:      "↑↓ choose · enter open · q quit",
		InstancesHints: "enter open · a activate · n new",
		WindowHints:    "enter confirm · esc back",
		AreaHints:      "tab next area · enter confirm · esc back",
		DialogHints:    "tab next · enter confirm · esc cancel",
		TipHint:        " · i explain",

		Idle:       "No active instance",
		DeleteMine: "Delete mine",
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("These files of yours will be deleted forever, and deactivating will not bring them back:\n\n%s\n\nActivate '%s' anyway?", strings.Join(paths, "\n"), name)
		},
		Browse: "Browse…",
		TooSmall: func(neededWidth, neededHeight, width, height int) string {
			return fmt.Sprintf("Make the terminal larger.\nElo needs %d×%d, and this one has %d×%d.", neededWidth, neededHeight, width, height)
		},
		Playing: func(name string) string {
			return "● " + name + " is active"
		},
		Attention: func(name string) string {
			return "▲ Problem in " + name + ": see Settings"
		},

		Working:     "Working… do not close Elo.",
		Downloading: "Downloading",
		Cancelled:   "Cancelled",
		HelpText: `Each instance has its own mods, settings, and worlds.
Activate one and open Minecraft in your usual launcher.
Deactivate it to get your own files back.

Keyboard
tab and shift+tab change the area
esc goes back · x closes · t theme
i explains what is selected, when the title bar has an "i"
- minimizes · + maximizes
shift+arrows move · ctrl+arrows resize

Mouse
Drag the title bar, the edges, and the scroll bars.
Double click opens an item.`,
		Done:    "Done!",
		Problem: "It did not work",

		Activate:       "Activate",
		Create:         "New instance",
		Open:           "Open",
		Import:         "Import file",
		RemoveInstance: "Remove instance",
		Deactivate:     "Deactivate",
		Remove:         "Remove",
		Cancel:         "Cancel",
		Accept:         "OK",
		Save:           "Save",

		RestoreOriginals: "Restore my files",
		Activated: func(name string) string {
			return name + " is active. Now open Minecraft in your launcher."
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

		NewInstance:  "New instance",
		NameField:    "Name",
		VersionField: "Minecraft version",
		LoaderField:  "Mod loader",

		GameSettingsField: "Game settings",
		CurrentSettings:   "The ones I use now",
		DefaultSettings:   "The defaults of the game",

		Library:      func(count int) string { return fmt.Sprintf("Your instances (%d)", count) },
		FindModpack:  "Find a modpack",
		EmptyLibrary: "You have no instances yet.\n\nCopy the Minecraft that you already have, create an empty one, or find a ready modpack.",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Permanently remove instance '%s'?\n\nIts mods, settings, and worlds are deleted.", name)
		},
		ConfirmRemovalInUse: func(name string) string {
			return fmt.Sprintf("Instance '%s' is in use.\n\nDeactivate it, get your files back, and remove it for good? Its mods, settings, and worlds are deleted.", name)
		},
	},
	Tips: TipMessages{
		Activate:       "Minecraft starts to use the mods, worlds, and settings of this instance. Yours are kept safe and come back when you deactivate it.\n\nThen just open the game in your usual launcher.",
		Deactivate:     "Your own files come back to Minecraft. The instance keeps everything it has.",
		Import:         "Uses a file from your computer: a .mrpack modpack, or an instance that Elo exported as .elo.",
		AddModpackFile: "Adds what a .mrpack file has to this instance. Both must have the same version and mod loader.",
		ChangeVersion:  "Takes the instance to another Minecraft version, and updates the addons too if you want.\n\nElo does not install Minecraft: choose the same version in your launcher.",
		CleanUp:        "Some mods bring others that they need. This removes the ones that nothing uses anymore. What you installed stays.",
		ImageFile:      "PNG, JPEG, or WebP. You can drag the file to the terminal.",
		AddonStates:    "Managed: installed by Elo, which knows the version and what it needs.\n\nExternal: you put the file there. Choose Manage and Elo takes care of it, without moving it.\n\nModified: the file changed after it was installed.\n\nMissing: the file is gone, but can be downloaded again.",
		NewInstance:    "Creates an instance just for this modpack, with the right version and loader.",
		AddHere:        "Adds the modpack to the instance that you chose, together with what it already has.",
		StatusTable:    "Link: the instance that the folder comes from.\n\nOriginal: what happened to the folder that you had.\n\nState: whether it is as Elo left it.",
		Files:          "What is in your Minecraft beside mods, worlds, and the other usual folders.\n\nSeparate: each instance has its own. One that has none starts with a copy of what you had before Elo.\n\nShared: every instance uses the one in your Minecraft.\n\nA change applies the next time you activate an instance.",
		GameSettings:   "Keys, video, and the other choices of options.txt. After that, each instance keeps its own.",
		FromMinecraft:  "Makes an instance with the mods, worlds, and settings that you use now.\n\nThey are only copied: your Minecraft stays as it is.",
		Unknown:        "Something in your Minecraft that Elo cannot tell if it belongs to the instance. You see the list before the copy.\n\nTo choose one by one, use Settings, Files.",
		Duplicate:      "Makes another instance with everything that this one has, including the worlds. It is good to try something new without risk.",
		Export:         "Saves the instance in one file. The complete one is for you, and the modpack is for other people.",
		ExportPath:     "The folder must exist, and no file is overwritten.",
		LoaderVersion:  "Whoever uses the modpack needs it. Your launcher shows it, such as 0.16.5 for Fabric.",
		Worlds:         "Other people would receive your worlds.",
		Personal:       "Your keys and video settings, the list of servers, and the maps of the worlds you visited.",
		Name:           "Letters, numbers, _ and -.",
		Version:        "The same one that you choose in your launcher, such as 1.21.1.",
		Loader:         "What makes mods work. Elo does not install it: do that in your launcher. For a game without mods, use vanilla.",
		PackFile:       "You can drag the file to the terminal.",
		Platform:       "The mod that shows shaders. Iris works with Fabric, Quilt, and NeoForge. OptiFine is an older option.",
		Policy:         "Addons made for one version almost never work in another.",
		MinecraftPath:  "Where your launcher keeps the game.",
	},
	Guide: GuideMessages{
		Title:            "Setup guide",
		Terminal:         "Terminal of the shortcut",
		TerminalPurpose:  "The Elo shortcut in the menu of the system opens this one.",
		Minecraft:        "Where is your Minecraft?",
		MinecraftPurpose: "Nothing changes there until you activate an instance.",
		Next:             "Next",
		Back:             "Back",
		Skip:             "Use suggestions",
		Finish:           "Finish",
		Saved:            "Your choices were saved.",
	},
	Settings: SettingsMessages{
		Appearance: "Appearance",
		Files:      "Files",
		Minecraft:  "Minecraft",
		About:      "About",

		Theme:             "Theme",
		ThemePurpose:      "Colors and landscape",
		Language:          "Language",
		LanguagePurpose:   "Used here and in the commands",
		SystemLanguage:    "Same as system",
		Animations:        "Animations",
		AnimationsPurpose: "Windows and clouds that move",
		Icons:             "Icons",
		IconsPurpose:      "Pictures of addons and instances",
		On:                "On",
		Off:               "Off",

		ChangeDirectory:  "Change folder",
		DirectoryField:   ".minecraft folder",
		DirectoryChanged: func(path string) string { return "Elo now uses " + path },

		Separate:         "Separate",
		SeparatePurpose:  "Each instance has its own",
		Shared:           "Shared",
		SharedPurpose:    "Every instance uses the same one",
		NotChosen:        "Not chosen",
		NotChosenPurpose: "Elo does not know it. For now, every instance uses the same one",

		VersionLabel: "Version",
		DataLabel:    "Your data",
		ProjectLabel: "Project",
		AboutText:    "Elo is not a launcher. It takes care of mods, worlds, and settings, and you play in the launcher that you already use.",
	},
	Workshop: WorkshopMessages{
		About:    "Instance",
		Actions:  "Actions",
		Selected: "Details",
		Addons:   func(count int) string { return fmt.Sprintf("Addons (%d)", count) },
		NoAddons: "Nothing here yet. Choose Add addons to start.",

		AddAddons:      "Add addons",
		AddModpackFile: "Add .mrpack file",
		ChangeVersion:  "Change version",
		CleanUp:        "Remove unused addons",
		ChangeIcon:     "Change icon",
		AnotherImage:   "Choose another image",
		DefaultIcon:    "Use the default icon",
		ImageField:     "Path of the image",
		Adopt:          "Manage",
		DownloadAgain:  "Download again",
		Continue:       "Continue",

		FileLabel:   "File",
		AddedByHand: "You put this file here. Elo does not take care of it yet.",
		ChosenByYou: "You installed it.",
		NotNeeded:   "It came with another addon, and nothing uses it anymore.",
		NeededBy:    func(names string) string { return "Used by " + names },

		ConfirmAdoption: "Let Elo take care of this file? It stays where it is.",
		ModifiedWarning: "This file was changed after it was installed. Elo cannot recover the changes.",
		OnlyCopyWarning: "Elo cannot download this file again.",

		PathField:        "Path of the .mrpack file",
		ImportField:      "Path of the .mrpack or .elo file",
		NewVersionField:  "New Minecraft version",
		PolicyField:      "And the addons?",
		MigrateAddons:    "Update the ones that work",
		MigrateAndRemove: "Update, and remove the others",
		KeepAddons:       "Leave them as they are",
	},
	Browser: BrowserMessages{
		Search:        "Search",
		Kind:          "Type",
		Target:        "Install in",
		PlatformField: "Shader mod",

		Mods:          "Mods",
		ResourcePacks: "Resource packs",
		Shaders:       "Shaders",
		Modpacks:      "Modpacks",
		Mod:           "Mod",
		ResourcePack:  "Resource pack",
		Shader:        "Shader",
		AnyVersion:    "Choose…",

		Results:      func(shown, total int) string { return fmt.Sprintf("Results (%d of %d)", shown, total) },
		Searching:    "Searching…",
		Downloads:    func(count string) string { return count + " downloads" },
		ChooseTarget: "To install it, choose an instance in \"Install in\", above.",

		Install:          "Install",
		NewInstance:      "Create instance",
		AddHere:          "Add to instance",
		ConfirmInstall:   func(instance string) string { return "Install in " + instance + "?" },
		Installed:        func(name, instance string) string { return name + " is installed in " + instance + "." },
		AlreadyInstalled: "Already installed",
		InPlace: func(kind, name, version, instance string) string {
			return fmt.Sprintf("The %s %s is already in %s, with version %s. Nothing was downloaded.", strings.ToLower(kind), name, instance, version)
		},
	},
	Errors: ErrorMessages{
		NotInstalled:      "This Elo did not come from the installer, so it cannot update or uninstall itself.",
		SystemUnsupported: "The installer does not support this system yet.",
		OccupiedPath: func(path string) string {
			return "Elo did not create this, so it will not replace it: " + path
		},
		TerminalNotFound: func(command string) string {
			return "Terminal not found: " + command + ". To choose another one, run the installer again with --configure-shortcut."
		},
		InvalidVersion: func(text string) string {
			return "Invalid version: " + text + ". Use a version such as v0.7.0."
		},
		InvalidRepository: func(text string) string {
			return "Invalid repository: " + text + ". Use the form owner/name."
		},
		ReleaseNotFound: func(version string) string {
			return "Version " + version + " does not exist."
		},
		CorruptRelease: func(file string) string {
			return "The download was refused because it does not match what was published: " + file
		},
		ReleasesFailed: func(cause string) string {
			return "Could not reach the Elo releases: " + cause
		},
		UpdateFailed: func(cause string) string {
			return "The update did not finish, and the previous version is still in use: " + cause
		},
		UnsafeHome: func(path string) string {
			return "Elo will not delete this folder, because it holds more than its data: " + path
		},
		DataInside: func(path string) string {
			return "Your instances are inside the installation folder and would be deleted with it: " + path + ". Move them first, or use --purge."
		},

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
		NotChoosable: func(path string) string {
			return "'" + path + "' cannot be separated or shared. Run 'elo files' to see what can."
		},
		MinecraftInUse: func(instance string) string {
			return "Deactivate '" + instance + "' first, so your own files go back to Minecraft and can be copied."
		},
		NothingToCopy: func(path string) string {
			return "There are no mods, worlds, or settings to copy in " + path + "."
		},
		VersionNeeded:    "Elo could not tell which version you play. Use --version and --loader.",
		FileExists:       func(path string) string { return path + " already exists. Choose another name." },
		FolderMissing:    func(path string) string { return "The folder " + path + " does not exist." },
		UnknownFormat:    func(path string) string { return "The name '" + path + "' must end with .elo or .mrpack." },
		ExportOption:     "--pack-version and --loader-version are only for .mrpack files. With a .elo file, --include-worlds and --include-personal need --share.",
		InvalidParcel:    func(path string) string { return path + " is damaged or is not an instance exported by Elo." },
		NewerParcel:      "This file was made by a newer version of Elo. Update Elo and try again.",
		PackNeedsVersion: "A modpack needs a Minecraft version. Choose Change version, or run 'elo instances version'.",
		PackNeedsLoader: func(loader string) string {
			return "Tell the version of " + loader + " that the modpack needs. Your launcher shows it."
		},
		PackWithoutLoader: func(loader string) string { return "The .mrpack format does not work with '" + loader + "'." },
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
		StillManaging: "Deactivate the instance first, so your files go back to the right folder.",
		Busy:          "Another Elo command is running. Wait for it to finish and try again.",
		PartialReset:  "Reset incomplete: everything else was restored. Solve the problems above and run 'elo instances reset' again.",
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
		Crashed:       "The interface stopped because of a defect in Elo. Nothing else is running. Please report it with the text above: https://github.com/3nderXP/elo/issues",
		Interrupted:   "Interrupted. Nothing was changed.",

		FileNotFound: func(path string) string {
			return "File not found: " + path
		},
		NotAnImage: func(path string) string {
			return "Elo cannot read this image. Use a PNG, JPEG, or WebP file: " + path
		},
		ImageTooLarge: func(path string, side int) string {
			return fmt.Sprintf("The image is too large. The limit is %d pixels on each side and 32 MiB: %s", side, path)
		},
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
