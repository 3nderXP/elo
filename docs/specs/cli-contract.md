# CLI contract

```text
elo init --minecraft-path <path>|--without-minecraft
elo instances create <name> [--version <version>] [--loader <loader>] [--default-settings]
elo instances capture <name> [--version <version>] [--loader <loader>] [--include-unknown] [--dry-run] [--yes]
elo instances duplicate <instance> <name> [--dry-run] [--yes]
elo instances import <name> <file.mrpack|file.elo|id-or-slug> [--provider <provider>] [--pack-version <version>] [--yes]
elo instances update <name> [file.mrpack] [--pack-version <version>] [--channel <channel>] [--replace-changed] [--changelog] [--dry-run] [--yes]
elo instances export <name> <file.elo|file.mrpack> [--share] [--pack-version <version>] [--loader-version <version>] [--include-worlds] [--include-personal] [--without-settings] [--dry-run] [--yes]
elo instances version <name> <version> [--migrate] [--remove-incompatible] [--force] [--dry-run] [--yes]
elo instances play <name> [--launcher <launcher>] [--mode backup|replace] [--yes]
elo instances activate <name> [--mode backup|replace] [--yes]
elo instances reset [--yes]
elo instances list
elo instances remove <name> [--reset] [--yes]
elo instances icon <name> <image>|--remove
elo addons provider [show|list|set <provider> [--yes]]
elo addons search <query> [--type <type>] [--instance <name>] [--provider <provider>] [--limit <number>]
elo addons install <instance> <id-or-slug|file.mrpack> [--provider <provider>] [--platform iris|optifine] [--channel <channel>] [--force] [--dry-run] [--yes]
elo addons list <instance>
elo addons update <instance> [id-or-slug...] [--all] [--include-modpack] [--channel <channel>] [--changelog] [--force] [--dry-run] [--yes]
elo addons check <instance>
elo addons history <instance>
elo addons undo <instance> [--dry-run] [--yes]
elo addons adopt <instance> [<mods|resourcepacks|shaderpacks>/<filename>] [--yes]
elo addons pin <instance> <id-or-slug> [--provider <provider>]
elo addons unpin <instance> <id-or-slug> [--provider <provider>]
elo addons disable <instance> <id-or-slug...> [--provider <provider>] [--force] [--yes]
elo addons disable <instance> --file <mods|resourcepacks|shaderpacks>/<filename> [--force] [--yes]
elo addons enable <instance> <id-or-slug...> [--provider <provider>] [--force] [--yes]
elo addons enable <instance> --file <mods|resourcepacks|shaderpacks>/<filename> [--force] [--yes]
elo addons channel [release|beta|alpha]
elo addons remove <instance> <id-or-slug> [--provider <provider>] [--keep-dependencies] [--force] [--yes]
elo addons remove <instance> --file <mods|resourcepacks|shaderpacks>/<filename> [--keep-dependencies] [--force] [--yes]
elo files [separate|share <file>]
elo shortcut [list|set <terminal>|test|remove]
elo status
elo unlock <code>
elo update [--version <version>] [--yes]
elo uninstall [--purge] [--yes]
elo version
elo --version
elo -v
elo help [command] [subcommand]
```

`elo` without arguments opens the interface described in [tui.md](tui.md) when stdin and
stdout are terminals. Everything in this contract can be done there, except what only
helps scripts or diagnosis: `--yes`, `--dry-run`, because every plan is shown before it is
accepted, and `update --version`. A choice of provider appears when there is more than
one. Replace mode and purge are the second answer of the questions to activate and to
uninstall, and ask again. A command is never paginated, so it works in pipes.

Output follows the user's [language](localization.md). In English, messages use
the `info:`, `warning:`, and `error:` prefixes. This, the fixed columns of the tables, and everything else
that this contract says about the output are for what programs read, and only change with the
[number of the version](../skills/release.md#versioning) of a break. A terminal shows
[the same words in another way](#in-a-terminal).
General and command-specific help must explain required fields, defaults,
risks, and examples.

Exit codes: `0` success/consistent, `1` operational failure/inconsistency, and
`2` unknown command. State-changing commands require confirmation; `--yes`
authorizes non-interactive execution. Flat instance and addon commands do not
exist; unknown legacy forms return exit code `2` without compatibility aliases.

The settings of the interface have the language, which the commands use too, the theme, the animations,
and the icons. `ELO_LANG`, `ELO_MOTION=off`, and `ELO_ICONS=off` win for one run.

`instances icon` copies an image into the instance,
reduced to at most 512 pixels, and never changes the original. PNG, JPEG, WebP, and GIF
are accepted, up to 32 MiB and 4096 pixels on each side. A refused image keeps the
previous icon, and `--remove` goes back to the default one.

`files` lists what is in `.minecraft` beside the standard folders and who has it, what nobody
decided first. `separate` gives each instance its own and `share` makes all of them use one.
Both only save the choice, which applies at the next activation, so they do not ask. Files of
the game, of launchers, and of accounts are not listed and are refused; see "What each instance
has for itself" in [linking.md](linking.md). `create --default-settings` starts with an empty
`options.txt`, which the game reads as its defaults, instead of a copy of the one in use.

`capture` copies what is in `.minecraft` to a new instance, and `duplicate` copies an instance.
Both show each path with its size before they ask, and only read the originals. Without
`--version` or `--loader`, `capture` uses the installed version that most mods accept, because
the last game may have been with an instance. Without mods, it uses what the last game wrote in
its log, and then the last profile of the official launcher. The newest version, which that launcher
starts by default, is the one of its own list, and only counts when it is installed. When nothing tells
the version, it is required. It refuses to run while an instance is active, because `.minecraft` then shows the files of that
instance. What Elo does not know is listed and left out, unless `--include-unknown` is used.

`export` chooses the format by the extension, shows what goes in the file before it asks, and
never overwrites a file. A `.elo` file has the whole instance with its addons, and only
`import` reads it. With `--share` it is for friends, and a `.mrpack` is always for other people.
Both have the settings of the game (`options.txt` and the files of OptiFine: keys, video, and
the order of the resource packs), unless `--without-settings` is used. Worlds, and the list of
servers and the maps, stay out unless `--include-worlds` and `--include-personal` are used. A
`.mrpack` needs the version of the mod loader, taken from
the modpack that the instance came from or from the last game, or from `--loader-version`.
`--pack-version` and `--loader-version` are refused with a `.elo` file, and the
options that choose what other people receive need `--share` there.

Activation in replace mode asks once and lists every path it will
permanently delete, and warns about paths of the instance that it cannot link.
`status` also reports `from another instance` for links that are not recorded or belong
to another instance, `missing` for a backup that nothing replaces, and explains
an exit code of `1` on stderr. A reset that cannot release every path releases the
others, explains each problem, keeps the instance active, and exits with `1`.

`elo version` (aliases `--version` and `-v`) prints the installed Elo version
and takes no options. Outside an installed release it prints `development`.

Without being asked, Elo tells about a newer release that `elo update` would install, and never makes the user
wait for it:

- The interactive interface asks GitHub every time that it opens, in the background, and shows
  the answer as [tui.md](tui.md) says. Until it arrives, and without internet, the last answer
  counts.
- A command ends with one line on stderr that names the version and says to run `elo update`. It
  shows only when stdout and stderr are both terminals, so scripts read the same as before, and
  it never changes the exit code. `elo update`, `elo uninstall`, and the hidden commands do not
  have it.
- A command only reads the last answer. When that answer is more than one hour old, it leaves
  `elo look` running alone, whose answer is for the next command.
- A failure of this search says nothing.

After a successful update from the interactive interface, Elo
restarts itself in place (`exec`) using the original invocation, so the new
release's code is active immediately without leaving the running session. A
cancelled or failed update never restarts the process. Direct CLI
`elo update` never restarts the invoking shell; the next command already runs
the new release.

`elo shortcut` tells which terminal the shortcut opens, and `list` shows the ones that Elo found, with
an asterisk in the current one. `set` accepts a name, a command, a path, or a complete command with
`{cmd}` in the place of the program, in quotes. `test` opens a window and asks whether it worked. `set`
does the same with a terminal that Elo does not know, and saves nothing when the user stops it. Without a
terminal to answer in, `set` saves the choice and says how to test it, and `test` fails. What is tried, and
what happens when nothing works, is in [runtime.md](runtime.md#terminals-that-elo-does-not-know). `remove`
deletes the shortcut without a question, because `set` brings it back. All of them fail in a program that
the installer did not install.

Three commands are hidden from the help. `elo setup` installs the program
that runs it, and is called by `install.sh`, `install.ps1`, and `elo update`; its options are the ones of
`install.sh`, except `--source`. On Windows it knows its folder without `--install-dir`, and `--bin-dir`
changes nothing. `elo launch` opens Elo in the terminal of the shortcut, or
in another one when it is gone.
`elo look` asks which version is the newest, remembers it, and prints nothing.
`setup` asks nothing: the shortcut opens the terminal in use, or is not created when Elo
finds none, and the setup guide lets the user change it. Only `--configure-shortcut` asks,
in a terminal.

The first time that the interactive interface opens, a setup guide asks
for the language, the theme, the terminal of the shortcut, the launcher, and the Minecraft directory.
A terminal or a launcher that is not in the list can be typed as a command, a path, or its name in
the menu, and is checked before the next question. What the guide finds is in
[launchers.md](launchers.md).
Each question comes with a suggestion, and nothing is saved before the last one. Who
already used Elo without preferences is asked only for the language and the theme.
`elo init` without an option opens the guide in a terminal, and fails elsewhere.

`elo init --without-minecraft` is for who does not have the game yet. Every command works, except
the ones that need its directory: `activate`, `play`, `reset`, `capture`, `files`, and `status`
fail and say how to choose it. After that, `elo init --minecraft-path` finishes the setup; with a
directory already chosen, it is refused.

`install.sh` and `install.ps1` open it after a first installation in a terminal, never in an update, without
a terminal, or when Elo already has a configuration.

`elo unlock` opens what a secret code gives, and keeps it, as [gifts.md](gifts.md) says. The code
may have spaces, and running it again brings the newest version. It never changes the theme in use.

`elo update` resolves GitHub's latest stable release by default. Who turned on the test versions, in
**Settings, System**, gets the newest release, stable or not, and never a tag whose files are still being
made. Turning them off changes nothing by itself: the next offer is a stable release that is newer than the
one in use. `--version`
selects an exact SemVer release, including pre-releases; a missing leading `v`
is added. Updates work only from installer-managed releases and activate the
new release only after validation.
After activation, Elo retains the active and immediately previous releases,
then removes older directories that match the managed release layout. Unknown
entries and releases needed for recovery must never be removed.

`elo addons` commands default to public `modrinth`. Search types: `mod`,
`modpack`, `resourcepack`, `shader`; limits: 1 through 100. Install uses type-specific
instance compatibility, recursively installs required dependencies, never
overwrites files, and records managed files. Remove deletes only matching
regular registry files, with the dependencies that nothing else needs.

How changes are planned, checked, and undone is in [addons.md](addons.md). In the commands:

- `--dry-run` shows the plan and stops. `--yes` accepts it, but never something that would
  stop working, which needs `--force`.
- `update` without addons only lists what is available, with the verdict of each one.
  `--all` installs what works together. Names and `--all` exclude each other.
- `check` reads only files, works offline, and exits with `1` when it finds a problem. Below each one are its
  [ways out](addons.md#solving-a-problem), the best first, and at the end the commands that turn off and remove a
  file. It does not know whether an update exists, so it never says that there is none.
- `undo` goes back one change, and repeating it goes further. `history` shows what each one
  was and how much disk it takes.
- `channel` saves the preferred channel, and `--channel` replaces it once.
- `instances activate` warns when the instance has problems, and activates it anyway.

`instances play` activates as `instances activate` does, says what happens next, and opens the launcher.
The ones that have a way to be asked [start the game](launchers.md#starting-the-game) by themselves. In the
others, the output says which version to choose there. `--launcher` takes the path of a program, the name
of a command, or a name in the menu of the system, and is remembered. Without it, Elo opens the remembered
one, or the only one that it finds. With more than one it asks, and fails when nobody can answer. The
launcher is known before anything changes. When it does not open, the instance stays active and the exit
code is `1`. A launcher that needs [a permission](launchers.md#launchers-from-flatpak) asks for it before
anything changes. `--yes` does not give it: without an answer, the command fails and shows how to give it
by hand.

When the launcher does not have the loader of the instance, `play` asks and
[installs it](launchers.md#loaders) before the activation. `--yes` accepts it. A refusal goes on without
it, and so does a command without `--yes` and without a terminal. When the installation fails, the
instance is not activated, the launcher does not open, and the exit code is `1`. The same happens, with
an alert, when the loader does not exist for the version of the game.

`elo addons provider` shows the preferred provider, `list` lists available
provider modules, and `set` persists a validated preference after confirmation. A provider
that only has modpacks says so in the list, and is refused by `set`.
Search, install, and identifier-based removal use it unless their explicit
`--provider` option overrides it. The initial preference is `modrinth`.

`instances version` classifies the change as an upgrade, downgrade, or opaque
version change and analyzes every managed addon before confirmation. Migration
downloads and verifies all compatible replacements, and what they newly need, before
publishing changes, and keeps modified or colliding files. It also tells what would not work in
the new version, which needs `--force` like any other plan. `addons undo` goes back. Without
`--migrate`, only instance metadata changes and all addon files remain.

Install reuses an unregistered regular file only when its SHA-512 matches the
provider metadata, emits a warning, and records it as managed. A different or
unverifiable file remains a blocking collision; symlinks are never reused.
Before confirmation, install displays the root addon and recursively resolved
required dependencies with `download`, `update`, `already installed`, `already there`, or
`name taken` actions, or `turn on` for what was off, and what would stop working. `--dry-run` prints this plan without filesystem changes.
`--yes` skips confirmation but does not hide the plan.

`elo addons list` scans addon directories on demand. Registered files are
`installed`, `changed`, or `missing` based on their stored SHA-512, or `locked` when pinned;
unregistered regular files are `by hand`. What the game does not open is `off`, or `off in 26.4`
when it did not work in that version. Identifier-based removal refuses modified
files. `--file` explicitly authorizes one direct relative addon path and also
clears its registry entry when present. Symlinks and nested paths are refused.
Output uses a fixed 160-character table; values exceeding column widths end in
`...`.

Addon listing reads the registry once, builds a linear reverse file index, and
caches managed-file integrity results by expected hash plus device, inode,
size, modification time, and change time. Unchanged fingerprints reuse their
display state; new or changed fingerprints recalculate SHA-512. Removal and
orphan cleanup always verify current file content independently of this derived
cache.

Instance loader filters apply only to mod searches and mod version resolution.
Resource packs resolve with Modrinth's `minecraft` loader classification.
Shaders retain the instance's game-version filter but do not inherit its mod
loader. Shader installation requires `--platform iris|optifine` for an explicit
per-installation choice. The interactive flow requires the same Iris or OptiFine
selection without persisting a global shader platform on the instance.

Search prints `info: No addons found.` when provider results are empty.

`instances import` accepts a local Modrinth format version 1 archive and creates
one new client instance atomically. It validates every archive and index path,
allows HTTPS downloads only from Modrinth's documented host set, verifies
declared sizes and SHA-512 hashes, skips client-unsupported files and server
overrides, and applies `overrides` followed by `client-overrides`. Paths outside
the instance are refused. Optional client files are
included. An existing instance is never overwritten. Loader metadata
is recorded, and `instances play` [installs the loader](launchers.md#loaders) when it can.

`addons install` accepts modpack project IDs and slugs. It resolves a
compatible version through the provider API, downloads and verifies its
`.mrpack`, or the files that the provider lists, then installs indexed client files and overrides into the chosen
instance. A local `.mrpack` path uses the same pipeline. A non-empty target
instance always emits a warning recommending an empty instance; an empty instance
emits no warning and adopts the pack's Minecraft and loader metadata. Existing paths
are never overwritten: [they stay, and the rest of the modpack comes](addons.md#installing-a-modpack-over-an-instance).
The plan names what stays although the modpack has another version of it, up to eight names.

Modpack installation reports archive download, per-file progress, and override
application stages. The plan labels indexed files as `Files to download` until
their verified downloads complete.

Installing downloads and verifies every file before it changes the
instance, so a failure or an interruption leaves it as it was. A managed addon whose
file is missing is downloaded again by `install`, and `remove` only takes it out of
the registry. A download without a SHA-512 is refused. The question about dependents
and the regular one are separate. Installing also brings back missing dependencies of what is already managed. A
file that the user adopted or asked for never becomes an orphan. Orphans that were
modified are kept with everything they need, and missing ones only leave the registry.
If the addon or its dependents change after the question, nothing is removed.
`ELO_MODRINTH_API` and `ELO_FTB_API` select another address for these APIs, for tests, and
`ELO_FABRIC_API`, `ELO_QUILT_API`, `ELO_FORGE_API`, and `ELO_NEOFORGE_API` do the same for the loaders.

`instances import` also accepts a project, which it downloads, and
`--provider`, which is refused with a local file. A path is recognized by the `.mrpack`
extension or by a separator. Files of a modpack are downloaded six at a time, and a
modpack may bring any file or folder, such as `kubejs` or `options.txt`. What belongs to
the launcher (`versions`, `libraries`, `assets`, `logs`, and others in
`internal/modpack/index.go`) is refused in the index, and left out of the overrides with a
message. An active instance that receives such files must be activated again, and Elo says
so.

`instances version` gives each addon one of these states: `update`, `restore`, `download`,
`keep`, `no version`, `needs another`, `unknown origin`, `changed`, `name taken`, `by hand`,
`turn on`, or `off`, which is what the user turned off.
An addon needs another when one that it requires will not work. `--migrate` turns off the ones with
`no version` or `needs another`, and the plan names them. `--remove-incompatible` requires
`--migrate` and takes out the ones with `no version`, `needs another`, or
`unknown origin`, never the changed ones. If anything fails, every file, the registry, and the version go back
to what they were. A modpack with
two paths that differ only in letter case is refused, because many disks cannot have both.

`addons remove` shows which dependencies leave together, and which ones stay and why. Only
the ones with a matching SHA-512 leave. When Elo cannot read the requirements of some mod, it
names that mod, because it may still need something. `--keep-dependencies` removes only the
addon.

Both `addons remove` forms check recorded required dependencies first. When
another installed addon requires the target, Elo lists the dependents on stderr
and asks for a separate confirmation. `--yes` and non-interactive runs refuse
with exit code `1`; only `--force` skips this check, and it does not replace
`--yes`. The dependents come from the provider and from what the files of the mods say.

The interactive interface offers the Minecraft directories that exist in this computer; see
[launchers.md](launchers.md). Its `.mrpack` pickers refuse other file types and offer another choice.

`addons disable` names what does not work without the addon and is turned off too, and
`addons enable` shows the plan of what changes, which may download a version that works. Both follow
[the same rules](addons.md#turning-off-instead-of-removing) as the interface, and accept a file that
Elo does not manage with `--file`. When nothing would change they say so and exit with `0`.
`enable` needs `--force` for what has no version for the Minecraft of the instance.

`elo addons adopt` manages external files without moving or copying them. Without a path, it
looks for all of them at the provider, by their SHA-512, and lists the ones that were not
recognized. With a path, a file that the provider does not have becomes a local addon, which
has no updates. It refuses files already managed, and requires confirmation. Symlinks and
nested paths are refused.

`elo uninstall` works only from an installer-managed active release. It first
restores original Minecraft directories, removes only installer-owned command
links, or its folder in the `PATH` of Windows, and installation data, and preserves `ELO_HOME` by default. `--purge`
also permanently removes `ELO_HOME`. It deletes only what Elo creates, and
warns about a directory that still has other files. An installation that comes from the
Bash version may have a private Gum, which leaves with the last release that uses it. If a
global `gum` command is a link to it, Elo leaves a copy, so that other programs do not
break.

## In a terminal

What goes to a terminal has marks and colors, and what goes to a file, a pipe, or a script never has. Each of
stdout and stderr is looked at alone. The words, the order, and the exit codes are the same, so the look can
change in any version, and what programs read cannot.

| Mark | Meaning | For programs |
| --- | --- | --- |
| `[+]` | what the user asked for is done | `info:` |
| `[*]` | information | `info:` |
| `[!]` | something to be careful about | `warning:` |
| `[x]` | an error | `error:` |
| `[?]` | a question, which waits on the same line | only the question |

- Titles are `─[ Title ]`. Values that come from a short list, such as a state, a loader, or a kind, go in
  brackets, and so do names that a message has between quotes. A command keeps its quotes, because it is
  there to be copied.
- Tables are as wide as their content. When the window is narrower, the widest columns are cut first, with
  `…`. With `| cat`, the table is the one of the programs.
- A long task has a bar, such as `[########------------]`, always on the same line.
- The colors are the 16 of the terminal, which the user already chose to be readable, and not the ones of the
  theme. What a color means is always written too, and `NO_COLOR=1` turns them off.
- `internal/cli/paint.go` and `table.go` have all of it. A command never writes a color or a mark by itself.
