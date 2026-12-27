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

## Checking

- [ ] A changed behavior has a test, as [testing](testing.md) says. No test reads the real `~/.elo` or
  `~/.minecraft`, and neither does a trial by hand:

  ```bash
  TEST_DIR="$(mktemp -d)"
  mkdir "$TEST_DIR/.minecraft"
  ELO_HOME="$TEST_DIR/elo" go run ./cmd/elo
  ```

- [ ] The checks and the suites of [testing](testing.md) pass.
- [ ] The interface was seen with `go run ./cmd/elo-gallery` or in the program, in both languages, when
  a screen changed.

## Done

The code, the tests, both languages, the spec of the area, and the README say the same, in one pull
request. A limit that stays is in [limitations](../specs/limitations.md), and work that was left out
is an issue.
