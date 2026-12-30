# Runtime

- Go 1.26 or newer builds it; users do not need Go
- Linux, macOS, and Windows on amd64 and arm64
- One executable with embedded assets, built without cgo
- No external programs: it does not call `curl`, `jq`, `unzip`, `tar`, or Gum. Only the
  shortcut and its test run others: the terminal that the user chose, `open` on macOS, `conhost` on Windows,
  and `update-desktop-database` when it exists
- `install.sh` needs `curl`, `tar`, `awk`, and `sha256sum` or `shasum`; with
  `--source`, only Go
- `install.ps1` needs only the PowerShell that comes with Windows, 5.1, and also works in PowerShell 7
- The build sets the version with `-ldflags "-X main.version=<tag>"`; other
  builds report `development`
- No authentication required for public Modrinth API access

On Windows, Elo needs the right to make links: an administrator, or the Developer Mode. Why, and what it does
with it, is in [linking](linking.md#on-windows). Installing, updating, and uninstalling do not need it.

## Variables

| Variable | Use |
| --- | --- |
| `ELO_HOME` | where the data is, instead of `~/.elo` |
| `ELO_LANG` | the language of one run, such as `en` or `pt-BR`; see [localization](localization.md) |
| `ELO_MOTION=off`, `ELO_ICONS=off` | the interface without animations, or without icons, for one run |
| `NO_COLOR` | the interface without colors |
| `ELO_REF`, `ELO_TERMINAL`, `ELO_INSTALL_DIR`, `ELO_BIN_DIR`, `ELO_REPOSITORY` | the same as the options of `install.sh`, and of `install.ps1`, which has no `ELO_BIN_DIR` |
| `ELO_MODRINTH_API`, `ELO_FTB_API` | another address for the catalogs, for tests |
| `ELO_FABRIC_API`, `ELO_QUILT_API`, `ELO_FORGE_API`, `ELO_NEOFORGE_API` | another address for the loaders, for tests |
| `ELO_GITHUB` | another address instead of `https://github.com`, in `elo update`, `elo unlock`, and the photos in About, for tests |
| `ELO_APPLICATIONS_DIR` | where the shortcut goes, for tests |
| `ELO_TEST_EXECUTABLE` | the program that the shell suites test, instead of building one |

## Terminals of the shortcut

The Linux shortcut is `elo.desktop`, under `${XDG_DATA_HOME:-$HOME/.local/share}/applications`. On
macOS it is `Elo.app`, under `~/Applications`. On Windows it is `Elo.lnk`, in the Start menu of the user.
`ELO_APPLICATIONS_DIR` changes the directory on all of them.
They run `elo launch`, which opens Elo in the chosen terminal. The one of Windows has the choice "Run as
administrator", so the terminal and Elo receive the rights that the links need, after the question of Windows.

### What Elo finds

- The terminals that it knows, by their command: `knownTerminals`, in `internal/platform/terminals.go`.
  What is not in the `PATH` is also looked for in `/snap/bin`.
- On macOS, the ones that it knows by their place in `/Applications` or `~/Applications`:
  `macTerminals`, in `internal/platform/mac_terminals.go`. They win over a command of the same terminal.
- On Linux, the applications of the menu whose `Categories` have `TerminalEmulator`. What goes before
  a program comes from `X-TerminalArgExec` or `X-ExecArg`, as `xdg-terminal-exec` does. Terminals that
  slide from the edge of the screen, such as Guake, are left out, because they are not made to open a
  program.

- On Windows, the ones that it knows by their command or by their place in the folders of programs:
  `windowsTerminals`, in `internal/platform/windows_terminals.go`. Windows Terminal is the first one, and the
  Command Prompt is the last, because it always exists.

The terminal in use is the first suggestion, and XTerm the last. Elo recognizes the one in use
by a variable that only it sets, because most terminals say in `TERM` that they are XTerm. Windows Terminal
gives its variable also to the terminals that open from it, so any other one wins over it.

### How a terminal opens Elo

Each terminal has a mode, which is saved in `install.conf`, so its name never changes:

| Mode | The terminal receives |
| --- | --- |
| `direct`, `double-dash`, `dash-e`, `dash-x`, `xfce`, `wezterm` | the program, after nothing, `--`, `-e`, `-x`, `--command=`, or `start --` |
| `mac-terminal` | the program as a file to open, in Apple Terminal |
| `warp` | the address of a launch configuration, because Warp does not accept a program |
| `windows-terminal` | the program, after `-w new`, so that it never becomes a tab of a window without the rights |
| `wezterm-alone` | the program, after `start --always-new-process --`, for the same reason |
| `powershell`, `console` | the program, in a window of `conhost`: inside of PowerShell, or alone |
| `written` | what the user wrote, with the program in the place of `{cmd}`; saved in `TERMINAL_ARGUMENTS` |
| `by-hand` | nothing: the user types `elo` there |

A mode that needs a file has an entry in `launchFiles`, in `internal/platform/launch_files.go`, with its
place in each system and its content. The file is created with the shortcut, and removed with it.

A complete command, such as `myterm --run {cmd}`, is separated in words as a shell does, but no shell
runs it, and nothing in it is expanded.

The launch configuration of Warp on Windows runs only `elo`, which is in the `PATH`, because Warp runs it in
the shell of the user, and each one has its own way to write a path. The terminals of Windows follow their
documentation, and nobody tried them on a real Windows yet ([#59](https://github.com/3nderXP/elo/issues/59)).

An application of macOS opens with `open`. It receives the program as a file, or as arguments of a
new copy (`open -n --args`), because one that is already open ignores them. iTerm2 asks before it
runs a program, and can remember the answer. Apple Terminal, Ghostty, WezTerm, and Alacritty were tried
on macOS 26. Kitty and Warp follow their documentation, and nobody tried them on macOS yet.

### The title bar

The shortcut opens the terminal without its title bar, because the interface has its own controls and
its own way to leave. The preference is `TITLE_BAR`, in [storage](storage.md), and `elo launch` reads it
each time. `withoutTitleBar`, in `internal/platform/title_bars.go`, has the arguments of each terminal
that can do it: Kitty, Alacritty, Ghostty, WezTerm, foot, Xfce Terminal, Terminator, Tilix, and Windows
Terminal, whose focus mode also hides the tabs.

- The arguments are for one window. Elo never changes the settings of a terminal.
- The others have no such option, so their title bar stays, and the interface says so.
- An open window cannot change it. After the choice, the interface offers to open Elo again in a new
  window of the shortcut, and closes the old one. When the new one does not open, the old one stays.
  Nothing is asked when the window already is as the user wants, or the terminal cannot hide it.
- It also stays in a command that the user wrote, which runs as it is, and in `by-hand`, where the
  terminal goes on after Elo.
- Without it, the window moves and changes its size with the keys of the system, such as Super and
  dragging.

Kitty 0.32, Alacritty 0.13, and WezTerm from Flatpak were tried on GNOME 46, with Wayland. The others
follow their documentation.

### Terminals that Elo does not know

A command that the user types, and an application of the menu that declares no argument, are guesses
with `-e`. Elo tests a guess before it trusts it:

1. It opens a small program in the terminal, in each mode of `waysToTry`, starting with the guess. The
   program leaves a file only when it has a terminal, so Elo knows which mode opened a window.
2. It asks whether the user saw the window. The answer *no* goes on to the next mode.
3. The mode that worked is saved. When none does, `by-hand` is.

A slow window counts for the mode that opened it. The files of the test are in a folder `.trial-*` of
the installation, and are deleted after it, by the next test, and by `elo uninstall`. A terminal that
needs a file opens Elo itself, because its file has the command of Elo. Without somebody to answer, a
guess is saved, and Elo says how to test it.

### When the terminal is gone

`elo launch` opens Elo in another installed terminal, without changing the choice, because a shortcut
that does nothing explains nothing. The interface then says what happened and where to choose again.

### Details

XTerm starts with an old font, a small window, and few colors, so the shortcut asks it for
256 colors, a scalable font, and 120 by 36 characters. The arguments are chosen when the
shortcut opens, so an update also corrects shortcuts that already exist.

Shortcuts, bundles, and the files that a terminal reads have a mark of Elo, and are changed only while
they have it.

The choice changes in **Settings, System, Shortcut**, with `elo shortcut`, in the setup guide, and with
the options of the installer: `--configure-shortcut` asks again, `--terminal <command>` chooses without
a question, and `--no-shortcut` removes the shortcut. How to add a terminal is in
[adding a terminal](../skills/add-terminal.md).
