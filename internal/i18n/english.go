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
			Summary: "Choose the .minecraft folder that Elo uses",
			Details: `Initialize Elo with an existing .minecraft directory. No files are moved.

Without Minecraft yet, --without-minecraft lets you create, import, and prepare instances.
Later, --minecraft-path tells where the game is.`,
		},
		Instances: CommandHelp{
			Summary: "Create, activate, list, reset, or remove instances",
			Details: "Create, activate, list, reset, or remove instances.",
		},
		CreateInstance: CommandHelp{
			Summary: "Create an empty instance",
			Details: `Create an empty instance. Names accept letters, numbers, "_", and "-".
Version defaults to "unknown" and loader defaults to "vanilla".

Elo records the version and the loader. Play installs Fabric, Quilt, Forge, and NeoForge when the
launcher does not have them. The game is installed in the launcher.`,
		},
		ListInstances: CommandHelp{
			Summary: "List existing instances",
			Details: "List every instance with its version, loader, and active status.",
		},
		Unlock: CommandHelp{
			Summary: "Open something exclusive with a secret code",
			Details: `Uses the internet only once. What the code opens stays in this computer.`,
		},
		Update: CommandHelp{
			Summary: "Update Elo",
			Details: `Installs the newest version, or the one in --version. It is a stable one, unless you turned on the
test versions in Settings, System. If something fails, the current version stays in use.`,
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
			Details: `Opens Elo in the terminal chosen for the shortcut. The shortcut runs it.`,
		},
		Shortcut: CommandHelp{
			Summary: "Choose the terminal that the shortcut opens",
			Details: `Elo runs inside a terminal, and the shortcut in the menu of the system opens one.
Without a subcommand, shows which one it is.`,
		},
		ListTerminals: CommandHelp{
			Summary: "List the terminals that Elo found",
			Details: "List the terminals that Elo found. The one of the shortcut has an asterisk.",
		},
		SetTerminal: CommandHelp{
			Summary: "Make the shortcut open another terminal",
			Details: `Accepts the name of a terminal, its command, or the path of its program.

When Elo does not know the terminal, it opens test windows to find out how to use it. You
can also write the complete command, in quotes and with {cmd} in the place of the program
to run.`,
		},
		TestTerminal: CommandHelp{
			Summary: "Open a test window in the terminal of the shortcut",
			Details: `Opens a small window in the terminal of the shortcut and asks whether it worked. If it did
not, Elo tries the other ways that terminals use, and saves the one that works.`,
		},
		RemoveShortcut: CommandHelp{
			Summary: "Remove the shortcut from the menu of the system",
			Details: `Remove the shortcut from the menu of the system. Elo still opens by typing elo. To have
the shortcut again, use "elo shortcut set".`,
		},
		Look: CommandHelp{
			Summary: "Look for a new version of Elo",
			Details: `Asks GitHub which version of Elo is the newest, and shows nothing. The other commands run it.`,
		},
		InstanceIcon: CommandHelp{
			Summary: "Choose the image of an instance",
			Details: `Use an image from the computer as the icon of an instance. Elo keeps a copy, so the
original file can be moved or deleted. PNG, JPEG, WebP, and GIF are accepted.`,
		},
		RemoveInstance: CommandHelp{
			Summary: "Delete an instance forever",
			Details: `Delete an instance forever, with everything in it, including its worlds.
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
           internet. Use --share to send it to friends
  .mrpack  a modpack for other people, which most launchers can open

What goes to other people has your game settings, such as keys, video, and the order of
the resource packs, so it is ready to play. Your worlds, your list of servers, and your
maps stay out unless you include them.

Elo shows what goes in the file first, and never overwrites another one.`,
		},
		ActivateInstance: CommandHelp{
			Summary: "Activate or switch to an instance",
			Details: `Activate an instance or switch from the current one. Backup mode preserves the
original directories and is the default. Replace mode permanently removes the
real directories it finds, after confirmation.

If Elo is interrupted, run the same command again to continue.`,
		},
		PlayInstance: CommandHelp{
			Summary: "Activate an instance and start the game with your launcher",
			Details: `Activate an instance, or switch to it, and start the game with your launcher. Elo asks
which launcher to use when it finds more than one, and remembers the answer.

Legacy Launcher, Prism Launcher, PolyMC, MultiMC, and ATLauncher start the game by
themselves, when they already have the version of the instance. In any other case, Elo
opens the launcher and says what to choose, and you start the game there.

When the launcher does not have the loader of the instance, Elo asks and installs it.
Launchers with a folder for each profile, such as Prism Launcher, install it themselves.`,
		},
		ResetInstances: CommandHelp{
			Summary: "Deactivate the instance and bring your files back",
			Details: `Remove the links made by Elo and restore the preserved original directories.
Data previously removed by replace mode cannot be restored.`,
		},
		Status: CommandHelp{
			Summary: "Show where each folder of Minecraft comes from",
			Details: `Show the active instance and check its links and backups. The exit code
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
			Summary: "Search, install, and take care of the addons of an instance",
			Details: `Search, install, and take care of the mods, resource packs, and shaders of an instance.`,
		},
		SearchAddons: CommandHelp{
			Summary: "Search public projects",
			Details: `Search public projects. Types: mod, modpack, resourcepack, shader. The modpacks of
Feed The Beast are in --provider ftb.

The instance filters by Minecraft version, and also by loader when the type is
mod. Without --instance, the active one is used.`,
		},
		InstallAddon: CommandHelp{
			Summary: "Install an addon and what it needs",
			Details: `Install a compatible addon and the addons it requires. The plan is shown before
anything changes. Existing files are never overwritten, and a file that is
already the right one is reused. Elo reads the requirements inside each mod, and warns when
something would not work.

A shader requires --platform iris or --platform optifine.`,
		},
		ListAddons: CommandHelp{
			Summary: "List the addons of an instance",
			Details: `List the addons of an instance. The state is installed, changed, missing, by
hand, which is a file that you put there, or off, which the game does not open. "off in 26.4"
is what does not work in 26.4, and comes back in a version where it works. A locked addon
stays at its version.`,
		},
		AdoptAddon: CommandHelp{
			Summary: "Let Elo take care of a file that you added",
			Details: `Elo starts to take care of the files that you added, so that it can update them. Without a
path, it looks for all of them on Modrinth. Only the hash of each file is sent.

With a path, it is one file directly inside mods, resourcepacks, or shaderpacks, even when
Modrinth does not have it. Nothing is moved or copied.`,
		},
		RemoveAddon: CommandHelp{
			Summary: "Remove an addon from an instance",
			Details: `Remove an addon, and the dependencies that nothing else needs. What you installed
yourself always stays. --keep-dependencies removes only the addon, and --file removes one
exact file, even when it is external or modified.

When other addons require it, Elo lists them and asks again. --yes does not
accept this question; --force does, and the other addons may stop working.`,
		},
		UpdateAddons: CommandHelp{
			Summary: "See and install newer versions of the addons",
			Details: `Without an addon, list the newer versions and what each one means: safe, needs others, or
breaks another addon. With addons, or with --all, install them.

--all leaves out what would break something. The addons of a modpack wait for its next
version, unless you use --include-modpack. Locked addons and files that you changed stay.

Your settings, controls, and worlds are not reset. The settings of each mod that changes
are copied before, and 'elo addons undo' goes back.`,
		},
		PinAddon: CommandHelp{
			Summary: "Keep an addon at its version",
			Details: `Keep an addon at its version. No update changes it, not even the one of the modpack.`,
		},
		UnpinAddon: CommandHelp{
			Summary: "Let an addon be updated again",
			Details: `Let an addon be updated again.`,
		},
		DisableAddon: CommandHelp{
			Summary: "Turn off addons without removing them",
			Details: `The files stay in the instance with .disabled at the end of the name, and the game does not
open them. What does not work without them is turned off too. The settings stay.

A world that you open without a mod may lose the blocks and items of that mod.

--file turns off one exact file, even one that Elo does not take care of. 'elo addons undo'
goes back.`,
		},
		EnableAddon: CommandHelp{
			Summary: "Turn on addons that are off",
			Details: `Turn on addons that are off, and what they need. One that did not work in the Minecraft
version of the instance is updated, when there is a version for it now.

When something would still not work, Elo shows it and asks again. --yes does not accept
this question; --force does.`,
		},
		CheckAddons: CommandHelp{
			Summary: "Find what may keep the game from opening",
			Details: `Find missing dependencies, incompatible or repeated mods, mods for another loader or
version, and files that are damaged, missing, or changed. Each problem comes with what
solves it. It works offline and only reads files.

The command fails when it finds a problem.`,
		},
		UndoChange: CommandHelp{
			Summary: "Go back to before the last change of the addons",
			Details: `Go back to before the last change: an installation, an update, a removal, another
Minecraft version, or another version of the modpack. Repeat it to go back further.

What changed after that is not lost: the file is kept beside the old one, with .previous at
the end of its name.`,
		},
		ListChanges: CommandHelp{
			Summary: "List the changes that can be undone",
			Details: `List the changes that can be undone, and how much disk each one takes. Elo keeps the last
five of each instance.`,
		},
		Channel: CommandHelp{
			Summary: "Show or choose which versions Elo offers",
			Details: `Show or choose which versions Elo offers: release, beta, or alpha. A less finished one
includes the ones before it. An addon that only has a beta is still offered.`,
		},
		UpdateModpack: CommandHelp{
			Summary: "Update the modpack of an instance",
			Details: `Change to the newest version of the modpack for the same Minecraft version, to the one in
--pack-version, or to a .mrpack file.

What you added, removed, or changed stays. When you and the modpack changed the same
settings, yours stay and Elo lists them; with --replace-changed, the ones of the modpack
win. Worlds, the choices in options.txt, and the list of servers stay. 'elo addons undo'
goes back.`,
		},
		Provider: CommandHelp{
			Summary: "Show or change the preferred provider",
			Details: `Show, list, or change the provider used to search and install addons. The option --provider
chooses another one for a single command.`,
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
			Details: `Create an instance from a modpack, which is a local .mrpack file or a project that Elo
downloads, or from a .elo file that Elo exported. Everything is checked before the instance
appears. The projects come from Modrinth, or from Feed The Beast with --provider ftb.

Elo records the loader of the modpack. Play installs it when the launcher does not have it.`,
		},
		ChangeVersion: CommandHelp{
			Summary: "Change the Minecraft version of an instance",
			Details: `Change the Minecraft version of an instance. Elo shows first what the change means for
every addon.

With --migrate, the addons are replaced by the ones for the new version. The ones that do
not work in it are turned off, and come back by themselves in a version where they work.
'elo addons undo' goes back.

Without --migrate, only the recorded version changes. The content of a modified file is
never touched.`,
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
		WithoutMinecraft:   "start without the game, and choose its folder later",
		MinecraftPath:      "`path` of the .minecraft directory (without it, the setup guide opens)",
		MinecraftVersion:   "Minecraft `version`",
		Loader:             "mod `loader`, such as fabric or neoforge",
		DefaultSettings:    "start with the default settings of the game, instead of a copy of yours",
		IncludeUnknown:     "also copy the files that Elo does not know",
		PackVersion:        "`version` of the modpack (default 1.0.0)",
		LoaderVersion:      "`version` of the mod loader, when Elo does not know it",
		Share:              "make a .elo file for friends, ready to play, without your worlds, servers, and maps",
		IncludeWorlds:      "include the worlds in what you share",
		IncludePersonal:    "include your list of servers and your maps in what you share",
		WithoutSettings:    "leave your keys, video, and other game settings out of what you share",
		Mode:               "what to do with existing directories: backup or replace",
		ResetFirst:         "Restore the original directories first if the instance is active",
		AddonType:          "addon `type`: mod, modpack, resourcepack, or shader",
		Instance:           "`name` of the instance",
		Provider:           "`provider` of the addon",
		Limit:              "`number` of results, from 1 to 100",
		Platform:           "shader `platform`: iris or optifine",
		DryRun:             "Show the plan without changing anything",
		File:               "relative `path` of the file, such as mods/example.jar",
		KeepDependencies:   "Remove only the addon, and keep what it needed",
		AllAddons:          "Update everything that works together",
		IncludeModpack:     "With --all, also update the addons of the modpack",
		Channel:            "Accept versions up to this `channel`: release, beta, or alpha",
		Changelog:          "Show what is new in each version",
		AcceptProblems:     "Continue even though something may stop working",
		OtherPackVersion:   "`version` of the modpack, instead of the newest one",
		ReplaceChanged:     "Use the files of the modpack where both of you changed them",
		RemoveIcon:         "Go back to the default icon",
		Force:              "Remove it even though other addons require it",
		Migrate:            "Replace the addons by the ones for the new version",
		RemoveIncompatible: "With --migrate, remove the incompatible addons instead of turning them off",
		ReleaseVersion:     "exact `version`, such as v0.7.0",
		Purge:              "Also delete every instance, forever",
		InstallFolder:      "`folder` where Elo is installed",
		CommandFolder:      "`folder` of the elo command",
		Repository:         "GitHub `repository` with the releases",
		InstalledVersion:   "`version` being installed",
		Terminal:           "`command` of the terminal that the shortcut opens",
		ConfigureShortcut:  "Choose the terminal of the shortcut again",
		NoShortcut:         "Do not create a shortcut",
		Launcher:           "`launcher` to open and remember: a command, a file, or its name in the menu",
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
	Shortcut: ShortcutMessages{
		Title: "Shortcut",
		Opens: func(terminal string) string { return "The shortcut opens Elo in " + terminal + "." },
		OpensOnly: func(terminal string) string {
			return "The shortcut opens " + terminal + ". There, type elo to open Elo."
		},
		None:      "There is no shortcut. Elo opens by typing elo in a terminal.",
		NoneFound: "Elo found no terminal on this computer.",
		Removed:   "The shortcut was removed. Elo still opens by typing elo in a terminal.",
		Lost: func(terminal string) string {
			return "The terminal of the shortcut is not installed anymore: " + terminal + "."
		},
		HowToChoose:   "To choose another one, run: elo shortcut set <terminal>",
		WhereToChoose: "Choose another one in Settings, System, Shortcut.",
		HowToTest:     "To check that it opens, run: elo shortcut test",

		Another:    "Another terminal…",
		Test:       "Test the current one",
		Field:      "Terminal",
		HowToWrite: "Type the command that opens the terminal, such as kitty, or the complete path of its program.\n\nIf you know how it runs a program, type the complete command, with {cmd} in the place of the program:\nmyterm --run {cmd}\n\nElo opens a small window to test it.",
		Testing:    "Testing the terminal",
		TestingIn: func(terminal string) string {
			return "Opening a test window in " + terminal + ". This may take some seconds, and more than one window may open."
		},
		InTheWindow: "It worked! This is the test window of Elo.\n\nGo back to Elo and say that you saw this message.\nThen press Enter to close this window.",
		Question: func(terminal string) string {
			return "Did a window of " + terminal + " open and say that it worked?"
		},
		QuestionOfElo: func(terminal string) string { return "Did Elo open in a new window of " + terminal + "?" },
		Works:         "Yes, it worked",
		TryAnother:    "No",
		ByHand: func(terminal string) string {
			return "Elo could not open itself in " + terminal + ". The shortcut will open only the terminal, and there you type elo.\n\nYou can choose another terminal, or write its complete command with {cmd}."
		},
		Unproven: "Elo does not know this terminal, so it may not open.",
	},
	Program: ProgramMessages{
		ChooseTerminal:  "Elo runs inside a terminal. Which one should open when you click the Elo shortcut?",
		ChoiceHint:      "Number (Enter for 1):",
		OtherTerminal:   "Another terminal",
		TerminalCommand: "Command of the terminal, such as kitty, or complete path of the program:",
		WithoutShortcut: "No shortcut: open by typing elo",
		Installed: func(version, command string) string {
			return "Elo " + version + " is installed. Run it with: " + command
		},
		ShortcutCreated: func(path string) string {
			return "Shortcut created: " + path
		},
		ShortcutFailed: func(cause string) string {
			return "Elo works, but the shortcut could not be finished: " + cause
		},
		NewTerminalNeeded: "To use the 'elo' command, open a new terminal.",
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
		HowToUpdate: func(version string) string {
			return "Elo " + version + " is out. To install it, run: elo update"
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
		WithoutMinecraft: "Elo is ready, without Minecraft for now. You can create, import, and prepare instances. When you have the game, choose its folder in Settings, Minecraft, or run 'elo init --minecraft-path <path>'.",
	},
	Instances: InstanceMessages{
		NameColumn:    "NAME",
		VersionColumn: "VERSION",
		LoaderColumn:  "LOADER",
		StatusColumn:  "STATUS",
		Active:        "active",
		None:          "No instances found.",
		Created: func(name string) string {
			return "Instance '" + name + "' created."
		},
		Removed: func(name string) string {
			return "Instance '" + name + "' deleted."
		},
		IconChosen: func(name string) string {
			return "'" + name + "' has a new icon."
		},
		IconRemoved: func(name string) string {
			return "'" + name + "' has the default icon again."
		},
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Delete instance '%s' forever?", name)
		},
		RemovalCancelled: "Removal cancelled.",

		Activated: func(name string) string {
			return "Active instance: " + name
		},
		ConfirmActivation: func(name string) string {
			return fmt.Sprintf("Activate '%s'? The files that Minecraft uses now are kept safe and come back when you deactivate it.", name)
		},
		ConfirmSwitch: func(previous, name string) string {
			return fmt.Sprintf("Switch from '%s' to '%s'?", previous, name)
		},
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("Activating '%s' in replace mode permanently deletes:\n  %s\nContinue?", name, strings.Join(paths, "\n  "))
		},
		ActivationCancelled: "Activation cancelled.",
		IgnoredPaths: func(paths []string) string {
			return "The game will not see these files of the instance, because Elo cannot put them in Minecraft:\n  " + strings.Join(paths, "\n  ")
		},

		Reset:          "Instance deactivated. Your files are back in Minecraft.",
		NothingToReset: "No instance is active.",
		ConfirmReset:   "Deactivate the instance and bring your files back to Minecraft?",
		ResetCancelled: "Nothing changed.",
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

		Managed:  "installed",
		Modified: "changed",
		Missing:  "missing",
		External: "by hand",

		Requested:  "addon",
		Dependency: "dependency",
		Download:   "download",
		Keep:       "already installed",
		Reuse:      "already there",
		Collide:    "name taken",
		Replace:    "update",
		Pinned:     "locked",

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
			return fmt.Sprintf("Let Elo take care of '%s'? It stays where it is.", file)
		},
		AdoptionCancelled: "Nothing changed.",
		Adopted: func(file string) string {
			return "Elo takes care of " + file + " now."
		},
		Recognized: func(count int) string {
			return fmt.Sprintf("Files identified: %d", count)
		},
		NoneRecognized: "There are no files to identify.",
		ConfirmRecognized: func(count int) string {
			return fmt.Sprintf("Let Elo take care of these files, without moving them? Total: %d.", count)
		},
		NotRecognized: func(names []string) string {
			return "Elo did not find out what these are, so they stay as they are:" + listed(names)
		},
		RepeatedFiles: func(files []string) string {
			return "Elo already has another version of these. Keep only one file of each:" + listed(files)
		},
		RecognizedDone: func(count int) string {
			return fmt.Sprintf("Files that Elo takes care of now: %d", count)
		},

		Dependents: func(name string) string {
			return fmt.Sprintf("Other installed addons require '%s' and may stop working:", name)
		},
		ConfirmDependents: "Remove it even though other addons require it?",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Remove addon '%s'?", name)
		},
		RemovalCancelled: "Removal cancelled.",
		Removed: func(name string) string {
			return "Removed: " + name
		},
		ConfirmRemovalOf: func(names []string) string { return "Remove " + strings.Join(names, ", ") + "?" },
		OnlyCopies: func(names []string) string {
			return "Elo cannot download these files again. You can undo this only while it is one of the last changes:" + listed(names)
		},
		RemovedAll: func(names []string) string { return "Removed: " + strings.Join(names, ", ") },
		RemovedTogether: func(names []string) string {
			return "Removed together: " + strings.Join(names, ", ")
		},
		AlsoLeave: func(names []string) string {
			return "Nothing else needs these, so they leave too:" + listed(names)
		},
		StillUsed: func(name string, users []string) string {
			if len(users) == 0 {
				return name + " stays, because you installed it."
			}
			return fmt.Sprintf("%s stays, because it is used by %s.", name, few(users, "and %d more"))
		},
		NoOrphans: "Everything is in use. There is nothing to remove.",
		Orphans:   "Addons that nothing uses anymore:",
		OrphansRemoved: func(count int) string {
			return fmt.Sprintf("Unused addons removed: %d", count)
		},
		KeptOrphan: func(reason string) string {
			return "Dependency kept. " + reason
		},
		MayNeed: func(names []string) string {
			return "Elo does not know what these need. They may miss something that leaves:" + listed(names)
		},
		CanUndo: "'elo addons undo' goes back.",

		Preferred: func(provider string) string {
			return "Preferred provider: " + provider
		},
		Providers:    "AVAILABLE PROVIDERS",
		ModpacksOnly: func(provider string) string { return provider + " (only modpacks)" },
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
		Kept: func(names string) string {
			return "You already have these, and they stay as they are: " + names + "."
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
			return fmt.Sprintf("The list of files of the modpack changed. Activate '%s' again so the game finds them.", instance)
		},
		LoaderNotInstalled: func(loader, minecraft string) string {
			return fmt.Sprintf("Elo does not install this loader. In your launcher, choose %s for Minecraft %s.", loader, minecraft)
		},
		LoaderWithPlay: func(loader string) string {
			return "If your launcher does not have " + loader + ", Play installs it or says what to do there."
		},
	},
	Switch: SwitchMessages{
		TurnOff: "Turn off",
		TurnOn:  "Turn on",

		Off:      "off",
		OffFor:   func(version string) string { return "off in " + version },
		OffByYou: "You turned it off. It comes back only when you turn it on.",
		WaitsForGame: func(version string) string {
			return "It does not work in Minecraft " + version + ". It comes back by itself in a version where it works."
		},
		ActionOff: "turn off",
		ActionOn:  "turn on",

		ConfirmOff: func(names []string) string {
			if len(names) == 1 {
				return "Turn off " + names[0] + "? It stays in the instance, but the game does not open it."
			}
			return "Turn off " + strings.Join(names, ", ") + "? They stay in the instance, but the game does not open them."
		},
		AlsoOff: func(names []string) string {
			return "These do not work without that, so they are turned off too:" + listed(names)
		},
		WorldWarning: "A world that you open without a mod may lose the blocks and items of that mod.",
		TurnedOff:    func(names []string) string { return "Turned off: " + strings.Join(names, ", ") },
		AlreadyOff:   func(names []string) string { return "Already off: " + strings.Join(names, ", ") },

		Plan:      func(instance string) string { return "What changes in " + instance + ":" },
		ConfirmOn: func(names []string) string { return "Turn on " + strings.Join(names, ", ") + "?" },
		Unsupported: func(names []string) string {
			return "These have no version for your Minecraft, and may keep the game from opening:" + listed(names)
		},
		TurnedOn:  func(names []string) string { return "Turned on: " + strings.Join(names, ", ") },
		AlreadyOn: func(names []string) string { return "Already on: " + strings.Join(names, ", ") },
		Cancelled: "Nothing changed.",
	},
	Migration: MigrationMessages{
		Upgrade:   "upgrade",
		Downgrade: "downgrade",
		Change:    "change",

		Update:      "update",
		Restore:     "restore",
		Add:         "download",
		Keep:        "keep",
		Unavailable: "no version",
		Blocked:     "needs another",
		Unmanaged:   "unknown origin",
		Modified:    "changed",
		Collision:   "name taken",
		External:    "by hand",
		TurnOn:      "turn on",
		Off:         "off",

		StateColumn:   "STATE",
		CurrentColumn: "CURRENT",
		TargetColumn:  "NEW",
		Analysis:      "What changes in each addon:",

		AlreadyThere: func(version string) string {
			return "Instance already uses Minecraft " + version + "."
		},
		Warning: func(relation, from, to string) string {
			return fmt.Sprintf("Minecraft version %s: %s → %s. Existing addons may be incompatible and can break startup or worlds.", relation, from, to)
		},
		ConfirmChange: func(instance, version string) string {
			return fmt.Sprintf("Change '%s' to Minecraft %s and leave the addons as they are?", instance, version)
		},
		ChangeCancelled: "Version change cancelled.",
		OnlyVersionChanged: func(version string) string {
			return "Version changed to " + version + "; addon files were kept unchanged."
		},
		ConfirmMigration: func(instance, version string) string {
			return fmt.Sprintf("Change '%s' to Minecraft %s and update the addons that have a version for it?", instance, version)
		},
		ConfirmMigrationAndRemoval: func(instance, version string) string {
			return fmt.Sprintf("Change '%s' to Minecraft %s, update the addons that have a version for it, and remove the ones that do not?", instance, version)
		},
		ConfirmMigrationTurningOff: func(instance, version string) string {
			return fmt.Sprintf("Change '%s' to Minecraft %s, update the addons that have a version for it, and turn off the ones that do not?", instance, version)
		},
		TurnsOff: func(names []string, version string) string {
			return "These do not work in " + version + ", so they are turned off. They come back by themselves in a version where they work:" + listed(names)
		},
		MigrationCancelled: "Nothing changed.",
		Migrated: func(version string) string {
			return "Instance version changed to " + version + "."
		},
	},
	Updates: UpdateMessages{
		Searching: "Looking for newer versions...",
		Checking: func(name string, number, total, _ int) string {
			return fmt.Sprintf("Checking %d of %d: %s", number, total, name)
		},
		Available: func(instance string, count int) string {
			return fmt.Sprintf("Newer versions for %s: %d", instance, count)
		},
		UpToDate: "Every addon is up to date.",

		CurrentColumn: "CURRENT",
		NewColumn:     "NEW",
		ResultColumn:  "RESULT",
		Safe:          "safe",
		NeedsOthers:   "changes others",
		Breaks:        "breaks something",
		NotChecked:    "not checked",

		With: func(name string, others []string) string {
			return name + " also changes: " + strings.Join(others, ", ")
		},
		Pinned: func(names []string) string {
			return "Version locked, so they stay: " + strings.Join(names, ", ")
		},
		Modified: func(names []string) string {
			return "Changed by you, so they stay: " + strings.Join(names, ", ")
		},
		Off: func(names []string) string {
			return "Turned off, so they stay: " + strings.Join(names, ", ")
		},
		TurnsOn: func(name string) string {
			return name + " is off, and this version works in your Minecraft. Updating turns it on."
		},
		LeftToPack: func(names []string) string {
			return "They came from the modpack and wait for its next version. Use --include-modpack to update them now:" + listed(names)
		},
		LeftOut: func(names []string) string {
			return "Left out, because something would stop working:" + listed(names)
		},
		Unverified: func(names []string) string {
			return "These files do not say what they need, so Elo could not check them:" + listed(names)
		},
		Suggestions: func(names []string) string {
			return "Works well with: " + strings.Join(names, ", ")
		},
		HowToUpdate: func(instance string) string {
			return fmt.Sprintf("'elo addons update %s --all' updates everything that works together.", instance)
		},
		NothingSafe: "Nothing can be updated without breaking something.",
		WhatsNew: func(name, version string) string {
			return fmt.Sprintf("What is new in %s %s:", name, version)
		},
		NoNews: "The author did not write what changed.",
		Plan: func(instance string) string {
			return "Update plan for " + instance + ":"
		},
		Confirm: func(count int, instance string) string {
			return fmt.Sprintf("Update '%s'? Addons that change: %d.", instance, count)
		},
		Cancelled: "Update cancelled.",
		Updated: func(name, version string) string {
			return fmt.Sprintf("Updated: %s (%s)", name, version)
		},
		SettingsKept: "Your settings stay as they are.",
		PinnedNow: func(name, version string) string {
			return fmt.Sprintf("%s stays at %s.", name, version)
		},
		UnpinnedNow: func(name string) string {
			return name + " can be updated again."
		},

		Channel: func(name string) string {
			return "Versions that Elo offers: " + name
		},
		Stable: "Stable",
		Beta:   "Beta",
		Alpha:  "Alpha",

		PackPlan: func(modpack, from, to string) string {
			return fmt.Sprintf("%s: %s → %s", modpack, from, to)
		},
		PackUpToDate: func(modpack, version string) string {
			return fmt.Sprintf("%s is already at the newest version for this Minecraft: %s.", modpack, version)
		},
		PackAdded:    "Added",
		PackReplaced: "Changed",
		PackRemoved:  "Removed",
		PackStaysOut: "You removed, and stay out",
		PackTurnedOn: "Turned on",
		PackSettings: func(count int) string {
			return fmt.Sprintf("settings and other files: %d", count)
		},
		PackUnknown:  "Elo could not get the version that is installed to compare. Every file that is different counts as yours, and stays.",
		PackKeepsAll: "You and the modpack changed these. Yours stay:",
		PackReplaces: "The files that you changed give way to the ones of the modpack.",
		PackGame: func(minecraft, loader string) string {
			return fmt.Sprintf("This version is for Minecraft %s with %s. Choose it in your launcher too.", minecraft, loader)
		},
		PackConfirm: func(instance, version string) string {
			return fmt.Sprintf("Update the modpack of '%s' to %s?", instance, version)
		},
		PackUpdated: func(modpack, version string) string {
			return fmt.Sprintf("%s updated to %s.", modpack, version)
		},
		PackHowToKeep: "Use --replace-changed for the ones of the modpack.",
	},
	Problems: ProblemMessages{
		None: "No problems found.",
		Title: func(count int) string {
			return fmt.Sprintf("Problems found: %d", count)
		},
		WouldHave: "Something would not work after this change:",

		Damaged: func(name string) string {
			return name + " is damaged and cannot be opened."
		},
		WrongLoader: func(name string) string {
			return name + " is for another mod loader."
		},
		WrongGame: func(name, accepts string) string {
			return fmt.Sprintf("%s is for Minecraft %s.", name, accepts)
		},
		Missing: func(name, needed, accepts string) string {
			return strings.TrimSpace(fmt.Sprintf("%s needs %s %s", name, needed, accepts)) + ", which is not installed."
		},
		IsOff: func(name, needed, accepts string) string {
			return strings.TrimSpace(fmt.Sprintf("%s needs %s %s", name, needed, accepts)) + ", which is off."
		},
		WrongVersion: func(name, needed, accepts, found string) string {
			return fmt.Sprintf("%s needs %s %s, but the installed version is %s.", name, needed, accepts, found)
		},
		Incompatible: func(name, other, found string) string {
			return fmt.Sprintf("%s does not work with %s %s.", name, other, found)
		},
		Repeated: func(name, first, second string) string {
			return fmt.Sprintf("Two files have the same mod, %s. Keep only one: %s or %s.", name, first, second)
		},
		FileMissing: func(name string) string {
			return "The file of " + name + " is gone."
		},
		FileModified: func(name string) string {
			return "The file of " + name + " is not the one that Elo installed."
		},

		OrNewer:   func(version string) string { return version + " or newer" },
		NewerThan: func(version string) string { return "newer than " + version },
		OrOlder:   func(version string) string { return version + " or older" },
		OlderThan: func(version string) string { return "older than " + version },
		And:       " and ",

		Update:  func(name string) string { return "Update " + name + "." },
		Install: func(name string) string { return "Install " + name + "." },
		Remove:  func(file string) string { return "Remove " + file + "." },
		Restore: func(name string) string { return "Install " + name + " again." },
		TurnOn:  func(name string) string { return "Turn on " + name + "." },

		Newest: func(name string) string {
			return "There is no newer version of " + name + " for this Minecraft."
		},
		TurnOffOrRemove:   func(file string) string { return "Turn off or remove " + file + "." },
		OrTurnOffOrRemove: func(file string) string { return "Or turn off or remove " + file + "." },
		OrRemove:          func(name string) string { return "Or remove " + name + "." },
		HowToLeave: func(instance string) string {
			return fmt.Sprintf("'elo addons disable %s --file <file>' turns one off, and 'elo addons remove %s --file <file>' removes it.", instance, instance)
		},

		UpdateButton:   func(name string) string { return "Update " + name },
		InstallButton:  func(name string) string { return "Install " + name },
		DownloadButton: func(name string) string { return "Download " + name },
		TurnOnButton:   func(name string) string { return "Turn on " + name },
		TurnOffButton: func(names []string) string {
			if len(names) == 1 {
				return "Turn off " + names[0]
			}
			return fmt.Sprintf("Turn off %d", len(names))
		},
		RemoveButton: func(names []string) string {
			if len(names) == 1 {
				return "Remove " + names[0]
			}
			return fmt.Sprintf("Remove %d", len(names))
		},
		All:      "All of them",
		MarkAll:  "Mark all of them, or only some, to turn off or remove them together.",
		NoneLeft: "There are no more problems.",

		ConfirmAnyway: "Continue anyway?",
		BeforeOpening: func(count int, instance string) string {
			return fmt.Sprintf("'%s' has problems that may keep the game from opening: %d.", instance, count)
		},
		HowToCheck: func(instance string) string {
			return fmt.Sprintf("'elo addons check %s' explains them.", instance)
		},
		InShort: ShortProblemMessages{
			Damaged:      "damaged",
			WrongLoader:  "another loader",
			WrongGame:    "another Minecraft",
			Missing:      "needs another mod",
			WrongVersion: "needs another version",
			Incompatible: "incompatible",
			Repeated:     "repeated",
		},
	},
	History: HistoryMessages{
		WhenColumn:   "WHEN",
		ChangeColumn: "CHANGE",
		SizeColumn:   "SIZE",
		None:         "There is nothing to undo.",
		DateLayout:   "Jan 2, 15:04",

		Installed: func(names []string) string { return "installed " + few(names, "and %d more") },
		Updated:   func(names []string) string { return "updated " + few(names, "and %d more") },
		Removed:   func(names []string) string { return "removed " + few(names, "and %d more") },
		TurnedOff: func(names []string) string { return "turned off " + few(names, "and %d more") },
		TurnedOn:  func(names []string) string { return "turned on " + few(names, "and %d more") },
		VersionChanged: func(from, to string) string {
			return fmt.Sprintf("Minecraft %s to %s", from, to)
		},
		ModpackUpdated: func(modpack, from, to string) string {
			return fmt.Sprintf("%s %s to %s", modpack, from, to)
		},

		Confirm: func(change, when string) string {
			return fmt.Sprintf("Undo the last change (%s, %s)?", change, when)
		},
		Restored: func(files []string) string {
			return "These settings go back to how they were:" + listed(files)
		},
		Aside: func(files []string) string {
			return "These files changed later. They stay beside the old ones, with .previous in the name:" + listed(files)
		},
		Worlds:    "Worlds do not go back. One that you opened with newer mods may not open with the old ones.",
		Cancelled: "Nothing was undone.",
		Undone: func(change string) string {
			return "Undone: " + change
		},
		Interrupted: func(instance string) string {
			return fmt.Sprintf("A change in '%s' stopped in the middle. Undo it to continue.", instance)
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
		LinkColumn:     "COMES FROM",
		OriginalColumn: "YOUR FILES",
		StateColumn:    "STATE",
		Originals: OriginalMessages{
			BackedUp: "kept safe",
			Absent:   "none",
			Removed:  "deleted",
		},
		States: StateMessages{
			Linked:           "ok",
			BrokenLink:       "broken",
			DivergentLink:    "changed by another program",
			MissingLink:      "missing",
			InstanceMismatch: "from another instance",
			ExternalLink:     "link of another program",
			RealDirectory:    "normal folder",
			Unmanaged:        "outside Elo",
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
		Friends:    "For friends (.elo)",
		Modpack:    "Modpack, for other launchers (.mrpack)",
		Exporting:  "Exporting",
		Extracting: "Importing",

		PathField:          "Where to save",
		PackVersionField:   "Version of the modpack",
		LoaderVersionField: "Version of the mod loader",
		WorldsField:        "Worlds",
		SettingsField:      "Game settings",
		PersonalField:      "Servers and maps",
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
		WithSettings:    "Your keys, video, and the order of the resource packs go along, so the game opens ready to play.",
		CompleteWarning: "The file has your worlds, servers, and settings. To send it to somebody else, choose the export for friends.",
		SettingsWarning: "The files of mods in config may have passwords or addresses of private servers. Check them before you share.",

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
		Help:      "Help",

		DeleteMine: "Delete mine",
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("These files of yours will be deleted forever, and deactivating will not bring them back:\n\n%s\n\nActivate '%s' anyway?", strings.Join(paths, "\n"), name)
		},
		Browse: "Browse…",
		TooSmall: func(neededWidth, neededHeight, width, height int) string {
			return fmt.Sprintf("Make the terminal larger.\nElo needs %d×%d, and this one has %d×%d.", neededWidth, neededHeight, width, height)
		},
		Attention: func(name string) string {
			return "▲ Problem in " + name + ": see Settings"
		},

		Working:     "Working… do not close Elo.",
		Downloading: "Downloading",
		Cancelled:   "Cancelled",

		UpdatePurpose: "Installs it and opens Elo again",

		Done:    "Done!",
		Problem: "It did not work",

		Play:           "Play",
		Activate:       "Activate instance",
		Create:         "New instance",
		Open:           "Open",
		Import:         "Import file",
		RemoveInstance: "Delete instance",
		Deactivate:     "Deactivate instance",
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

		Library:     func(count int) string { return fmt.Sprintf("Your instances (%d)", count) },
		FindModpack: "Find a modpack",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Delete instance '%s' forever?\n\nIts mods, settings, and worlds go with it.", name)
		},
		ConfirmRemovalInUse: func(name string) string {
			return fmt.Sprintf("Instance '%s' is in use.\n\nDeactivate it, get your files back, and delete it forever? Its mods, settings, and worlds go with it.", name)
		},
	},
	Gifts: GiftMessages{
		Code:     "Secret code",
		Purpose:  "Got a secret code? Type it here",
		Unlock:   "Unlock",
		Unlocked: "Unlocked!",
		NewTheme: func(name string) string { return "The theme " + name + " is yours." },
		HowToUse: "To use it, open Elo and choose it in Settings, Appearance.",
	},
	Tips: TipMessages{
		SecretCode:     "It looks like K7QX-9M2D-TR4H. Capital letters and hyphens do not matter.",
		Play:           "Activates this instance and opens your launcher.\n\nLegacy Launcher, Prism Launcher, PolyMC, MultiMC, and ATLauncher start the game by themselves, when they already have the version. In the others, you start it. Elo says which one it is before it opens.\n\nTo change the launcher, use Settings, Minecraft.",
		Activate:       "Minecraft starts to use the mods, worlds, and settings of this instance. Yours are kept safe and come back when you deactivate it.\n\nNo program opens: you open the game when you want.",
		Deactivate:     "Your own files come back to Minecraft. The instance keeps everything it has.",
		Import:         "Uses a file from your computer: a .mrpack modpack, or an instance that Elo exported as .elo.",
		AddModpackFile: "Adds what a .mrpack file has to this instance. Both must have the same version and mod loader.",
		ChangeVersion:  "Takes the instance to another Minecraft version, and updates the addons too if you want.\n\nElo does not install Minecraft: choose the same version in your launcher.",
		CleanUp:        "Some mods bring others that they need. This removes the ones that nothing uses anymore. What you installed stays.",
		UpdateAddons:   "Shows newer versions and what each one means for the other addons, before anything changes.\n\nYour settings stay as they are, and you can undo it.",
		UpdateModpack:  "Brings the newest version of the modpack. The addons that you added, the settings that you changed, and your worlds stay.",
		CheckProblems:  "Finds mods that are missing something, that do not work together, or that are for another version. Nothing changes until you choose a fix.",
		Recognize:      "Finds out which addons the files that you put there are, so that Elo can update them.\n\nOnly a code of each file is sent, never the file.",
		UndoLast:       "Goes back to how the addons were before the last change. Elo keeps the last 5 changes of each instance.",
		Channels:       "Stable: only finished versions, when the addon has one.\n\nBeta: also versions that are still being tested.\n\nAlpha: everything, even the first tests of the author.",
		TestVersions:   "Elo also offers the versions that are still being tested. What is new arrives earlier, and may have problems.\n\nWhen you turn it off, you stay in the version that you have until a newer stable one is out.",
		ImageFile:      "PNG, JPEG, or WebP. You can drag the file to the terminal.",
		Relations:      "Needs: without these, the addon does not work. Below each one is what it needs too.\n\nUsed by: these stop working without the addon.\n\nEnter or a click goes to one of them in the list.",
		AddonStates:    "Installed: Elo knows the version and what it needs.\n\nBy hand: you put the file there. Elo does not update it until you let it take care of the file.\n\nChanged: the file is not the one that Elo installed.\n\nMissing: the file is gone, but can be downloaded again.\n\nLocked: it stays at this version when you update the others.\n\nOff: the file stays here, but the game does not open it.",
		Companions:     "Needs: these come along when you install this addon. Below each one is what it needs too.\n\nComes with: what is inside the modpack.\n\nEnter or a click searches for it.",
		Recommended:    "Who makes Elo chose this one, and sometimes also helps to make it. Nobody pays to be recommended.",
		NewInstance:    "Creates an instance just for this modpack, with the right version and loader.",
		AddHere:        "Adds the modpack to the instance that you chose, together with what it already has.",
		StatusTable:    "Comes from: the instance that Minecraft takes the folder from.\n\nYour files: what happened to the ones that you had. They come back when you deactivate the instance, unless you chose to delete them.\n\nState: whether the folder is as Elo left it.",
		Files:          "What is in your Minecraft beside mods, worlds, and the other usual folders.\n\nSeparate: each instance has its own. One that has none starts with a copy of what you had before Elo.\n\nShared: every instance uses the one in your Minecraft.\n\nA change applies the next time you activate an instance.",
		GameSettings:   "Keys, video, and the other choices of options.txt. After that, each instance keeps its own.",
		FromMinecraft:  "Makes an instance with the mods, worlds, and settings that you use now.\n\nThey are only copied: your Minecraft stays as it is.",
		Unknown:        "Something in your Minecraft that Elo cannot tell if it belongs to the instance. You see the list before the copy.\n\nTo choose one by one, use Settings, Files.",
		Duplicate:      "Makes another instance with everything that this one has, including the worlds. It is good to try something new without risk.",
		Export:         "Saves the instance in one file. The complete one is for you. The others go ready to play, without your worlds, servers, and maps.",
		ExportPath:     "The folder must exist, and no file is overwritten.",
		LoaderVersion:  "Whoever uses the modpack needs it. Your launcher shows it, such as 0.16.5 for Fabric.",
		Worlds:         "Other people would receive your worlds.",
		Personal:       "Your list of servers, with their addresses, and the maps of the worlds that you explored.",
		SharedSettings: "Keys, video, language, and the order of the resource packs. With them, the game opens ready to play.\n\nThe address of the last server that you joined only goes with your servers.",
		Name:           "Letters, numbers, _ and -.",
		Version:        "The same one that you choose in your launcher, such as 1.21.1.",
		Loader:         "What makes mods work. Play installs it if your launcher does not have it. For a game without mods, use vanilla.",
		PackFile:       "You can drag the file to the terminal.",
		Platform:       "The mod that shows shaders. Iris works with Fabric, Quilt, and NeoForge. OptiFine is an older option.",
		Policy:         "Addons made for one version almost never work in another.\n\nWhat is turned off stays in the instance, and comes back by itself in a version where it works.",
		MinecraftPath:  "Where your launcher keeps the game.",
	},
	Guide: GuideMessages{
		Title:                "Setup guide",
		Terminal:             "How should the shortcut open Elo?",
		TerminalPurpose:      "Elo runs inside a terminal. Choose which one opens when you click the icon of Elo in the menu of the system. If you are not sure, leave it as it is.",
		OtherTerminal:        "Which terminal is it?",
		OtherTerminalPurpose: "Type the command that opens the terminal, such as kitty, or the complete path of the program, such as /opt/kitty/bin/kitty. To say how it runs a program, use {cmd}:\nmyterm --run {cmd}",
		TerminalMissing: func(command string) string {
			if command == "" {
				return "Type the command, or go back and choose a terminal from the list."
			}
			return "Terminal not found: " + command + ". Check the command, or use the complete path of the program."
		},
		Launcher:         "Which launcher do you use?",
		LauncherPurpose:  "It is the program where you start Minecraft. Elo opens it when you choose Play. You can change it later in Settings.",
		Program:          "Which program opens the game?",
		Minecraft:        "Where is your Minecraft?",
		MinecraftPurpose: "It is the folder where the launcher keeps mods, worlds, and settings. Nothing changes there until you activate an instance.",
		Folder:           "Which folder is it?",
		NothingTyped:     "Fill in the field, or go back and choose another option.",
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
		System:     "System",
		About:      "About",

		Theme:               "Theme",
		ThemePurpose:        "Colors and landscape",
		Language:            "Language",
		LanguagePurpose:     "Used here and in the commands",
		SystemLanguage:      "Same as system",
		Animations:          "Animations",
		AnimationsPurpose:   "Windows and clouds that move",
		Icons:               "Icons",
		IconsPurpose:        "Pictures of addons and instances",
		TitleBar:            "Terminal title bar",
		TitleBarPurpose:     "From the next time that the shortcut opens Elo",
		TitleBarStays:       func(terminal string) string { return "The shortcut cannot hide it in " + terminal },
		AfterPlay:           "When you play",
		AfterPlayPurpose:    "What Elo does after it opens your launcher",
		StaysOpen:           "Stay open",
		Closes:              "Close",
		ShortcutPurpose:     "The terminal where it opens Elo",
		NoShortcut:          "None",
		TestVersions:        "Test versions of Elo",
		TestVersionsPurpose: "What is new, before it is ready",
		OpenAgainQuestion:   "The title bar only changes when a window opens. Open Elo again now, in a new window?",
		OpenAgain:           "Open again",
		Later:               "Later",
		On:                  "On",
		Off:                 "Off",
		Channel:             "Addon versions",
		ChannelPurpose:      "What Elo offers when you install or update an addon.",

		ChangeDirectory:  "Change folder",
		DirectoryField:   ".minecraft folder",
		DirectoryChanged: func(path string) string { return "Elo now uses " + path },

		Separate:         "Separate",
		SeparatePurpose:  "Each instance has its own",
		Shared:           "Shared",
		SharedPurpose:    "Every instance uses the same one",
		NotChosen:        "Not chosen",
		NotChosenPurpose: "Elo does not know it. For now, every instance uses the same one",

		AboutText: "Elo is not a launcher. It takes care of mods, worlds, and settings, and you play in the launcher that you already use.",
	},
	Workshop: WorkshopMessages{
		Selected: "Details",
		Addons:   func(count int) string { return fmt.Sprintf("Addons (%d)", count) },
		NoAddons: "Nothing here yet. Choose Add addons to start.",

		AddAddons:      "Add addons",
		AddModpackFile: "Add a modpack file",
		ChangeVersion:  "Change game version",
		CleanUp:        "Remove unused addons",
		UpdateAddons:   "Update addons",
		UpdateModpack:  "Update modpack",
		CheckProblems:  "Check for problems",
		Recognize:      "Identify my files",
		UndoLast:       "Undo last change",
		ChangeIcon:     "Change icon",
		AnotherImage:   "Choose another image",
		DefaultIcon:    "Use the default icon",
		ImageField:     "Path of the image",
		Adopt:          "Let Elo take care of it",
		DownloadAgain:  "Download again",
		Continue:       "Continue",

		AddedByHand: "You put this file here. Elo does not take care of it yet, so it does not update it.",
		ChosenByYou: "You installed it.",
		FromModpack: "It came with the modpack.",
		NotNeeded:   "It came with another addon, and nothing uses it anymore.",
		NeededBy:    func(names string) string { return "Used by " + names },

		CameWithAnother: "It came with another addon.",
		Relations:       "Connections",
		Needs:           "Needs",
		UsedBy:          func(count int) string { return fmt.Sprintf("Used by %d", count) },

		ConfirmAdoption: "Let Elo take care of this file? It stays where it is.",
		ModifiedWarning: "This file was changed after it was installed. You can undo this only while it is one of the last changes.",
		OnlyCopyWarning: "Elo cannot download this file again. You can undo this only while it is one of the last changes.",

		Update:       "Update",
		UpdateChosen: func(count int) string { return fmt.Sprintf("Update %d", count) },
		Updated:      func(count int) string { return fmt.Sprintf("Addons updated: %d", count) },
		WhatsNew:     "What is new",

		WaitsForModpack: "It came with the modpack, and is better updated together with it.",
		Unverified:      "This version does not say what it needs, so Elo could not check it.",
		UsePackFiles:    "Use the modpack's",
		Pin:             "Lock version",
		Unpin:           "Unlock version",
		Undo:            "Undo",
		CanUndo:         "Undo last change goes back.",
		OnlyThis:        "Only this one",
		SeeProblems:     "See problems",

		PathField:        "Path of the .mrpack file",
		ImportField:      "Path of the .mrpack or .elo file",
		NewVersionField:  "New Minecraft version",
		PolicyField:      "And the addons?",
		MigrateAddons:    "Update, and turn off the others",
		MigrateAndRemove: "Update, and remove the others",
		KeepAddons:       "Leave them as they are",
	},
	Browser: BrowserMessages{
		Search:        "Search",
		Provider:      "Provider",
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

		Searching:    "Searching…",
		Downloads:    func(count string) string { return count + " downloads" },
		ChooseTarget: "To install it, choose an instance in \"Install in\", above.",

		Install:          "Install",
		NewInstance:      "Create instance",
		AddHere:          "Add to instance",
		ConfirmInstall:   func(instance string) string { return "Install in " + instance + "?" },
		Installed:        func(name, instance string) string { return name + " is installed in " + instance + "." },
		AlreadyInstalled: "Already installed",
		Recommended:      "Recommended",
		RecommendedByElo: "Recommended by Elo",
		InPlace: func(kind, name, version, instance string) string {
			return fmt.Sprintf("The %s %s is already in %s, with version %s. Nothing was downloaded.", strings.ToLower(kind), name, instance, version)
		},
		Includes: func(count int) string {
			if count == 1 {
				return "Comes with 1 addon"
			}
			return fmt.Sprintf("Comes with %d addons", count)
		},
		IncludesUnknown: "The provider does not show what is inside.",
		Foreseeing:      "Looking for what comes with it…",
	},
	Sorting: SortingMessages{

		Name:    BothWays{"Name: A to Z", "Name: Z to A"},
		Used:    BothWays{"Use: latest first", "Use: oldest first"},
		Created: BothWays{"Creation: newest first", "Creation: oldest first"},
		Version: BothWays{"Minecraft: newest version first", "Minecraft: oldest version first"},
		Mods:    BothWays{"Mods: most first", "Mods: fewest first"},
		Date:    BothWays{"Date: newest first", "Date: oldest first"},
		Size:    BothWays{"Size: largest first", "Size: smallest first"},
		Kind:    BothWays{"Kind: mods first", "Kind: shaders first"},
		State:   BothWays{"State: problems first", "State: problems last"},

		Relevance: "Best match",
		Downloads: "Most downloads",
		Followers: "Most followers",
		Newest:    "Newest",
		Updated:   "Latest updates",
	},

	Folders: FolderMessages{
		Which: "Where is your Minecraft?",
		Usual: "Usual folder of Minecraft",
		Of: func(launcher, profile string) string {
			if profile == "" {
				return launcher
			}
			return launcher + " · " + profile
		},
		Another:   "Another folder…",
		None:      "I do not have Minecraft yet",
		NoneFound: "Elo found no Minecraft folder on this computer.",
		WhatToLookFor: BySystem{
			Linux:   "Look for the folder that has saves, resourcepacks, and options.txt inside. It is usually called .minecraft or minecraft. Names that start with a dot are hidden: in the file manager, Ctrl+H shows them.",
			MacOS:   "Look for the folder that has saves, resourcepacks, and options.txt inside. It is usually called minecraft, in Library, Application Support. In Finder, Command+Shift+. shows what is hidden.",
			Windows: "Look for the folder that has saves, resourcepacks, and options.txt inside. It is usually called .minecraft. To get there, press Windows+R and type %APPDATA%.",
		},
		OfLauncher: func(launcher string) string {
			return launcher + " keeps the game in folders of its own. Which one do you want to use?"
		},
		Choose:         "Minecraft folder",
		Waiting:        "No Minecraft yet",
		WaitingPurpose: "You can create, import, and prepare instances. To play, activate an instance, or copy your Minecraft, choose the folder of the game.",
	},
	Launchers: LauncherMessages{
		Which:     "Which launcher do you use?",
		Another:   "Another program…",
		Later:     "Choose later",
		NoneFound: "Elo found no Minecraft launcher on this computer. Which program do you use to open the game?",
		Field:     "Program of the launcher",
		FieldTip:  "The file that opens your launcher, its command, or its name in the menu of the system. You can drag the file to the terminal.",
		WhatToLookFor: BySystem{
			Linux:   "Look for the file that you open to play. It usually ends in .jar or .AppImage and has the name of the launcher, such as TLauncher.jar. If you open it from the menu of the system, type the name that is there.\n\nIt is not the .minecraft folder, nor a .json or .zip file.",
			MacOS:   "Look for the application that you open to play, usually in Applications. It ends in .app, or in .jar, and has the name of the launcher.\n\nIt is not the minecraft folder, nor a .json or .zip file.",
			Windows: "Look for the file that you open to play. It ends in .exe or .jar and has the name of the launcher, such as TLauncher.exe. A shortcut from the desktop works too.\n\nIt is not the .minecraft folder, nor a .json or .zip file.",
		},
		Change:    "Change launcher",
		Current:   func(name string) string { return "Launcher: " + name },
		NotChosen: "you choose it the first time you play",
		Chosen:    func(name string) string { return "Play now opens " + name + "." },

		Starts: func(name, version string) string {
			return "Play opens " + name + ", which starts " + version + " by itself. You do not have to choose anything there.\n\nIt downloads what is missing first. If it asks something, such as your account, answer there."
		},
		Opens:       func(name string) string { return "Play opens " + name + ", and you start the game there." },
		StartsLater: "Next time, if this launcher already has that version, the game starts by itself.",
		WhatToChoose: func(version string) string {
			return "Choose " + version + ".\n\nIf it is not in the list, install it in the launcher: Elo takes care of the mods, not of the game itself."
		},
		InProfile: func(profile, version string) string {
			return "Start the profile " + profile + ". It has to use " + version + ".\n\nIf it uses another one, change it in the launcher: Elo takes care of the mods, not of the game itself."
		},
		WithLoader: func(version, loader string) string { return version + " with " + loader },
		AnyVersion: "the version of this instance",
		InstallsLoader: func(loader, minecraft string) string {
			return "Your launcher does not have " + loader + " for Minecraft " + minecraft + ", so Elo installs it too. If the launcher is open, close it first, or it will not see what changed."
		},
		ConfirmLoader: func(loader, minecraft string) string {
			return "Your launcher does not have " + loader + " for Minecraft " + minecraft + ". If it is open, close it first. Install " + loader + "?"
		},
		LoaderInstalled: func(loader, minecraft string) string {
			return loader + " for Minecraft " + minecraft + " is installed. If the launcher was already open, close it and open it again."
		},
		RunsInstaller: func(loader string) string {
			return "The installer of " + loader + " runs too, and may take a minute."
		},
		InstallingLoader:  func(loader string) string { return "Installing " + loader },
		DownloadingLoader: "Downloading",
		RunningInstaller:  "Running the installer",
		SavingLoader:      "Saving in Minecraft",
		WhatToStart:       func(name string) string { return "Choose " + name + "." },
		StillActive:       "The instance is active, so you can open the launcher yourself. To use another one, go to Settings, Minecraft.",

		Permission: "Permission",
		CannotSee: func(name, command string) string {
			return name + " came from Flatpak, which does not let it see your instances. Without them, the game does not find the mods and the worlds, and may not even open.\n\nThe permission is only for the folder of the instances: your backups and the settings of Elo stay out of its reach. If the launcher is open, close it first.\n\nIt is the same as running:\n" + command + "\n\nAllow it?"
		},
		Allow:      "Allow",
		NotAllowed: "Nothing changed.",
	},
	Errors: ErrorMessages{
		NotInstalled: "This Elo did not come from the installer, so it cannot update or uninstall itself.",
		OccupiedPath: func(path string) string {
			return "Elo did not create this, so it will not replace it: " + path
		},
		TerminalNotFound: func(command string) string {
			return "Terminal not found: " + command + ". Check the command, or see the ones that Elo found with: elo shortcut list"
		},
		WindowNotOpened: func(terminal string) string {
			return "The new window of " + terminal + " did not open, so this one stays. Your choice is saved, for the next time that the shortcut opens Elo."
		},
		LauncherNotFound: func(text string) string {
			return "Launcher not found: " + text + ". Use the file that opens it, or its command."
		},
		MinecraftOrNone: "Use --minecraft-path or --without-minecraft, not both.",
		LauncherNotProgram: func(path string) string {
			return "This does not open a launcher: " + path
		},
		LauncherNotExecutable: func(path string) string {
			return "The system does not let this file open as a program yet: " + path + "\n\nIn the file manager, open its properties and allow it to run as a program. Then choose it again."
		},
		LauncherNotOpened: func(name, cause string) string {
			return name + " did not open: " + cause
		},
		HiddenInstances: func(name, command string) string {
			return "Flatpak does not let " + name + " see your instances. Allow it with this command, and open the launcher again:\n" + command
		},
		LoaderNotInstalled: func(loader, cause string) string {
			return loader + " was not installed. " + cause + "\n\nTo play anyway, activate the instance, and install " + loader + " in your launcher."
		},
		NoLoaderRelease: func(loader, minecraft string) string {
			return "There is no " + loader + " for Minecraft " + minecraft + ". Without it, the mods do not load, so nothing was activated.\n\nCheck the version and the loader of the instance."
		},
		LoaderTooOld: func(loader, minecraft string) string {
			return "Elo cannot install a " + loader + " as old as the one of Minecraft " + minecraft + "."
		},
		LoaderNeedsJava: func(loader, minecraft string) string {
			return "The installer of " + loader + " needs Java, which was not found. Start Minecraft " + minecraft + " once in your launcher, which downloads it, and try again."
		},
		InstallerFailed: func(cause string) string {
			return "Its installer stopped: " + cause + " Check your connection, and try again."
		},
		InvalidLoaderFile: func(loader string) string {
			return "What " + loader + " sent is not what Elo asked for. Try again later."
		},
		LauncherNeeded: "Elo does not know which launcher to open. Say it with --launcher, such as --launcher minecraft-launcher.",
		RightsKept:     "Elo is open as administrator and could not open this without the same rights, so it opened nothing. Open it outside of Elo.",
		JavaMissing:    "This launcher is a .jar file and needs Java, which was not found. Install Java, or choose another launcher.",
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
		InvalidCode: "This is not a code. A code has 12 letters and numbers, like K7QX-9M2D-TR4H.",
		UnknownCode: "Nothing opens with this code. Check each letter.",
		DamagedGift: "What this code opens arrived damaged. Try again later.",
		NewerGift:   "This code needs a newer version of Elo. Update it and try again.",
		GiftsFailed: func(cause string) string {
			return "Could not check the code. Look at your internet connection: " + cause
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
		TerminalNeeded:    "Interactive mode requires a terminal. Run 'elo help' to see the commands.",
		TestNeedsTerminal: "Only you can say whether the window opened, so run this command in a terminal.",
		NewlineInValue:    "Configuration values cannot contain newlines.",
		NotInitialized:    "Elo is not initialized. Run 'elo init --minecraft-path <path>'.",
		AlreadyInitialized: func(home string) string {
			return fmt.Sprintf("Elo is already initialized in %s.", home)
		},
		DirectoryNotFound: func(path string) string {
			return "Directory not found: " + path
		},
		InvalidMinecraftVersion: "Invalid Minecraft version. Use one such as 1.21.4.",
		InvalidInstanceName:     "Invalid instance name: use only letters, numbers, '_' and '-'.",
		ReservedInstanceName: func(name string) string {
			return fmt.Sprintf("Windows does not accept a folder called '%s'. Choose another name.", name)
		},
		InstanceExists: func(name string) string {
			return fmt.Sprintf("Instance '%s' already exists.", name)
		},
		InstanceNotFound: func(name string) string {
			return "Instance not found: " + name
		},
		InstanceActive: func(name string) string {
			return fmt.Sprintf("Instance '%s' is active. Run 'elo instances reset' first or use --reset.", name)
		},

		NoMinecraftPath: "Elo does not know where your Minecraft is yet. Choose the folder in Settings, Minecraft, or run 'elo init --minecraft-path <path>'.",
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
		ExportOption:     "--pack-version and --loader-version are only for .mrpack files. With a .elo file, --include-worlds, --include-personal, and --without-settings need --share.",
		InvalidParcel:    func(path string) string { return path + " is damaged or is not an instance exported by Elo." },
		NewerParcel:      "This file was made by a newer version of Elo. Update Elo and try again.",
		PackNeedsVersion: "A modpack needs a Minecraft version. Choose Change game version, or run 'elo instances version'.",
		PackNeedsLoader: func(loader string) string {
			return "Tell the version of " + loader + " that the modpack needs. Your launcher shows it."
		},
		PackWithoutLoader: func(loader string) string { return "The .mrpack format does not work with '" + loader + "'." },
		InvalidManagedPath: func(path string) string {
			return "Elo cannot use this path: " + path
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
			return fmt.Sprintf("Elo is still using %s, but MINECRAFT_PATH in config.conf is now %s. Put the old path back, run 'elo instances reset', and only then change it.", recorded, configured)
		},
		InterruptedMove: func(path, aside string) string {
			return fmt.Sprintf("An interrupted operation left the original files in %s, and something new is in their place: %s. Move the new one elsewhere and try again.", aside, path)
		},
		LinksUnsupported: func(directory, cause string) string {
			return fmt.Sprintf("Links cannot be created in %s, so nothing was changed. %s", directory, cause)
		},
		LinksForbidden: "Windows only lets administrators create the links that Elo uses, so nothing was changed. Close Elo and open it from the Start menu, or in a terminal opened with 'Run as administrator'.",
		InUse: func(path string) string {
			return fmt.Sprintf("Another program is using %s. Close Minecraft and try again.", path)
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
		NotPreferable: func(provider string) string {
			return "'" + provider + "' only has modpacks, so it cannot be the preferred provider. Choose it with --provider " + provider + "."
		},
		ProviderFailed: func(provider, cause string) string {
			return fmt.Sprintf("%s did not answer as expected. Check your connection and try again. %s", provider, cause)
		},
		ProjectNotFound: func(text string) string {
			return "Addon not found: " + text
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
			return fmt.Sprintf("The download of '%s' is not the same as what was published, so it was discarded. Try again.", name)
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
			return "Elo already takes care of this file: " + file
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
		InvalidListing:      "The provider described the files of this modpack in a way that Elo cannot trust or understand.",
		UnsafeModpackPath: func(path string) string {
			return "The modpack was refused, because it has an unsafe path: " + path
		},
		UnsupportedModpackPath: func(path string) string {
			return "The modpack has a file in a place that Elo does not use: " + path
		},
		UntrustedAddress: func(address string) string {
			return "The modpack was refused, because it downloads from an address that its provider does not allow: " + address
		},
		NotAModpack: func(name string) string {
			return "Not a modpack: " + name
		},
		IncompatibleModpack: func(required, instance, current string) string {
			return fmt.Sprintf("The modpack needs %s, but instance '%s' has %s. Use an empty instance.", required, instance, current)
		},
		ProviderNotAllowed: "--provider and --pack-version do not apply to a local .mrpack file.",
		MigrateNeeded:      "--remove-incompatible requires --migrate.",
		InvalidChannel:     "The versions can be release, beta, or alpha.",
		NothingToUndo: func(instance string) string {
			return "There is nothing to undo in '" + instance + "'."
		},
		HistoryChanged: "Something else changed the instance meanwhile. Try again.",
		ChangeInterrupted: func(instance string) string {
			return fmt.Sprintf("The last change of '%s' stopped in the middle. Undo it first, with 'elo addons undo %s'.", instance, instance)
		},
		NoRelease: func(name, version string) string {
			return fmt.Sprintf("%s has no version %s.", name, version)
		},
		NoUpdate: func(name string) string {
			return "There is no newer version of '" + name + "' for this instance."
		},
		AddonsOrAll: "Choose the addons or use --all, not both.",
		ProblemsFound: func(count int) string {
			return fmt.Sprintf("Problems to solve: %d.", count)
		},
		WouldBreak: "Something would stop working. Use --force to continue anyway.",
		NoModpack: func(instance string) string {
			return "'" + instance + "' did not come from a modpack."
		},
		ModpackFromFile: func(modpack string) string {
			return fmt.Sprintf("%s came from a file. Give the .mrpack file of the new version.", modpack)
		},
		OtherModpack: func(installed, found string) string {
			return fmt.Sprintf("This instance has %s, and the file has %s.", installed, found)
		},
		NotAFile: func(path string) string {
			return "The modpack needs a file here, but there is something else: " + path
		},
		ModpackFilesChange: func(instance string) string {
			return "The files of '" + instance + "' changed meanwhile. Try again."
		},
	},
	Pages: PageMessages{
		Home:        "Home",
		Settings:    "Settings",
		Continue:    "Continue playing",
		PlayedToday: "Played today",
		NeverPlayed: "Not played yet",
		Played: func(days int) string {
			if days == 1 {
				return "Played yesterday"
			}
			return fmt.Sprintf("Played %d days ago", days)
		},
		Switch: "Switch",

		Start:          "Start here",
		StartPurpose:   "Each instance has its own mods, worlds, and settings. All of them use your Minecraft.",
		PackPurpose:    "A ready pack, with mods that go together",
		CapturePurpose: "The mods, worlds, and settings that you use now",
		CreatePurpose:  "An empty one, to choose each mod yourself",

		ShortCreate:   "New",
		ShortPack:     "Modpack",
		ShortCapture:  "Copy",
		ShortImport:   "Import",
		ShortGiveBack: "Give files back",
		Activate:      "Activate",
		Deactivate:    "Deactivate",

		More:        "More",
		MoreOptions: "More options",
		Repair:      "Repair",
		Organize:    "Organize",

		Addons:         func(count int) string { return fmt.Sprintf("%d %s", count, plural(count, "addon", "addons")) },
		SearchHere:     "Search by name…",
		Found:          func(count int) string { return fmt.Sprintf("%d %s", count, plural(count, "result", "results")) },
		NeedsNothing:   "Does not need others.",
		SeeInstance:    "See in the instance",
		Gallery:        "Gallery",
		PictureOf:      func(position, total int) string { return fmt.Sprintf("%d of %d", position, total) },
		PictureComing:  "The picture is on its way…",
		PictureMissing: "This picture could not be shown.",

		HotbarNames:        "Names in the bar",
		HotbarNamesPurpose: "What each icon below opens",
		HotbarNamesTip:     "Shows the name of each page below its icon. Without them, the bar is smaller, and the name appears only over the chosen icon. The key h does the same on any page.",

		HowItWorks: "How it works",
		Steps: []string{
			"Create an instance, or copy what you already have in Minecraft.",
			"Add mods, resource packs, and shaders to it.",
			"Choose Play. Elo gets everything ready and opens your launcher.",
			"To have your own files back, deactivate the instance.",
		},
		Keyboard: "Keyboard",
		KeyUses: [][2]string{
			{"arrows", "go everywhere"}, {"enter", "chooses"}, {"esc", "goes back"}, {"1 to 5", "open the pages"},
			{"p", "plays"}, {"s", "sorts the list"}, {"i", "explains it"}, {"+", "maximizes"},
			{"shift+arrows", "move the window"}, {"ctrl+arrows", "resize it"},
		},
		Mouse: "Mouse",
		MouseUses: [][2]string{
			{"click", "chooses"}, {"double click", "opens"}, {"wheel", "scrolls the list"}, {"drag", "moves the window"},
		},

		About: AboutMessages{
			Code:     "Code",
			Site:     "Website",
			News:     "What's new",
			Problem:  "Report a problem",
			Opens:    func(address string) string { return "Opened in your browser: " + address },
			Address:  "Open this address in your browser",
			People:   "Who makes it",
			Creator:  "created Elo",
			Places:   [3]string{"1st place", "2nd place", "3rd place"},
			MadeWith: "Made with",
			Promises: []string{"No account", "No ads", "No telemetry in the program", "Free to use, study, change, and share"},
			Notice:   "Not an official Minecraft product. Not approved by or associated with Mojang or Microsoft.",
		},
		Hints: HintMessages{
			Move: "arrows move", Choose: "enter chooses", Open: "enter opens", Play: "p plays", Change: "◂ ▸ change", Type: "type to search",
			Sort: "s sorts", Explain: "i explains", Back: "esc goes back",
		},
	},
}
