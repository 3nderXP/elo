# GitFlow, versioning, and releases

## Branch model

```text
feature/* ─┐
fix/* ─────┴─ squash merge ─> develop
                                  └─ release PR ─> main ─> tag ─> Release
                                  └─ site-only PR ─> main   (no tag, no release)
```

- `main` contains releasable versions, exists authoritatively on GitHub, and
  accepts release PRs through normal merge commits.
- `main` may also carry site-only merges with no tag, as described under
  "What counts as a release".
- `develop` is the integration branch and accepts feature/fix PRs through
  squash merge.
- `feature/*` and `fix/*` branch from `origin/develop`.
- optional `release/vX.Y.Z` branches stabilize releases.
- `hotfix/*` branches from `origin/main`, targets `main`, receives a PATCH
  release, and must be reapplied to `develop`.

Temporary branches must not receive version tags.

## LLM task branches

Before modifying files or preparing a commit for a new task, every LLM MUST
inspect the current branch, working tree, upstream, and remotes. When it is
`develop`, the working tree must be clean and local `develop` must first be
updated from its configured upstream without merge commits:

```bash
git pull --ff-only <remote> develop
git switch -c <type>/<short-task-name> develop
```

`<remote>` is the remote tracked by local `develop`; do not assume its name.
Verify that the pull completed successfully before creating the task branch.
If the branch has diverged, has no valid upstream, contains local changes, or
cannot be updated, stop and request direction instead of stashing, rebasing,
merging, or discarding work automatically.

Use an appropriate prefix such as `feature/`, `fix/`, or `docs/`. If the
current branch is not `develop`, the LLM MUST ask the user what to do before
switching, pulling, rebasing, or editing, unless it is the branch of the day, which
continues until its pull request. It must not silently reuse any other branch or infer
permission to return to `develop`. Release and hotfix work that
needs a different base therefore requires explicit user direction before the
LLM changes repository state.

## Pull requests

Gather the work of the day in one branch, with one commit for each subject. Validate it
locally, and open a single pull request when the whole set is stable. Every pull request costs
minutes of checks, so a small change never gets its own, except an urgent fix.

While the checks run, go on with other work instead of waiting for them. Merge as soon as
they pass. Each pull request has:

- a Conventional Commits title, which becomes the squash commit;
- the sections of `.github/pull_request_template.md`, without the empty ones;
- an assignee, the type and `area:` labels, and the milestone of its issue;
- `Closes #N` for each issue it finishes, and `Part of #N` for the others.

[Project tracking](project-tracking.md) defines how issues and the board follow the
work.

## Cleaning up merged branches

A temporary branch lives only until its pull request is merged. Delete it then,
both on the remote and locally, so no leftovers pile up. `main` and `develop`
are permanent and MUST NOT be deleted.

Before deleting, confirm that the pull request state is `MERGED` and that its
head commit equals the local and remote branch tips. A different tip means
commits that were never merged: stop and ask instead of deleting.

```bash
gh pr view <number> --json state,headRefOid
git fetch <remote>
git rev-parse <branch> <remote>/<branch>

git switch develop
git pull --ff-only <remote> develop
git push <remote> --delete <branch>
git branch -D <branch>
git fetch --prune <remote>
```

`-D` is required because a squash merge creates a new commit, so `git branch -d`
reports the branch as unmerged. That is why the check above comes first. A branch
whose pull request is open, or closed without merging, stays until the user
decides.

## Versioning

Use `vMAJOR.MINOR.PATCH`. PATCH fixes compatibility, MINOR adds compatible
features, and MAJOR introduces incompatibility. Document breaking behavior
explicitly during `0.x`.

## What counts as a release

A release versions the CLI, and the CLI is defined by `specs/cli-contract.md`:
its commands, flags, output, exit codes and on-disk layout. The tag is the
release. A merge is not.

- A PR touching `cmd/`, `internal/`, `install.sh`, or
  `specs/cli-contract.md` changes the contract and therefore requires a SemVer
  release with a tag, as usual.
- A PR touching only `site/`, `assets/branding/`, `scripts/inject-*.py`,
  `AGENTS.md`, or documentation and non-contract specs changes no part of the
  installed program. Merge it to `main` with **no release and no tag**. Bumping
  the version for it misleads every installer about what changed, because no
  user of the CLI receives a feature or a fix.
- The landing page is a separate published artifact with its own cadence. It
  deploys on every merge and versions itself from the CLI's latest release, not
  from its own commits.

Because site-only commits reach `main` without a tag, `main` legitimately runs
ahead of the highest tag. "What is released" is therefore the highest version
tag:

```bash
git tag --list 'v*' --sort=-v:refname | head -1
```

Never use `git describe` for this. It resolves the nearest tag reachable from
`HEAD`, not the highest version, so a branch that trails the newest tag reports
an older release — the version shown to users and the version recorded in
`site/index.html` must come from the tag list.

## Release flow

1. Confirm `develop` is releasable.
2. Choose the SemVer version.
3. Open `develop → main`.
4. Run all required checks.
5. Use a normal merge commit.
6. Create the tag, e.g. `v0.7.0`, against the exact release commit on `main`:

   ```bash
   gh api repos/3nderXP/elo/git/refs -f ref=refs/tags/v0.7.0 -f sha=<commit>
   ```

7. Wait for the `Release files` workflow. It leaves a draft release with one archive
   for each system and architecture and their `checksums.txt`.
8. In the draft, use the version as the title, write English release notes, and
   publish. Tags such as `v0.7.0-rc.1` are already marked as pre-release.

A draft is invisible to `elo update`, so nobody receives a release without its files.

A release candidate, such as `v0.7.0-rc.1`, is tagged on `develop` and skips steps 3 to 5, so
that `main` and the site change only with a stable version. `elo update` offers it to nobody.

Publish one version at a time. When `develop` has the work of several versions that were never
published, release all of it as one, with the highest number that the changes need. Its notes cover
everything since the last published version, and the issues of the other milestones move to it.

Do not create tags locally. Do not tag a stable version before its release PR is merged.
Published tags are immutable; corrections require a new version.

## Release steps after tagging

The website names the CLI release it documents, so it is one release behind by
construction. After the tag exists, write that version into the page:

```bash
python3 scripts/inject-version.py
./scripts/og-banner.sh
```

The `og-banner.yml` workflow does both for stable releases and opens the pull
request; run them by hand only when it did not.

Commit the result as a site-only merge, with no new tag. Running the script
before tagging publishes a version that does not exist yet.

## GitHub protection

- `develop`: require PR, checks, conversation resolution, squash merge; block
  force push and deletion.
- `main`: require PR, checks, conversation resolution, merge commit; block
  direct push, force push, and deletion.
- `v*`: block updates and deletion while allowing authorized release creation.

Do not require linear history on `main` because release merge commits are
intentional.

## Release validation

```bash
bash -n install.sh tests/*.sh
go vet ./... && go test ./...
for suite in tests/test_*.sh; do "$suite"; done
```

Validate modified skills, review changes since the previous tag, verify English
documentation, and confirm the tag does not exist.

Before tagging, confirm the release is a CLI release: if the diff against the
previous tag is limited to `site/`, `assets/branding/`, `scripts/inject-*.py`,
`AGENTS.md` and documentation, close the release draft and delete the tag
instead of publishing a version the CLI did not earn.

### Release files

[GoReleaser](https://goreleaser.com) builds them from `.goreleaser.yaml`. The names of
the archives have no version, because the installer builds them. `install.sh` goes along,
because the site and the README download it from the newest release. Test a change without
a tag:

```bash
goreleaser release --clean --snapshot
./scripts/check-release-files.sh
```

Pull requests that touch this configuration run the same two commands.

## Reproducible installation

```bash
curl -fsSL \
  https://raw.githubusercontent.com/3nderXP/elo/v0.1.0/install.sh |
  bash -s -- --ref v0.1.0
```
