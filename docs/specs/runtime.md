# Runtime

- Go 1.26 or newer builds it; users do not need Go
- Linux, macOS, and Windows on amd64 and arm64
- One executable with embedded assets, built without cgo
- No external programs: it does not call `curl`, `jq`, `unzip`, `tar`, or Gum. Only the
  shortcut runs others: the terminal that the user chose, and
  `update-desktop-database` when it exists
- `install.sh` needs `curl`, `tar`, `awk`, and `sha256sum` or `shasum`; with
  `--source`, only Go
- The build sets the version with `-ldflags "-X main.version=<tag>"`; other
  builds report `development`
- No authentication required for public Modrinth API access

Windows builds and tests run in CI, but Windows is not supported yet. The decision and what is missing
are in [#39](https://github.com/3nderXP/elo/issues/39).

## Variables

| Variable | Use |
| --- | --- |
| `ELO_HOME` | where the data is, instead of `~/.elo` |
| `ELO_LANG` | the language of one run, such as `en` or `pt-BR`; see [localization](localization.md) |
| `ELO_MOTION=off`, `ELO_ICONS=off` | the interface without animations, or without icons, for one run |
| `NO_COLOR` | the interface without colors |
| `ELO_REF`, `ELO_TERMINAL`, `ELO_INSTALL_DIR`, `ELO_BIN_DIR`, `ELO_REPOSITORY` | the same as the options of `install.sh` |
| `ELO_MODRINTH_API`, `ELO_FTB_API` | another address for the catalogs, for tests |
| `ELO_GITHUB` | another address instead of `https://github.com`, in `elo update` and `elo unlock`, for tests |
| `ELO_APPLICATIONS_DIR` | where the shortcut goes, for tests |
| `ELO_TEST_EXECUTABLE` | the program that the shell suites test, instead of building one |

## Terminals of the shortcut

The Linux shortcut is written under `${XDG_DATA_HOME:-$HOME/.local/share}/applications`.
Elo knows how to open a program in the common terminals, listed in
`internal/platform/terminals.go`. It also finds the applications of the menu whose
`Categories` have `TerminalEmulator`, and reads what goes before a program from
`X-TerminalArgExec` or `X-ExecArg`, as `xdg-terminal-exec` does. Without that key, and for a
command that the user types, Elo uses `-e`. Terminals that slide from the edge of the screen,
such as Guake, are left out, because they are not made to open a program.

The terminal in use is the first suggestion, and XTerm the last. Elo recognizes the one in use
by a variable that only it sets, because most terminals say in `TERM` that they are XTerm.
Warp uses its launch configurations, because it does not accept a program in its command.

XTerm starts with an old font, a small window, and few colors, so the shortcut asks it for
256 colors, a scalable font, and 120 by 36 characters. The arguments are chosen when the
shortcut opens, so an update also corrects shortcuts that already exist.

On macOS, the shortcut is `Elo.app` under `~/Applications`, and opens Apple Terminal by
default. `ELO_APPLICATIONS_DIR` changes the directory on both systems.

Shortcuts, bundles, and Warp files have a mark of Elo, and are changed only while they
have it. `--configure-shortcut` asks for the terminal again, `--terminal <command>` chooses
it without a question, and `--no-shortcut` removes the shortcut.
