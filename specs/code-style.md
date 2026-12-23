# Code style

These rules apply to every person and every LLM that writes code here. Code is
read far more than it is written: a newcomer should understand a function
without help. When a rule makes a piece of code harder to read, readability wins
and the pull request says why.

## Comments

Names and structure explain *what* the code does. A comment explains only what
the code cannot: a reason, a constraint, a workaround, or a danger.

```go
// Bad: repeats the name.
// saveState saves the state.
func saveState(state State) error

// Good: explains a decision that looks wrong without it.
// The backup is recorded before the move, so an interrupted run can be undone.
```

- Do not comment to describe parameters, steps, or sections of a function. Rename
  or extract instead.
- Each Go package has one short package comment. Exported names are documented
  only when the name and signature leave a question open.
- Do not leave commented-out code, or a `TODO` without an issue number.

## SOLID

- **Single responsibility:** a package, type, or function has one reason to
  change. If describing it needs "and", split it.
- **Open/closed:** new providers, terminals, and link methods are new types or
  data entries. They do not add another `switch` across the program.
- **Liskov substitution:** every implementation of an interface passes the same
  tests.
- **Interface segregation:** interfaces are small and declared by the package that
  uses them, not by the one that implements them.
- **Dependency inversion:** the core receives its network, clock, and system
  access from `cmd/elo`. It does not create them or read global state.

Create an interface when there are two implementations or a test needs to replace
a real system. Do not create one for a possible future.

## Object calisthenics

Follow these directly:

1. One level of indentation inside a function. Two is the limit; then extract.
2. No `else`. Return early.
3. Give domain values their own type: `InstanceName`, not `string`.
4. A collection with rules is its own type with its own methods.
5. Talk to direct collaborators only: avoid `a.B().C().D()`.
6. Do not abbreviate names. Common Go short names (`err`, `ctx`, `i`) are fine.
7. Tell an object what to do instead of reading its data to decide for it.

Treat size as a warning, not a limit: review a function over 30 lines, a file over
200, or a type with more than five fields. The original rule of two fields per
type does not fit Go data structures.

## Modern and efficient

Use the current idioms of each language, within the versions the project supports.
Check the official documentation, listed in [references](references.md), instead of
relying on memory.

- **Go:** the version in `go.mod`. Prefer the standard library (`slices`, `maps`,
  `errors.AsType`, `os.Root`, `log/slog`). Wrap errors with `%w`. Pass
  `context.Context` to anything that waits. `go fix -diff ./...` must be empty.
- **Bash:** strict mode, quoted expansions, arrays for arguments, and Bash 3.2
  compatibility because of macOS.
- **JavaScript (site):** plain modern browser JavaScript, no build step.
- **CSS (site):** custom properties, grid, and logical properties before scripts.
- **Python (scripts):** `pathlib`, f-strings, and type hints.

Choose a good algorithm first: avoid repeated disk reads, hashing, and requests.
Optimize further only with a measurement, and keep the benchmark.

## Tests

Test behavior through the public surface of a package, not its internals. A test
name states the expected behavior. Use table tests when only the data changes.
