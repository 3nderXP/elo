# Testing

Read before writing a test, and before saying that a change is ready.

`.github/workflows/ci.yml` runs the checks on Linux and Windows for every pull
request, the shell suites on Linux, and the test of `install.ps1` on Windows. After a merge into `develop` or `main`,
the Go checks also run on macOS; look at that result before a release.

## Go

```bash
gofmt -l cmd internal     # must print nothing
go fix -diff ./...        # must print nothing
go mod tidy -diff         # must print nothing
go vet ./...
go test ./...
```

Tests use `t.TempDir()`, never the network or real user data.

What is only for Windows is in files `*_windows.go`, which `GOOS=windows go vet ./...` checks from any system.
[Wine](https://www.winehq.org/) runs their tests on Linux before CI does. It gives every right and has no
question of an administrator, so it does not replace a real Windows:

```bash
export WINEPREFIX="$(mktemp -d)" WINEDEBUG=-all
export WINEDLLOVERRIDES=winemenubuilder.exe=d   # or a shortcut of a test goes to the menu of this computer
wine wineboot >/dev/null 2>&1   # or the first test waits for what Wine leaves running
GOOS=windows go test -exec wine ./internal/link ./internal/platform ./internal/update
```

## By hand

Never with the real `~/.elo` and `~/.minecraft`, not even to look: an activation moves folders. This is
an empty Elo with an empty game:

```bash
TEST_DIR="$(mktemp -d)"
mkdir -p "$TEST_DIR/.minecraft/mods"
export ELO_HOME="$TEST_DIR/elo"
go run ./cmd/elo init --minecraft-path "$TEST_DIR/.minecraft"
go run ./cmd/elo                # the interface
ELO_LANG=pt-BR go run ./cmd/elo # in Portuguese
go run ./cmd/elo-gallery        # the interface over sample instances, in every theme
```

- When the look changes, see it also in a terminal of 80 by 24, and with `NO_COLOR=1`.
- The installation, the update, and the shortcut need an installed copy. The README has the commands for
  an isolated one, in "Contributing and development".
- The search in the catalogs uses the internet here. For a test that repeats, use the local servers
  below.
- The files where launchers keep accounts, such as `launcher_profiles.json`, are never opened or
  printed. A test of the loaders makes its own.
- To ask the user for a test, say exactly what to open, what to press, and what should happen.

### On Windows

What no other test shows: the question of Windows, the rights of the launcher, and the game reading the links.
Use a computer or a virtual machine whose Minecraft has nothing to lose, or copy `%APPDATA%\.minecraft` first.
Repeat it in Windows 10 and 11, and in an account of an administrator and in a standard one.

| Step | What should happen |
| --- | --- |
| Paste the command of the README in PowerShell, without an administrator | the checksum is accepted, and the guide opens |
| Open a new terminal, and run `elo version` | the version |
| In that terminal, without an administrator, activate an instance: `elo instances activate <name>` | with the Developer Mode off, it says how to open Elo, and `elo status` shows that nothing changed |
| Open **Elo** in the Start menu | Windows asks for an administrator, and Elo opens in Windows Terminal. In a standard account, with the password of another one, the instances are the same |
| Create two instances with a mod in each one, and choose **Play** in the first | the launcher opens. In the Task Manager, tab Details, column Elevated, it says No |
| Start the game | it has the mod, the settings, and the worlds of the first instance |
| With the game open, activate the second instance | it says which file is in use, and nothing changes |
| Close the game, and choose **Play** in the second | the game has the other mod and other worlds |
| Repeat with another launcher, such as Legacy Launcher | the same |
| `elo shortcut set` for each terminal of `elo shortcut list`, and then the Start menu | the interface has its colors and symbols, and the keys and the mouse work |
| Deactivate the instance | the original files are back in `.minecraft` |
| `elo uninstall` | the Start menu, the `PATH`, and `%LOCALAPPDATA%\Programs\elo` have nothing of Elo, and `%USERPROFILE%\.elo` stays |

Write the result in the issue, with the version of Windows, of the launcher, and of the terminal.

## Shell suites

They test the real executable from the outside, with commands and files:

| Suite | What it covers |
| --- | --- |
| `test_elo.sh` | instances, activation, backups, replace mode, foreign links, paths with spaces, and confirmations |
| `test_provider.sh` | search, installation with dependencies, adoption, updates, check, undo, removal, and version migration |
| `test_mrpack.sh` | modpacks from a file and from the provider, their update, and refused archives |
| `test_ftb.sh` | modpacks of Feed The Beast: search, import, update, and undo |
| `test_install.ps1` | `install.ps1`, on Windows: installation, Start menu, `PATH`, update, corrupt download, links, and removal. It changes the `PATH` of the user for a moment, so it is for CI |
| `test_install.sh` | `install.sh`: first installation, shortcuts, corrupt downloads, foreign files, removal, and the update from the last Bash version |

```bash
bash -n install.sh tests/*.sh
for suite in tests/test_*.sh; do "$suite"; done
```

The first four build the program, or test the one in `ELO_TEST_EXECUTABLE`. `test_elo.sh`
and `test_provider.sh` also accept the names of the tests to run. `test_install.sh` takes
the Bash version from the tag `v0.6.3`, which must exist in the clone:
`git fetch origin tag v0.6.3`.

`tests/fake_modrinth.py` is a local server that stands in for Modrinth, through
`ELO_MODRINTH_API`, and `tests/fake_ftb.py` for Feed The Beast, through `ELO_FTB_API`. The mods of the first are real files that say what they need. A fake `curl` serves the releases to `install.sh`.
`tests/in_terminal.py` runs a command in a terminal of its own.

Failures at each step of an installation are tested in `internal/update`, and shortcuts of
each system in `internal/platform`.

Tests must use temporary `ELO_HOME` and `.minecraft` directories, remain offline, and
clean only their own temporary data. They are deterministic, and add no dependency.

A change in links or backups covers original, absent, replaced, external, broken, and divergent paths,
the switch of instances, the reset, spaces in paths, and failures that keep the backup.
