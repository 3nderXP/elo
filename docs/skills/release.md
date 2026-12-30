# Releases

Read before any talk about a version, a tag, a milestone number, or a merge into `main`. Branches and
pull requests are in [Git and GitHub](git-workflow.md).

- Show [the proposal](#before-asking-to-release) and wait for a yes before a merge into `main` or a tag.
- Tag only the merge in `main`, or a commit of `develop` for a pre-release. Never tag a feature,
  fix, or release branch.
- Never move, recreate, convert, or reuse a published tag. Correct a release with a new version.

## Versioning

Elo follows [Semantic Versioning 2.0.0](https://semver.org) to the letter. The number says what
changed for the user since the last published version, and nothing else decides it.

| Since the last published version there is | Raise | Example |
| --- | --- | --- |
| only fixes of something that worked wrong | PATCH | `v0.10.0` to `v0.10.1` |
| at least one new feature, with any number of fixes | MINOR, and PATCH returns to 0 | `v0.10.1` to `v0.11.0` |
| at least one change that breaks what worked | MAJOR, and the others return to 0 | `v1.4.2` to `v2.0.0` |

- **Count from the last published stable version**, not from the last milestone, pull request, or
  day.
- **The biggest change decides, and it counts once.** Three features and twenty fixes are one
  MINOR.
- **Never skip a number.** The next version is always one step from the last published one. After
  `v0.8.0` comes `v0.8.1`, `v0.9.0`, or `v1.0.0`.
- **An improvement** of a text, of the speed, or of the look is a PATCH. It is a MINOR when the user
  can do something new, or when it changes much of the program.
- **A break** is a command, an option, an exit code, or a documented output that changes or
  disappears, or data in `~/.elo` that stops working without a migration.
- **During `0.x`**, SemVer allows any change, so a break raises MINOR, and the notes start with it,
  under "Breaking changes". `v1.0.0` promises that the contract is stable. Only the user decides
  when to make that promise.

This lists what counts:

```bash
git fetch --tags
last="$(git tag --list 'v*' --sort=-v:refname | grep -v -- - | head -1)"
git log --oneline "$last"..origin/develop -- cmd internal install.sh install.ps1 docs/specs/cli-contract.md
```

In the titles, `fix` points to PATCH, `feat` to MINOR, and `!` to a break. Read the changes too: a
pull request may have more than its title says.

## When to release

The work of each day gathers in `develop`. Finishing an issue, a pull request, a milestone, or a day
does not release anything. When the user decides to release, everything that was not published goes
out at once, as **one** version, either a pre-release or a stable one.

Never split work that is waiting into several versions, and never publish two versions in a row. The
only exception is a PATCH for a serious problem in what was just published.

### Milestones do not choose the number

A milestone is a plan, and the number in its name is a forecast. When the plan and SemVer disagree,
SemVer wins and GitHub changes to match it:

1. Move the issues that are done and not published to the milestone of the version that goes out.
2. Give that milestone the right number, and delete the ones that became empty.
3. Renumber the next milestones and the roadmap, so they continue from there.

An LLM MUST tell the user as soon as it sees such a difference, such as two finished milestones that
were never published. It must not wait for the release, and must not follow the milestones in
silence.

### Before asking to release

An LLM shows this to the user, in a few lines, and waits for a yes:

- the last published version;
- the fixes, features, and breaks since then;
- the number that results from them, and why;
- what changes in the milestones, if anything;
- pre-release or stable, with a recommendation;
- what was not tested.

The answer is about that version only. If something changes the number after it, ask again.

### Pre-release or stable

The user chooses. SemVer orders the pre-releases, and says nothing about what each name means. Here it is:

| Name | When |
| --- | --- |
| `alpha` | parts are missing. Elo did not need one yet |
| `beta` | complete, but nobody used a large feature by hand, so problems are expected |
| `rc` | it goes out as it is when nothing appears. For a change in the installer, the update, or the data in `~/.elo` that somebody already tried |

In any other case, recommend a stable version.

A pre-release has the number of the version that it prepares, and its own number starts at 1:
`v0.14.0-beta.1`, `v0.14.0-beta.2`, `v0.14.0-rc.1`, and then `v0.14.0`. No step is mandatory. Fixes found on
the way only raise the last number.

## What counts as a release

A release versions the CLI, and the CLI is defined by `docs/specs/cli-contract.md`:
its commands, flags, output, exit codes and on-disk layout. The tag is the
release. A merge is not.

- A PR touching `cmd/`, `internal/`, `install.sh`, `install.ps1`, or
  `docs/specs/cli-contract.md` changes the program, so it counts for the number of the
  next version. It does not release anything by itself.
- A PR touching only `site/`, `assets/branding/`, `scripts/inject-*.py`, `scripts/gen-*.py`,
  `AGENTS.md`, the README, or `docs/` without the CLI contract changes no part of the
  installed program. Merge it to `main` with **no release and no tag**. Bumping
  the version for it misleads every installer about what changed, because no
  user of the CLI receives a feature or a fix.
- `internal/tui/contributors.go` alone, which a script writes with the wall of the site, is not a release either.
- The landing page is a separate published artifact with its own cadence. It
  deploys on every merge and versions itself from the CLI's latest release, not
  from its own commits.

Because site-only commits reach `main` without a tag, `main` legitimately runs
ahead of the highest tag. "What is released" is therefore the highest stable
version tag:

```bash
git tag --list 'v*' --sort=-v:refname | grep -v -- - | head -1
```

Never use `git describe` for this. It resolves the nearest tag reachable from
`HEAD`, not the highest version, so a branch that trails the newest tag reports
an older release — the version shown to users and the version recorded in
`site/index.html` must come from the tag list.

## Release flow

1. Confirm `develop` is releasable, and that the user agreed to [the proposal](#before-asking-to-release).
   `python3 scripts/gen-contributors.py --check` says if somebody who helped is missing. When it does, run the
   script and `python3 scripts/gen-translations.py`, or `gh workflow run contributors.yml`, and merge the result
   first, because the tag keeps the people that it has. This is also for a pre-release.
2. Take the number from [Versioning](#versioning), and make the milestones match it.
3. Open a pull request from `develop` into `main`, named `Release vX.Y.Z`.
4. Run all required checks.
5. Use a normal merge commit.
6. Create the tag, e.g. `v0.7.0`, against the exact release commit on `main`:

   ```bash
   gh api repos/3nderXP/elo/git/refs -f ref=refs/tags/v0.7.0 -f sha=<commit>
   ```

7. Wait for the `Release files` workflow. It leaves a draft release with one archive
   for each system and architecture and their `checksums.txt`.
8. In the draft, use the version as the title, write English release notes, and
   publish. Tags such as `v0.7.0-rc.1` are already marked as pre-release. A stable version is
   announced in Discord at once, with the introduction and the items of `## Breaking changes`,
   `## New`, `## Changed`, and `## Fixed`, so use these titles and start each item with its name
   in bold.

A draft is invisible to `elo update`, so nobody receives a release without its files.

The notes cover everything since the last published version.

A pre-release, such as `v0.14.0-beta.1`, is tagged on `develop` and skips steps 3 to 5, so
that `main` and the site change only with a stable version. Elo offers it only to who turned on **Test
versions of Elo** in **Settings, System**, which exists since v0.14.0-beta.2. Its notes start by saying that it
is for testing and how to receive it there, give the exact command of each system, how to go back, and what
nobody tried yet.

A merge into `main` also publishes the site, with everything that waits in `develop`. Say so in the
proposal.

Do not create tags locally. Do not tag a stable version before its release PR is merged.
Published tags are immutable; corrections require a new version.

## Release steps after tagging

The website names the CLI release it documents, so it is one release behind by
construction. After the tag exists, write that version into the page:

```bash
python3 scripts/inject-version.py
./scripts/og-banner.sh
python3 scripts/gen-translations.py
```

The `og-banner.yml` workflow does all of it for stable releases and opens the pull
request; run them by hand only when it did not.

Commit the result as a site-only merge, with no new tag. Running the script
before tagging publishes a version that does not exist yet.

## Release validation

```bash
bash -n install.sh tests/*.sh
go vet ./... && go test ./...
for suite in tests/test_*.sh; do "$suite"; done
```

Review the changes since the previous tag, check that the documentation is in English,
and confirm that the tag does not exist.

Before tagging, confirm the release is a CLI release: if the diff against the
previous tag is limited to `site/`, `assets/branding/`, `scripts/inject-*.py`,
`internal/tui/contributors.go`, `AGENTS.md` and documentation, close the release draft and delete the tag
instead of publishing a version the CLI did not earn.

### Release files

[GoReleaser](https://goreleaser.com) builds them from `.goreleaser.yaml`. The names of
the archives have no version, because the installer builds them. `install.sh` and `install.ps1` go along,
because the site and the README download them from the newest release. Test a change without
a tag:

```bash
goreleaser release --clean --snapshot
./scripts/check-release-files.sh
```

Pull requests that touch this configuration run the same two commands.

### winget

The run of `Release files` for a tag keeps the package in its page, as the artifact `winget`. Sending it is an
act in the name of who maintains Elo, so an LLM never does it. After a stable version is published, on a
Windows:

1. Download the artifact, and run `winget validate <folder with the three files>`.
2. Test it: `winget settings --enable LocalManifestFiles` as an administrator, and then
   `winget install --manifest <folder>`.
3. Send the folder `manifests/3/3nderXP/Elo/<version>` in a pull request to
   [`microsoft/winget-pkgs`](https://github.com/microsoft/winget-pkgs), as
   [its guide](https://learn.microsoft.com/en-us/windows/package-manager/package/repository) says.

This package only brings the command `elo`. It has no shortcut, and `winget upgrade` updates it instead of
`elo update`. The README mentions it only after Microsoft accepts it.

## Reproducible installation

```bash
curl -fsSL \
  https://raw.githubusercontent.com/3nderXP/elo/v0.11.0/install.sh |
  bash -s -- --ref v0.11.0
```
