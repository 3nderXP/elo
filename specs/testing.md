# Testing

`.github/workflows/ci.yml` runs the Go checks on Linux and Windows and the Bash
suites on Linux for every pull request. After a merge into `develop` or `main`,
the Go checks also run on macOS; look at that result before a release. The frozen
Bash version is not tested on macOS.

## Go

```bash
gofmt -l cmd internal     # must print nothing
go fix -diff ./...        # must print nothing
go mod tidy -diff         # must print nothing
go vet ./...
go test ./...
```

Tests use `t.TempDir()`, never the network or real user data.

## Shared tests

`test_elo.sh`, `test_provider.sh`, and `test_mrpack.sh` use only commands and files,
so they can test any Elo executable. They measure how much of the Go port is
complete. `test_elo.sh` also accepts the names of the tests to run:

```bash
go build -o elo ./cmd/elo
ELO_TEST_EXECUTABLE="$PWD/elo" ./tests/test_elo.sh test_version_command
```

Without `ELO_TEST_EXECUTABLE` they test `elo.sh`. When a command is ported, add its
tests to the "Shared tests already ported" step of `ci.yml`.

`tests/fake_modrinth.py` is a local server that stands in for Modrinth. Any Elo
executable uses it through `ELO_MODRINTH_API`. `test_provider.sh` starts it and also
accepts the names of the tests to run. `test_mrpack.sh` uses it for the Go program, with
the files of the test, and replaces `curl` for the Bash version, which accepts only the
real addresses.

### Behavior without shared tests

The port must add Go tests for these, because the shared tests do not cover them:

- `instances version --remove-incompatible`, done in `internal/addon/migrate_test.go`;
- the interactive interface, tested only through Bash functions. Instances, setup,
  and status are done, in `internal/tui/app_test.go`;
- `update` and `uninstall`, tested only through the Bash installer.

## Bash

`tests/test_elo.sh` covers instance management, backups, replace mode, external
symlinks, active-instance removal, paths with spaces, help, and confirmations.
`tests/test_install.sh` covers isolated installation, latest-stable updates,
exact pre-release updates, and two-release retention with a local fake GitHub
transport. It also verifies private Gum installation, legacy global-Gum
preservation, Linux and macOS graphical-shortcut creation, detected-terminal
persistence, launcher delegation, shortcut cleanup, and self-uninstallation.

`tests/test_provider.sh` covers provider search, dependency planning and
installation, registry scanning, adoption, and safe addon removal using an
offline fake Modrinth transport. It also verifies type-aware loader filtering and
per-installation shader platform resolution.

`tests/test_addon_cache.sh` calls Bash functions to verify partial final pages,
integrity-cache reuse, directed rehashing after file changes, and cache removal
with an instance.

`tests/test_mrpack.sh` builds offline `.mrpack` fixtures and covers provider API
resolution and archive download, direct local installation, empty-instance
metadata adoption, non-empty-instance warnings, client file selection, optional
files, layered overrides, registry metadata, path traversal rejection, hash
failures, existing-instance protection, and atomic cleanup.

`tests/test_interactive.sh` uses deterministic Gum-response stubs to verify
that interactive menus expose the CLI operations and delegate their selected
options to the existing command handlers. It also covers paginated list wiring,
page boundaries, contextual Previous/Next navigation, adjacent-page snapshots,
First/Last jumps, cursor memory, lazy provider and addon pages, background
prefetch, cache invalidation, native table rendering, and native addon-file
selection. It does not contact providers or access a real terminal.

Tests must use temporary `ELO_HOME` and `.minecraft` roots, remain offline, and
clean only their own temporary data.

```bash
bash -n install.sh elo.sh lib/*.sh tests/*.sh
./tests/test_elo.sh
./tests/test_provider.sh
./tests/test_addon_cache.sh
./tests/test_mrpack.sh
./tests/test_install.sh
./tests/test_interactive.sh
```
