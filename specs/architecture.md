# Architecture

Elo is being rewritten from Bash to Go. Both live in this repository until
v0.7.0. The Bash version is frozen: it receives only critical fixes.

## Go program

One executable contains the command line, the interactive interface, and every
asset it needs. It requires no other program at run time.

```text
cmd/elo            creates the real dependencies and starts the program

internal/cli       commands, arguments, printed output, exit codes
internal/tui       interactive interface, described in tui.md

internal/settings  initialization and choices that apply to all of Elo
internal/instance  instance lifecycle and metadata
internal/link      links, backups, activation, reset, status
internal/addon     registry, dependencies, install, removal, and version migration plans
internal/modpack   modpack files, their checks, and their installation
internal/icon      icons of projects, kept on disk, and safe decoding of images
internal/update    releases, self-update, self-uninstall

internal/explain   errors and data of the core in the user's language, for cli and tui
internal/i18n      every text shown to the user, in each language
internal/modrinth  Modrinth API
internal/github    published versions of Elo
internal/web       downloads, shared by the two above
internal/storage   Elo's files on disk: paths, parsing, atomic writes
internal/platform  differences between Linux, macOS, and Windows
```

A package is created together with its first real code, never empty.

### Dependency direction

```text
cmd/elo ──> interfaces (cli, tui) ──> core ──> storage
   └──────> adapters (modrinth, github, platform) ──> core interfaces
```

- The core (`settings`, `instance`, `link`, `addon`, `modpack`, `icon`, `update`) MUST NOT import
  `cli` or `tui`, print, read input, or end the process. It returns data and
  errors, so the CLI, TUI, and future GUI share it.
- Operations that need confirmation are split in two: the core returns a plan, the
  interface shows it, and the core applies the accepted plan.
- The core declares the interfaces it needs, such as an addon provider or a link
  creator. Adapters implement them, and `cmd/elo` connects both sides.
- Operating system checks belong only in `internal/platform`.
- User-facing text belongs only in `internal/i18n`; see
  [localization](localization.md).

### Dependencies

A new module needs a reason in the pull request. Accepted:

| Module | Reason |
| --- | --- |
| `github.com/spf13/cobra` | Nested commands, flags, and help |
| `github.com/spf13/pflag` | Cobra's flag errors, needed to translate them |
| `golang.org/x/sync` | Several downloads at a time that stop when one fails |
| `golang.org/x/image` | WebP, the format of most icons, and good scaling |
| `golang.org/x/sys` | File locks on Windows |
| `golang.org/x/mod` | Order of versions, with pre-releases |
| `golang.org/x/term` | Tells whether a person can answer a question |
| `charm.land/bubbletea/v2`, `lipgloss/v2` | Interactive interface |
| `charm.land/bubbles/v2` | Text field, with editing keys and paste, and spinner |
| `github.com/charmbracelet/harmonica` | Springs that move the windows |
| `github.com/charmbracelet/colorprofile`, `x/ansi`, `ultraviolet` | What colors a terminal shows, cutting styled text, and placing it on the screen; already required by the two above |

### Installed files

```text
~/.local/share/elo/          the program
├── install.conf             installation choices, parsed as data
├── current -> releases/<id>
└── releases/
    ├── <id>/                time and process number, as in 20261224120000-4242
    │   ├── elo
    │   ├── elo.sh -> elo    for commands and shortcuts of the Bash version
    │   ├── lib/launcher.sh  for shortcuts of the Bash version
    │   └── assets/branding/shortcut-icon.png
    └── <id>/                previous version, kept for recovery
~/.local/bin/elo             link to current/elo

~/.elo/                      user data, described in storage.md
```

The program and the user data never share a directory: updating or removing Elo
cannot touch an instance. The active and the previous release are kept; older ones
are removed. #39 defines the Windows equivalents.

### Installation and update

`install.sh` only downloads the archive of a release, checks it against
`checksums.txt`, and runs `elo setup` from it. Everything else is in Go:

1. `elo setup` checks the paths, chooses the terminal of the shortcut, copies itself to
   a new release directory, and switches `current`. A failure restores `install.conf` and
   `current`, so the previous release stays in use.
2. `elo update` downloads and checks the archive as the script does, and runs the
   `setup` of the new version, which knows its own layout.
3. A version from before the archives installs itself with its own `install.sh`. This is
   how a user goes back to the Bash version.
4. The updater of the Bash version downloads `install.sh` of the new version and calls it
   with `--repo`, `--ref`, `--install-dir`, and `--bin-dir`. These options, the format of
   `install.conf`, and the names of the releases MUST NOT change while people may still
   update from v0.6.

## Bash program (frozen)

```text
elo.sh                bootstrap and command dispatch
assets/branding/{elo.asc,shortcut-icon.png} installed terminal and shortcut branding
lib/utils.sh          validation, messages, confirmation
lib/help.sh           help text
lib/config.sh         configuration and state persistence
lib/instance.sh       instance lifecycle
lib/link.sh           symlinks, backup, activation, reset, status
lib/update.sh         release selection and installer delegation
lib/self.sh           installer-owned self-uninstallation
lib/provider.sh       provider routing, addon registry, and lifecycle
lib/provider_modrinth.sh Modrinth API requests and downloads
lib/mrpack.sh         validated local Modrinth modpack instance imports
lib/interactive.sh     Gum UI that delegates to existing command functions
lib/launcher.sh        graphical shortcut terminal adapter
```

`elo.sh` contains no business logic. Functions use the `elo_` prefix; command
handlers use `elo_cmd_`. Sensitive filesystem operations belong in `lib/link.sh`.
`install.sh` must not initialize runtime data or touch
`.minecraft`.

The installer writes `install.conf` under its installation root with the
repository, command directory, private Gum path, and graphical-shortcut
terminal preference. Update, shortcut-launcher, and self-uninstall code parse
this file as data. The update command delegates
staged download, validation, and atomic activation to the target release's
installer.

On Linux and macOS, the installer owns terminal detection and Gum-powered
shortcut setup. The launcher translates the stored preference into terminal-specific
arguments; CLI runtime code has no terminal-emulator dependency. Desktop files,
macOS application bundles, and Warp launch-configuration files carry explicit
Elo ownership markers and are removed only while those markers remain intact.

Provider modules implement `search`, paginated `search_page`, `project_type`,
`resolve`, `get_dependencies`, and `download` functions. Modpack projects are
routed through `lib/mrpack.sh` after provider resolution and archive download. Paginated search
returns the provider's total hit count before its result rows. The provider
manager owns CLI behavior, recursive dependency coordination, `addons.conf`,
and derived addon integrity caches; provider-specific modules do not write
runtime state.