# Runtime

- Go 1.26 or newer builds it; users do not need Go
- Linux, macOS, and Windows on amd64 and arm64
- One executable with embedded assets, built without cgo
- No external programs: it does not call `curl`, `jq`, `unzip`, `tar`, or Gum. Only the
  shortcut runs others: the terminal that the user chose, and
  `update-desktop-database` when it exists
- `install.sh` needs `curl`, `tar`, `awk`, and `sha256sum` or `shasum`; with
  `--source`, only Go
- `ELO_GITHUB` replaces `https://github.com` in `elo update`, for tests
- The build sets the version with `-ldflags "-X main.version=<tag>"`; other
  builds report `development`
- No authentication required for public Modrinth API access

Windows builds and tests run in CI, but Windows is not supported until v0.12.0.

## Terminals of the shortcut

The Linux shortcut is written under `${XDG_DATA_HOME:-$HOME/.local/share}/applications`.
Elo knows Warp, Kitty, GNOME Terminal and Console, Konsole, Xfce Terminal, MATE Terminal,
Tilix, WezTerm, Alacritty, foot, QTerminal, LXTerminal, and XTerm. Another executable can
receive a program directly, or after `--` or `-e`. Warp uses its launch configurations,
because it does not accept a program in its command.

On macOS, the shortcut is `Elo.app` under `~/Applications`, and opens Apple Terminal by
default. `ELO_APPLICATIONS_DIR` changes the directory on both systems.

Shortcuts, bundles, and Warp files have a mark of Elo, and are changed only while they
have it. `--configure-shortcut` asks for the terminal again, `--terminal <command>` chooses
it without a question, and `--no-shortcut` removes the shortcut.
