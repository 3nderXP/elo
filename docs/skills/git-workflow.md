# Git and GitHub

Read before changing any file, and again before each commit, push, pull request, merge, or deletion
of a branch. Versions and tags are in [releases](release.md), issues and the board in
[project tracking](project-tracking.md), and what each branch publishes in
[infrastructure](../specs/infrastructure.md).

The repository is `3nderXP/elo`, the remote is `origin`, and work starts from `develop`, never from
`main`.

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
- Before a pull request, read the whole difference against `origin/develop`.
- Never say that a check passed without having seen its result.
- The text of branches, commits, pull requests, tags, and releases is in English.
- Do not suggest a version or write release notes after an ordinary push. Do it when the user decides
  to release.

## Branches

```text
feat/* fix/* docs/* chore/* ── squash ──> develop ── merge commit ──> main
                                                      ├─ with a tag: a version of the program
                                                      └─ without a tag: only the site
```

- The name says what the work is, as in `feat/ftb-modpacks`. The bots use `chore/contributors` and
  `chore/og-banner`, so do not use these two.
- `release/vX.Y.Z` is optional, to stabilize a version.
- `hotfix/*` starts from `origin/main` and goes into `main` as a PATCH, and then also into `develop`.
- Only `main`, and `develop` for a release candidate, receive tags.

## Before changing files

```bash
git status -sb
git fetch --prune origin
git switch develop
git pull --ff-only origin develop
git switch -c feat/<name>
```

Every LLM does this at the start of a task, and checks that the pull worked. Stop, show what there is,
and ask the user, instead of stashing, rebasing, merging, or discarding work, when:

- the tree has changes that are not of the task;
- `develop` has diverged, or cannot be updated with a fast forward;
- the current branch is not `develop`. The only exception is the branch of the day, which continues
  until its pull request;
- the work needs another base, as a hotfix does.

The user may have the site open from this tree, with a server that reloads the page. Leave the branch
of the work checked out, and do not start another server.

## Commits

- [Conventional Commits](https://www.conventionalcommits.org), one for each subject. The scope is the
  part that changed: `tui`, `cli`, `site`, `installer`, `instances`, `addon`, `modpack`, `link`,
  `update`, `i18n`, or `readme`. Without one, the change is about all of Elo.
- `feat` and `fix` are for what the user of the program or of the site notices, because they decide
  [the number of the version](release.md#versioning). The rest is `docs`, `test`, `ci`, or `chore`.
- The [checks](testing.md) and `git diff --check` pass before each commit.
- The body says why, when the title is not enough, and names the issue: `Part of #N`.

### Authorship

Never add an LLM as author or co-author: no `Co-Authored-By: Claude`, and no other line with the same
meaning. The author is the person who develops, always. This wins over the default of any tool.

GitHub writes the messages of every commit of the branch into the squash commit, so one such line in
any of them would reach `develop`.

## Pull requests

Gather the work of the day in one branch, with one commit for each subject. Validate it
locally, and open a single pull request when the whole set is stable. Every pull request costs
minutes of checks, so a small change never gets its own, except an urgent fix.

```bash
git push -u origin feat/<name>
gh pr create --base develop --assignee 3nderXP --title "<type>(<scope>): <what changes>" \
  --label enhancement --label area:tui --body-file <file>
gh pr checks <number>
gh pr merge <number> --squash --match-head-commit <commit>
```

Each pull request has:

- a Conventional Commits title, which becomes the squash commit;
- the sections of `.github/pull_request_template.md`, without the empty ones;
- an assignee, a label for the type (`enhancement`, `bug`, or `documentation`), the `area:` labels, and
  the milestone of its issue;
- `Closes #N` for each issue it finishes, and `Part of #N` for the others.

While the checks run, go on with other work instead of waiting for them. Merge into `develop` as soon
as Linux and Windows pass. A merge into `main` uses `--merge` instead of `--squash`, and needs a yes
from the user: it publishes the site.

A pull request that a bot opened starts no checks. Close it and open it again, and they run.

## Cleaning up merged branches

A temporary branch lives only until its pull request is merged. Delete it then,
both on the remote and locally, so no leftovers pile up. `main` and `develop`
are permanent and MUST NOT be deleted.

Before deleting, confirm that the pull request state is `MERGED` and that its
head commit equals the local and remote branch tips. A different tip means
commits that were never merged: stop and ask instead of deleting.

```bash
gh pr view <number> --json state,headRefOid
git fetch origin
git rev-parse <branch> origin/<branch>

git switch develop
git pull --ff-only origin develop
git push origin --delete <branch>
git branch -D <branch>
git fetch --prune origin
```

`-D` is required because a squash merge creates a new commit, so `git branch -d`
reports the branch as unmerged. That is why the check above comes first. A branch
whose pull request is open, or closed without merging, stays until the user
decides.
