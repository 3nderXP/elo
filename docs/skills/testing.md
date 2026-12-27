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
