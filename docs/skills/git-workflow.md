# Git and GitHub

Read before changing any file, and again before each commit, push, pull request, merge, or deletion
of a branch. Versions and tags are in [releases](release.md), and issues and the board in
[project tracking](project-tracking.md).

## Rules

- Commit, push, open a pull request, tag, or release only when the user asks. When the user has asked
  you to handle pull requests, open them directly, follow their checks, and update the issue and the
  board. Do not write the description to a file for the user to paste.
- Preserve changes that are not yours. Stage only the files of the task, and look at the whole tree
  and at what is staged before each commit.
- Never use a destructive reset or cleanup without authorization, and never delete branches, tags, or
  untracked files merely to clean up.
- Prefer revert for shared changes. Do not rewrite shared history. Force push needs an explicit
  authorization, and then uses `--force-with-lease`.
- Confirm the remote, the branch, and the upstream before publishing. Do not assume that the remote is
  named `origin`.
- Before a pull request, read the whole difference against its base.
- Never say that a check passed without having seen its result.
- The text of branches, commits, pull requests, tags, and releases is in English.
- Do not suggest a version or write release notes after an ordinary push. Do it when the user decides
  to release.

## Branch model

```text
feature/* ─┐
fix/* ─────┴─ squash merge ─> develop
                                  └─ release PR ─> main ─> tag ─> Release
                                  └─ site-only PR ─> main   (no tag, no release)
```

- `main` contains releasable versions, exists authoritatively on GitHub, and
  accepts release PRs through normal merge commits.
- `main` may also carry site-only merges with no tag, as
  [what counts as a release](release.md#what-counts-as-a-release) describes.
- `develop` is the integration branch and accepts feature/fix PRs through
  squash merge.
- `feature/*` and `fix/*` branch from `origin/develop`.
- optional `release/vX.Y.Z` branches stabilize releases.
- `hotfix/*` branches from `origin/main`, targets `main`, receives a PATCH
  release, and must be reapplied to `develop`.

Temporary branches must not receive version tags.

## Before changing files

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

## Commits

- [Conventional Commits](https://www.conventionalcommits.org), one for each subject.
- The checks of [testing](testing.md) and `git diff --check` pass before each commit.
- The body says why, when the title is not enough, and names the issue: `Part of #N`.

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

## GitHub protection

- `develop`: require PR, the `Go (ubuntu-latest)` and `Go (windows-latest)` checks, conversation
  resolution, squash merge; block force push and deletion. Administrators can bypass it, so check the
  result of both before a merge.
- `main`: require PR, checks, conversation resolution, merge commit; block
  direct push, force push, and deletion.
- `v*`: block updates and deletion while allowing authorized release creation.
- Actions policies (Settings, Actions, Policies) say which events may start each workflow. GitHub
  blocks `pull_request_target` in public repositories by default, because it runs with
  permission to write for pull requests of anybody:
  - `Labels of issues and pull requests` allows `issues` and `pull_request_target`, only for
    `.github/workflows/labels.yml`. That workflow MUST NOT check out, download, or run anything
    of the pull request.
  - `Every other workflow` allows `pull_request`, `push`, `release`, `schedule`, and
    `workflow_dispatch`. A workflow with another event ends as `startup_failure` until the policy
    has it. Never add `pull_request_target` there.
- A workflow gives each job only the permissions that it needs.

Do not require linear history on `main` because release merge commits are
intentional.

GitHub starts no checks for a pull request that a workflow opened, such as the one of the link preview
banner. Close it and open it again, and they run.
