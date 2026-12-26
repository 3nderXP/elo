# Versioning and releases

`specs/release-management.md` has the rules. Read these sections before any release work:
"Versioning", "When to release", "What counts as a release", and "Release flow".

In short:

- The number comes from what changed since the last published version: only fixes are a PATCH, any
  feature is a MINOR, and a break is a MAJOR. It goes up one step, once, and never skips.
- Work gathers in `develop`, and goes out at once, as one version, when the user decides.
- A milestone is a plan. When its number disagrees with SemVer, tell the user and correct the
  milestone.
- Show the proposal and wait for a yes before a merge into `main` or a tag.
- Never tag feature, fix, or release branches. A stable tag points to the merge in `main`, and only a
  release candidate is tagged on `develop`.
- Published tags are immutable. Correct a release with a new version.

A `-rc.N` tag is a GitHub **pre-release**. A plain `vX.Y.Z` tag is marked **Latest**.

Install an exact version by fetching `install.sh` from its tag and passing the same tag through
`--ref`.
