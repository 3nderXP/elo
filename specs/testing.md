# Testing

`.github/workflows/ci.yml` runs the checks on Linux and Windows for every pull
request and every merge into `develop`, and the shell suites on Linux. macOS runs the same
as Linux, but its machines can take long to arrive, so it runs only in a pull request to
`main`, after its merge, and when asked:

```bash
gh workflow run ci.yml --ref develop
```

Ask for it after changing what macOS does differently, and before a release candidate.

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
| `test_provider.sh` | search, installation with dependencies, adoption, removal, and version migration |
| `test_mrpack.sh` | modpacks from a file and from the provider, and refused archives |
| `test_install.sh` | `install.sh`: first installation, shortcuts, corrupt downloads, foreign files, removal, and the update from the last Bash version |

```bash
bash -n install.sh tests/*.sh
for suite in tests/test_*.sh; do "$suite"; done
```

The first three build the program, or test the one in `ELO_TEST_EXECUTABLE`. `test_elo.sh`
and `test_provider.sh` also accept the names of the tests to run. `test_install.sh` takes
the Bash version from the tag `v0.6.3`, which must exist in the clone:
`git fetch origin tag v0.6.3`.

`tests/fake_modrinth.py` is a local server that stands in for Modrinth, through
`ELO_MODRINTH_API`. A fake `curl` serves the releases to `install.sh`.
`tests/in_terminal.py` runs a command in a terminal of its own.

Failures at each step of an installation are tested in `internal/update`, and shortcuts of
each system in `internal/platform`.

Tests must use temporary `ELO_HOME` and `.minecraft` directories, remain offline, and
clean only their own temporary data.
