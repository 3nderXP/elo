# GitHub workflow

Confirm remote, branch, and upstream before publishing. Do not assume the
remote is named `origin`. Do not mutate remote resources without authorization.

Before a PR, verify scope, tests, diff against base, and actionable release
risks. Never claim checks passed without verification.

A Git tag identifies a commit; a GitHub Release adds notes and assets. For Elo,
the tag is created on GitHub after the release PR reaches `main`, and a workflow leaves
the draft of the release. Verify the exact target commit.

## After every push

When the user has asked you to handle pull requests, open it directly with the
format in `specs/release-management.md`, follow its checks, and update the issue and
the board. Do not write the description to a file for the user to paste.

Do not suggest a version or draft release notes after an ordinary push. Do it when
the user decides to release, following [Versioning and releases](releases.md).
