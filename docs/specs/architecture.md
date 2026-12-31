# Architecture

One executable contains the command line, the interactive interface, and every
asset it needs. It requires no other program at run time, except for the Java that runs the installers of
Forge and NeoForge.

```text
cmd/elo               creates the real dependencies and starts the program
cmd/elo-gallery       opens the interface over sample instances, for developers
cmd/elo-gift          gives exclusive themes, for the author of Elo

internal/cli          commands, arguments, printed output, exit codes
internal/tui          interactive interface, described in tui.md

internal/settings     initialization and choices that apply to all of Elo
internal/instance     instance lifecycle and metadata
internal/link         links, backups, activation, reset, status
internal/addon        registry and plans of every change of addons, described in addons.md
internal/manifest     what mod files say about themselves, and the versions that they accept
internal/lineup       which mods of an instance do not work together
internal/history      changes of files that can be undone
internal/modpack      modpack files: their checks, installation, update, and export
internal/recommended  addons that Elo recommends, the same as on the site
internal/parcel       complete instances in one .elo file
internal/replica      instances copied from .minecraft or from another instance
internal/launcher     the program that starts the game and its folders, described in launchers.md
internal/loader       versions of the game that a launcher has, and the installation of mod loaders
internal/icon         icons of projects, kept on disk, and safe decoding of images
internal/album        pictures of the pages of addons, which are not kept
internal/update       releases, self-update, self-uninstall
internal/gift         what secret codes open, described in gifts.md
internal/giftshop     who has each code, and the publishing of the gifts, for the author of Elo

internal/explain      errors and data of the core in the user's language, for cli and tui
internal/i18n         every text shown to the user, in each language
internal/modrinth     Modrinth API
internal/ftb          Feed The Beast API, described in providers.md
internal/fabric       services where Fabric and Quilt publish their loaders
internal/forge        repositories and installers of Forge and NeoForge
internal/github       published versions of Elo, gifts, and the photos of who makes it
internal/web          downloads, shared by the five above
internal/storage      Elo's files on disk: paths, parsing, atomic writes
internal/platform     differences between Linux, macOS, and Windows
```

A package is created together with its first real code, never empty.

## Dependency direction

```text
cmd/elo ──> interfaces (cli, tui) ──> core ──> storage
   └──────> adapters (modrinth, ftb, fabric, forge, github, platform) ──> core interfaces
```

- The core (`settings`, `instance`, `link`, `launcher`, `loader`, `addon`, `manifest`, `lineup`, `history`, `modpack`, `replica`,
  `parcel`, `icon`, `album`, `update`, `gift`) MUST NOT import
  `cli` or `tui`, print, read input, or end the process. It returns data and
  errors, so the CLI, TUI, and future GUI share it.
- Operations that need confirmation are split in two: the core returns a plan, the
  interface shows it, and the core applies the accepted plan.
- The core declares the interfaces it needs, such as an addon provider or a link
  creator. Adapters implement them, and `cmd/elo` connects both sides.
- Operating system checks belong only in `internal/platform`.
- User-facing text belongs only in `internal/i18n`; see
  [localization](localization.md).

## Dependencies

A new module needs a reason in the pull request. Accepted:

| Module | Reason |
| --- | --- |
| `github.com/spf13/cobra` | Nested commands, flags, and help |
| `github.com/spf13/pflag` | Cobra's flag errors, needed to translate them |
| `github.com/BurntSushi/toml` | The files where Forge and NeoForge mods describe themselves, and the ones of themes |
| `golang.org/x/sync` | Several downloads at a time that stop when one fails |
| `golang.org/x/image` | WebP, the format of most icons, and good scaling |
| `golang.org/x/sys` | What only Windows has: locks, rights, the registry, and shortcuts |
| `golang.org/x/mod` | Order of versions, with pre-releases |
| `golang.org/x/term` | Tells whether a person can answer a question, and how wide the terminal is |
| `charm.land/bubbletea/v2`, `lipgloss/v2` | Interactive interface, and colors in the Command Prompt of Windows |
| `charm.land/bubbles/v2` | Text field, with editing keys and paste, and spinner |
| `github.com/charmbracelet/harmonica` | Springs that move the windows |
| `github.com/charmbracelet/colorprofile`, `x/ansi`, `ultraviolet` | What colors a terminal shows, cutting styled text, and placing it on the screen; already required by the two above |

## Installed files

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
are removed.

On Windows, only some users can make links, so nothing depends on them, and the program in use is always in
the same place:

```text
%LOCALAPPDATA%\Programs\elo\   the program
├── install.conf               the same choices
├── elo.ico                    icon of the shortcut
├── bin\elo.exe                in use. This folder is in the PATH of the user
└── releases\<id>\elo.exe      previous version, kept for recovery

%USERPROFILE%\.elo\            user data
```

Windows does not replace or delete a program that is running, but it renames one. An update renames `elo.exe`
to its place in `releases`, and puts the new one there. A removal moves the one that is running to the
temporary folder.

## Installation and update

`install.sh`, and `install.ps1` on Windows, only download the archive of a release, check it against
`checksums.txt`, and run `elo setup` from it. Everything else is in Go:

1. `elo setup` checks the paths, chooses the terminal of the shortcut, copies itself to
   a new release directory, and switches `current`. A failure restores `install.conf` and
   `current`, so the previous release stays in use. On Windows, it does the same by renaming the program.
2. `elo update` downloads and checks the archive as the script does, and runs the
   `setup` of the new version, which knows its own layout.
3. A version from before the archives installs itself with its own `install.sh`. This is
   how a user goes back to the Bash version.
4. The updater of the Bash version downloads `install.sh` of the new version and calls it
   with `--repo`, `--ref`, `--install-dir`, and `--bin-dir`. These options, the format of
   `install.conf`, and the names of the releases MUST NOT change while people may still
   update from v0.6.
5. The private Gum of the Bash version is deleted with the last release that uses it.
