# Testing

Read before writing a test, and before saying that a change is ready.

`.github/workflows/ci.yml` runs the checks on Linux and Windows for every pull
request, and the shell suites on Linux. After a merge into `develop` or `main`,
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

## Shell suites

They test the real executable from the outside, with commands and files:

| Suite | What it covers |
| --- | --- |
| `test_elo.sh` | instances, activation, backups, replace mode, foreign links, paths with spaces, and confirmations |
| `test_provider.sh` | search, installation with dependencies, adoption, updates, check, undo, removal, and version migration |
| `test_mrpack.sh` | modpacks from a file and from the provider, their update, and refused archives |
| `test_ftb.sh` | modpacks of Feed The Beast: search, import, update, and undo |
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
