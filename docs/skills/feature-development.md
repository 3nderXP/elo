# Changing the program

Read before any change in `cmd/`, `internal/`, `install.sh`, or `tests/`.

## Before editing

- [ ] Prepare the branch as [Git and GitHub](git-workflow.md#before-changing-files) says, and look for
  the issue as [project tracking](project-tracking.md#before-starting) says.
- [ ] Read [code style](../specs/code-style.md), [architecture](../specs/architecture.md), and
  [safety](../specs/safety.md), and the spec of the area, from the table in `AGENTS.md`.
- [ ] Read the code that exists before creating an abstraction, and find the package that owns the
  responsibility. Each responsibility has one.
- [ ] Know what the change does to backups, to the state, and to who owns each link.

## Changing

- [ ] Make the smallest change that fits the architecture.
- [ ] The data of the user comes first: the default can be undone, and nothing unknown is removed
  without a confirmation.
- [ ] A path is not of Elo only because it is a link. Compare its target with the state.
- [ ] Validate every part of a path that comes from the user, from a file, or from the network.
- [ ] Read `.conf` files as data, never with `source` or `eval`.
- [ ] The core returns data and errors. Only `cli` and `tui` print, ask, and choose words.
- [ ] Text for the user goes in `internal/i18n`, in every language, as
  [localization](../specs/localization.md) says. The terminal of the website is a copy of some of
  these texts, and a test compares them.
- [ ] Commands, options, exit codes, and files stay compatible with earlier versions, including the
  Bash ones up to v0.6: [CLI contract](../specs/cli-contract.md) and [storage](../specs/storage.md).
- [ ] A new dependency needs a decision in [architecture](../specs/architecture.md#dependencies), and
  its documentation in [references](../specs/references.md).

## Where each change goes

| To add | Change |
| --- | --- |
| A command | `internal/cli/<name>.go`, with a `new<Name>Command` that `root.go` or its group adds; its help in `CommandMessages`; a test with `newSession`; its line in the [CLI contract](../specs/cli-contract.md) and in the README. `unlock.go` and `unlock_test.go` are a small example |
| A message | a field in `internal/i18n/messages.go`, and its text in `english.go` and `brazilian_portuguese.go`. `TestEveryCatalogIsComplete` fails while one is missing |
| An action in the interface | an operation in a file of `internal/tui` that ends with `operations.go`, and what shows its answer; a test with `newUser`, which presses keys and reads the screen |
| A choice that is saved | its key and its default in `internal/settings/preferences.go`, its page in `internal/tui/preferences.go`, and its line in [storage](../specs/storage.md) |
| Something of the system | an interface in the package that needs it, its implementation in `internal/platform`, and the connection in `cmd/elo/main.go` |
| A launcher | an entry in `internal/platform/products.go`, its folder in `game_folders.go` when it has another one, and the tables of [launchers](../specs/launchers.md) |
| A terminal | [adding a terminal](add-terminal.md) |
| A theme | one file in `internal/tui/theme`, and its name in `All`; the rules are in [themes](../specs/tui.md#themes) |
| A catalog | [adding a provider](add-provider.md) |
| A key in a `.conf` file | a default for who does not have it, because older files stay. When the format changes, the older file is kept, as `addons.conf.before-v0.9.0` is |

## Checking

- [ ] A changed behavior has a test, and the checks and the suites of [testing](testing.md) pass.
- [ ] The change was used [by hand](testing.md#by-hand), in both languages when a screen changed.

## Done

The code, the tests, both languages, the spec of the area, and the README say the same, in one pull
request. A limit that stays is in [limitations](../specs/limitations.md), and work that was left out
is an issue.
