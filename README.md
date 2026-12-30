<div align="center">
  <img src="assets/branding/banner-frame.png" alt="Elo logo with Tux in a Minecraft chest">

  <h1>Elo</h1>

  <p>
    <a href="https://github.com/3nderXP/elo/stargazers"><img src="https://img.shields.io/github/stars/3nderXP/elo?style=flat-square&logo=github&label=stars" alt="GitHub stars"></a>
    <a href="https://github.com/3nderXP/elo/releases"><img src="https://img.shields.io/github/v/release/3nderXP/elo?style=flat-square&logo=github&label=release" alt="Latest release"></a>
    <a href="https://github.com/3nderXP/elo/releases"><img src="https://img.shields.io/github/downloads/3nderXP/elo/total?style=flat-square&logo=github&label=downloads" alt="Release downloads"></a>
    <a href="LICENSE"><img src="https://img.shields.io/github/license/3nderXP/elo?style=flat-square&label=license" alt="GPL-3.0 license"></a>
    <a href="https://github.com/3nderXP"><img src="https://img.shields.io/badge/author-3nderXP-181717?style=flat-square&logo=github" alt="Author 3nderXP"></a>
  </p>

  <p>
    <b>All your modpacks. One Minecraft.</b>
  </p>

  <p>
    Play many modpacks without messing up your Minecraft, and without downloading
    another one. Each has its own mods, worlds, and settings: choose one, press
    Play, and Elo opens the launcher you already use.
  </p>

  <p>
    <a href="https://elomc.netlify.app/">Website</a> ·
    <a href="https://elomc.netlify.app/pt-br/">Site em português</a>
  </p>

  <p>
    <a href="https://www.youtube.com/watch?v=MV1GAM4cBx8"><img src="assets/branding/video.jpg" width="640" alt="Pixel art of a Minecraft-like field: the sign of Elo, a glowing chest in a minecart, and the words &quot;All your modpacks. One Minecraft.&quot;"></a>
    <br>
    <a href="https://www.youtube.com/watch?v=MV1GAM4cBx8">▶ Watch Elo in 3 minutes</a>
  </p>
</div>

```bash
elo                               # Open the interactive interface
elo instances play vanilla        # Switch to an instance and open your launcher
elo addons install fabric sodium  # Install a compatible addon
```

## Contents

- [Why use Elo?](#why-use-elo)
- [Requirements](#supported-systems-and-requirements)
- [Installation](#install-elo)
- [The interface](#quick-start-the-interface)
- [Commands](#quick-start-direct-commands)
- [Command reference](#command-reference)
- [Safety model](#safety-model)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing-and-development)

## Why use Elo?

Mods of one modpack fight with the mods of another, and the game may not even open. In Elo, each
modpack has its own instance, with its mods, worlds, and settings, and all of them use the Minecraft
that you already have.

Launchers such as Prism also keep modpacks separate, but you have to move to them, and they download
one more game, shared by all of their instances. Elo keeps your launcher and your game, so no space
goes to another copy. It fits best with launchers that use only one `.minecraft`, such as the official
one.

Elo is not a launcher: it does not install the game or Java. If you are starting
from zero and want one program that installs everything, a launcher such as Prism is the better choice.

With Elo, you can:

- Choose an instance and play: its mods, resource packs, shaders, configuration, and worlds take
  their places together.
- Search and install mods, modpacks, resource packs, and shaders from catalogs such as Modrinth.
- Install the addons that another one needs, and remove them when nothing uses them.
- Update all of the addons at once: Elo shows first what would stop working, and leaves it out.
- Update modpacks without losing settings, controls, and worlds.
- Find what may keep the game from opening, and undo the last changes.
- Recognize the mods that you added by hand.
- Preserve the original `.minecraft` directories before managing them.
- Use it without a graphical interface, even over SSH: windows with the keyboard or the mouse, or
  script-friendly commands.
- Read the code: it is all here. Elo has no ads, no account, and no telemetry.
- English and Brazilian Portuguese.
- Update or uninstall Elo without `sudo`.

<details>
<summary>When is another program the better choice?</summary>

| You want | Go with | Code |
| --- | --- | --- |
| One program for everything: the game, Java, and mods | [Prism Launcher](https://prismlauncher.org/) | Open source |
| The app from Modrinth itself, where the ads pay who makes the mods | [Modrinth App](https://modrinth.com/app) | Open source |
| A modpack that only CurseForge has | [CurseForge](https://www.curseforge.com/download/app) | Closed source |
| A button that backs up the whole modpack, worlds too | [ATLauncher](https://atlauncher.com/) | Open source |
| Only to update mods, with one command | [ferium](https://github.com/gorilla-devs/ferium) | Open source |
| To make a modpack with other people, using git | [packwiz](https://packwiz.infra.link/), [Pakku](https://github.com/juraj-hrivnak/Pakku) | Open source |

Already use Prism? Use both: Elo opens it too, and takes care of the profile that you choose.

</details>

## Supported systems and requirements

Elo runs on Linux, macOS, and Windows 10 and 11, on 64-bit Intel, AMD, and ARM processors.

You need an existing Minecraft directory. Elo is a single program and needs nothing
else. The installer uses `curl`, `tar`, `awk`, and `sha256sum` or `shasum`, which Linux and macOS
usually have, or the PowerShell that comes with Windows.

On Windows, Elo needs to be opened as an administrator, because Windows lets only administrators make the
symbolic links that show an instance to the game. The shortcut in the Start menu already asks for it. Your
launcher and the game open without these rights. Who turned on the
[Developer Mode](https://learn.microsoft.com/en-us/windows/advanced-settings/developer-mode) of Windows can
make links without an administrator.

Elo does not install Minecraft or Java. When your launcher does not have the loader of an instance,
**Play** installs it: Fabric, Quilt, Forge, or NeoForge. Launchers with profiles, such as Prism, install
it themselves. The installers of Forge and NeoForge run with the Java that your launcher downloads.

Forge lives from the ads of its download page, which Elo does not open. If you use it, consider
[supporting its authors](https://www.patreon.com/LexManos/).

## Install Elo

### Linux and macOS

```bash
curl -fsSL https://github.com/3nderXP/elo/releases/latest/download/install.sh | bash
```

The installer:

- downloads Elo for your system and refuses a file that does not match its checksum;
- installs it under `~/.local/share/elo`, with the `elo` command in `~/.local/bin`;
- creates a shortcut in the menu of the system, which opens the terminal in use;
- opens the setup guide the first time;
- never uses `sudo`, and does not touch `.minecraft`.

Use `--terminal <command>` to choose the terminal of the shortcut, or `--no-shortcut`:

```bash
curl -fsSL https://github.com/3nderXP/elo/releases/latest/download/install.sh | bash -s -- --no-shortcut
```

Later, `elo shortcut set <terminal>` changes it.

If the installer warns that `~/.local/bin` is not in `PATH`, add this line to
your shell configuration (`~/.bashrc`, `~/.zshrc`, or equivalent) and open a new terminal:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

### Windows

Open PowerShell from the Start menu, without an administrator, and paste:

```powershell
irm https://github.com/3nderXP/elo/releases/latest/download/install.ps1 | iex
```

The installer:

- downloads Elo for your processor and refuses a file that does not match its checksum;
- installs it for your user, in `%LOCALAPPDATA%\Programs\elo`, and adds the `elo` command to your `PATH`,
  which the terminals that you open after it can use;
- creates **Elo** in the Start menu, which asks for an administrator and opens in Windows Terminal, or in
  another terminal that you have;
- opens the setup guide the first time, and does not touch `.minecraft`.

To choose something else, set it before the command: `$env:ELO_TERMINAL = "wezterm"` for the terminal,
`$env:ELO_INSTALL_DIR` for the folder, or `$env:ELO_REF` for a version.

Elo has no digital signature yet, so Windows does not know who made it. The installation shows no warning
because of it, but when you open Elo, the question about an administrator says **unknown publisher**. Answer
**Yes** only when you opened Elo yourself. A `.zip` that you download with the browser shows another warning:
choose **More info** and **Run anyway**. When Smart App Control is on, Windows may block Elo.

### Coming from v0.6 or earlier

Run `elo update`. Your instances, the active one, and your settings stay as they are. Elo no
longer needs `jq`, `unzip`, or Gum, and removes its private copy of Gum in a later update.
`elo update --version v0.6.3` goes back to the previous version.

## Quick start: the interface

```bash
elo
```

The first time, if the installer did not do it already, a guide asks for the language, the theme, the terminal of the shortcut, your launcher, and
where your Minecraft is. Every question has a suggestion, so you can press Enter until the
end. Nothing is saved before the last step.

1. Open **Instances** and choose **New instance**, with a name, the Minecraft version, and
   the loader. Or choose **Find a modpack** to start from one of Modrinth or
   Feed The Beast, or **Import file** for a `.mrpack` of yours.
2. Open the instance and choose **Add addons**. The search shows only what works
   in it, **Gallery** shows its pictures, and the list of what will be installed appears before anything is
   downloaded.
3. Choose **Play**, with the launcher closed. Elo installs the loader that is missing, activates the
   instance, and opens your launcher. Legacy Launcher, Prism, PolyMC, MultiMC, and ATLauncher start the game
   by themselves, when they already have the version. In the others, you start it, and Elo says which version
   to choose. Your own files are kept, and come back when you deactivate it. To close Elo at this moment,
   choose it in **Settings > System > When you play**. **Activate** does the same without opening the
   launcher. From the second time, Home has the instance ready, with the same button.
4. Later, open **More** in the instance. **Update addons** or **Update modpack** shows what is new and what
   each version changes, and **Undo last change** goes back.

| Keys | Action |
| --- | --- |
| arrows and Enter | go everywhere, and choose |
| Tab and Shift+Tab | next and previous |
| `1` to `5` | Home, Instances, Addons, Settings, and Help |
| `p` | play |
| `i` | explain what is selected, when the title bar has an `i` |
| Esc | go back or cancel |

Everything also works with the mouse: windows move, resize, minimize, and maximize.
**Settings** has the theme, the language, the title bar of the terminal, the Minecraft directory, the launcher, updates, and the guide.
Elo finds the most common launchers and their folders, and any other one can be chosen by hand.
Without Minecraft yet, you can already create, import, and prepare instances.
There are eleven themes, from the Overworld to the Deep Dark and the Twilight Forest, and `t`
tries the next one. Somebody may also give you a secret code, which opens something exclusive:
type it in the `✦` button of Home.

## Quick start: direct commands

```bash
elo init --minecraft-path "$HOME/.minecraft"

elo instances create fabric-1_21 --version 1.21.1 --loader fabric
elo addons search sodium --instance fabric-1_21
elo addons install fabric-1_21 sodium
elo instances activate fabric-1_21
elo status
```

Do you already have mods and worlds? `elo instances capture my-minecraft` copies them to an
instance, and leaves the originals where they are.

On macOS, the directory is usually `~/Library/Application Support/minecraft`, and on Windows
`%APPDATA%\.minecraft`, or `$env:APPDATA\.minecraft` in PowerShell. The data of Elo is in `.elo`, in your user
folder.

## How instances work

Every instance is a directory with its own files:

```text
~/.elo/instances/fabric-1_21/
├── mods/
├── resourcepacks/
├── shaderpacks/
├── config/
├── saves/
├── options.txt
└── servers.dat
```

Settings, keys, and the server list belong to each instance: a new one starts with a copy
of the ones in use, or with the defaults of the game if you prefer. The maps and other folders
of common mods are separate too, and screenshots are shared. You choose who has what in
Settings, Files, or with `elo files`.

When an instance is active, Elo uses symbolic links to show these files inside
`.minecraft`. By default, what was there is backed up first. Switching instances changes the
links, and deactivating removes them and restores the originals.

## Command reference

`elo help <command>` explains each one, with every option.

### Global commands

| Command | Purpose |
| --- | --- |
| `elo` | Open the interface |
| `elo init [--minecraft-path <path>\|--without-minecraft]` | Choose the Minecraft directory, or open the guide |
| `elo files` | List what is separate or shared between instances |
| `elo files separate <file>` | Give each instance its own file or folder |
| `elo files share <file>` | Use the same one in every instance |
| `elo shortcut` | Tell which terminal the shortcut opens, and `list` the ones that Elo found |
| `elo shortcut set <terminal>` | Open another terminal, such as `kitty` or `"myterm --run {cmd}"` |
| `elo shortcut test` | Open a test window, and find another way when it does not work |
| `elo shortcut remove` | Remove the shortcut |
| `elo status` | Diagnose links, backups, and the active instance |
| `elo unlock <code>` | Open something exclusive with a secret code |
| `elo update` | Install the newest version: a stable one, unless you turned on the test versions |
| `elo uninstall` | Remove Elo and keep the instances |
| `elo version` (`--version`, `-v`) | Print the installed version |

### Instance commands

| Command | Purpose |
| --- | --- |
| `elo instances create <name>` | Create an instance |
| `elo instances capture <name>` | Create an instance from your current Minecraft |
| `elo instances duplicate <instance> <name>` | Copy an instance, with its worlds |
| `elo instances export <name> <file.elo>` | Save everything in a file, to keep or to use in another computer |
| `elo instances export <name> <file.elo> --share` | Save it for friends, who import without internet |
| `elo instances export <name> <file.mrpack>` | Make a modpack for other launchers |
| `elo instances import <name> <file.mrpack\|file.elo\|id-or-slug>` | Create an instance from a modpack or a .elo file |
| `elo instances update <name> [file.mrpack]` | Update the modpack, and keep what you changed |
| `elo instances version <name> <version>` | Change the Minecraft version, and migrate the addons with `--migrate` |
| `elo instances play <name>` | Activate an instance, install the loader that is missing, and open your launcher |
| `elo instances activate <name>` | Activate an instance or switch to it |
| `elo instances list` | List instances, versions, loaders, and the active one |
| `elo instances icon <name> <image>` | Choose the icon of an instance |
| `elo instances reset` | Deactivate and restore the original folders |
| `elo instances remove <name>` | Delete an instance |

`activate --mode replace` permanently deletes the folders that are in the way, instead of
keeping them. Use it only when that data does not matter.

### Addon commands

| Command | Purpose |
| --- | --- |
| `elo addons search <query>` | Search projects |
| `elo addons install <instance> <id-or-slug\|file.mrpack>` | Install an addon or a modpack |
| `elo addons list <instance>` | List the addons, and tell which files changed, are missing, or were added by hand |
| `elo addons update <instance>` | List newer versions, and what each one means |
| `elo addons update <instance> <id-or-slug>` | Update an addon, and what has to change with it |
| `elo addons update <instance> --all` | Update everything that works together |
| `elo addons check <instance>` | Find missing, incompatible, repeated, and damaged mods |
| `elo addons undo <instance>` | Undo the last change |
| `elo addons history <instance>` | List the changes that can be undone, and their size |
| `elo addons adopt <instance> [path]` | Recognize the files that you added by hand |
| `elo addons pin <instance> <id-or-slug>` | Keep an addon at its version, until `unpin` |
| `elo addons channel [release\|beta\|alpha]` | Choose which versions Elo offers |
| `elo addons remove <instance> <id-or-slug>` | Remove an addon and what only it needed |
| `elo addons provider` | Show or choose the preferred provider |

The modpacks of Feed The Beast are in another provider: `elo addons search stoneblock --provider ftb`,
and then `elo instances import <name> ftb-stoneblock-4 --provider ftb`.

`--dry-run` shows the plan of an installation, an update, or an undo, and changes nothing.
Shaders need `--platform iris` or `--platform optifine`, because that is not the mod loader.

Elo never overwrites an addon with different content. A file with the same name and the
exact content is reused, and anything else stops the installation.

### Updates that do not break the instance

Mods say which versions of other mods they need, and Elo reads that before it changes
anything. Each new version is marked as safe, as one that changes others, or as one that breaks
another addon, and `--all` leaves the last ones out.

Your settings stay as they are. When both you and a modpack changed the same file, yours
stays and Elo tells which one. The last five changes of each instance can be undone. Worlds are
never changed, and never go back: one that you opened with newer mods may not open with the
old ones.

### For scripts

Commands that change something ask first, and `--yes` answers for you. Set `ELO_LANG=en` to
always read the output in English. `ELO_HOME` uses another directory for the data of Elo.

## Safety model

Elo treats Minecraft data as user-owned data:

- Original folders are backed up at most once, and a backup is never overwritten.
- Links that Elo did not create are not removed.
- Downloads are checked before they are used.
- A modified addon is removed only by its exact path, with `--file`.
- What would stop another addon from working needs another question, or `--force`.
- An interrupted change of addons is undone before the next one.
- A failed deactivation keeps what is needed to recover.
- Tests use temporary directories and never access real Minecraft data.

Close Minecraft before switching instances.

## Update and uninstall

```bash
elo update                     # newest version
elo update --version v0.6.3    # an exact version
elo uninstall                  # restore Minecraft, remove Elo, and keep ~/.elo
elo uninstall --purge          # delete the instances and their worlds too
```

Elo tells when there is a new version, in the menu and at the end of the commands. The
interface also updates and uninstalls in **Settings > System**. The previous version stays on the disk for recovery.

To try what is new before it is ready, turn on **Settings > System > Test versions of Elo**. Elo then offers the
versions that are still being tested too, which may have problems. Turn it off, and you stay in the version that
you have until a newer stable one is out.

## Troubleshooting

### `elo: command not found`

Ensure `~/.local/bin` is in `PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

On Windows, open a new terminal: the ones that were open before the installation do not know the command.

### Windows does not let Elo make links

Open **Elo** from the Start menu, or run the command in a terminal opened with **Run as administrator**. When
your account is not an administrator, Windows asks for the password of one, and Elo still uses the Minecraft and
the instances of your account.

### Elo says that a file is in use

Windows does not let a file move while a program has it open. Close Minecraft, and any window that shows
the folder, and try again. Nothing was changed.

### An addon has a collision

There is a file with the same name and different content. Look at it with
`elo addons list <instance>`, and move or remove it before trying again.

### The game does not open after a change

`elo addons check <instance>` tells what is wrong and how to solve it, and
`elo addons undo <instance>` goes back.

### The launcher does not find the mods, or the game stops with `FileAlreadyExistsException`

A launcher from Flatpak only sees the folders that it has permission for. **Play** notices it and offers
the permission. To give it by hand, close the launcher and run this, with the name of yours:

```bash
flatpak override --user --filesystem=~/.elo/instances org.prismlauncher.PrismLauncher
```

### Links or backups look wrong

`elo status` tells what is missing, broken, or not from Elo. Read it before running
`elo instances reset`.

### The interface looks wrong in my terminal

XTerm opened by hand has few colors and an old font. Use the shortcut of Elo, which prepares
it, or choose another terminal in **Settings > System > Shortcut**.

### The window has no title bar

The shortcut hides it in the terminals that can do it, because Elo already has a button to leave. The
window moves with the keys of your system, such as Super and dragging. To have the title bar back, turn
on **Settings > Appearance > Terminal title bar**. Elo offers to open again at once, because only a new
window can have it.

### The shortcut does not open Elo

`elo shortcut test` opens a window in the chosen terminal, tries the other ways that terminals use, and
saves the one that works. For a terminal that needs something else, write its complete command, with
`{cmd}` in the place of Elo: `elo shortcut set "myterm --run {cmd}"`. The interface has the same in
**Settings > System > Shortcut**.

`ELO_ICONS=off` hides the pictures and `ELO_MOTION=off` stops the animations. Both are also in
**Settings > Appearance**.

## Known limitations

- One `.minecraft` directory at a time.
- Addons come only from Modrinth, and modpacks from Modrinth and Feed The Beast.
- Play does not start the game by itself in every launcher. The official one, TLauncher, and others have no
  known way to be asked, so Elo opens them and you start the game there.
- Minecraft and Java are not installed. Play does not install the loader in launchers with profiles, such
  as Prism, nor a Forge for Minecraft older than 1.7.10.
- On Windows, activating an instance needs an administrator or the Developer Mode, and the program has no
  digital signature.
- The launcher from the Microsoft Store is not found on Windows. Choose another one, or open it by hand after
  **Activate**.
- There is no JSON output.

## Contributing and development

With Go 1.26 or newer:

```bash
go run ./cmd/elo --help
go test ./...
```

`./install.sh --source .` builds and installs a checkout. For an isolated installation:

```bash
TEST_DIR="$(mktemp -d)"
./install.sh --source . --no-shortcut --install-dir "$TEST_DIR/elo" --bin-dir "$TEST_DIR/bin"
ELO_HOME="$TEST_DIR/data" "$TEST_DIR/bin/elo"
```

Code, a reported problem, or an idea: who helps gets a portrait on the
[wall of the site](https://elomc.netlify.app/#people).

Before contributing, see the [roadmap](https://github.com/3nderXP/elo/issues/65),
[code style](docs/specs/code-style.md), and [testing](docs/skills/testing.md). The rest of the
[documentation](docs/README.md) is in `docs/`.

## License

Elo is licensed under the [GNU General Public License v3.0](LICENSE).
