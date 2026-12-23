# Development rules

- Before changing files, an LLM MUST inspect the current Git branch, working
  tree, upstream, and remotes. If the branch is `develop`, it MUST first require
  a clean working tree and update `develop` from its configured upstream with an
  explicit fast-forward-only pull. It MUST verify the pull succeeded, then
  create and switch to a new task branch with
  `git switch -c <type>/<task> develop`. A divergence, missing upstream, failed
  pull, or dirty tree MUST stop this automatic flow instead of being resolved
  implicitly. If the initial branch is not `develop`, the LLM MUST stop and ask
  the user how to proceed; it MUST NOT switch branches, pull, rebase, or choose a
  different base without that decision.
- User-data preservation takes priority.
- Default behavior must be reversible.
- Each responsibility has one owning module.
- Code follows [code style](code-style.md): SOLID, object calisthenics, current
  idioms, and comments only for what the code cannot say.
- A behavior change updates its tests and the affected spec or README in the same
  pull request.
- Configuration and state are data, never executable code.
- Runtime dependencies require an explicit architecture decision.
- New features are written in Go. The Bash program receives only critical fixes
  until v0.7.0 replaces it.
- The Go port keeps the commands in [CLI contract](cli-contract.md) and the files
  in [storage](storage.md) compatible with the Bash version.
- Tests must never access real user data.
- All tracked text must be English. The sole exception is a locale catalog
  under `site/assets/i18n/`, which is data keyed by the English source string
  rather than product copy. Authoritative product text stays English, and a
  catalog is not allowed to drift: every key must exist in the English source.

Before completion, run the checks in [testing](testing.md), skill validation
when applicable, and diff checks. Update specs for changed contracts and record
new limitations.
