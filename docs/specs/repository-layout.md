# Repository layout

```text
elo/
├── cmd/elo/            Go entry point
├── cmd/elo-gallery/    the interface over sample instances, for developers
├── cmd/elo-gift/       gives exclusive themes, for the author of Elo
├── internal/           Go packages, listed in architecture.md
├── go.mod, go.sum
├── .goreleaser.yaml    files of each release
├── install.sh          installer of Linux and macOS
├── install.ps1         installer of Windows
├── tests/              suites of shell and PowerShell that test the executable
├── assets/branding/    brand artwork
├── site/               website
├── scripts/            website build tools and checks of release files
├── docs/specs/         what Elo is, and what must stay true
├── docs/skills/        how to do each kind of work
├── .github/            workflows, forms of the issues, labels
├── AGENTS.md           starting point for LLMs
└── README.md           user documentation
```

Go tests sit next to the code they test, as `<name>_test.go`.

New program code belongs in `internal/`, brand artwork in `assets/branding/`, the
static project website in `site/`, and documentation in `docs/`, as its
[index](../README.md) says. How to use Elo is in the README. `scripts/` has only tools for who develops,
never a part of the installed program. Runtime data must never be created in the repository.

`site/` is the Netlify publishing root. It MUST stay plain HTML, CSS, and
vanilla JavaScript with no build step and no bundler. Its only external runtime dependency is
PostHog, which counts visits without cookies, profiles, or recordings, loads after the page, and
MUST NOT be needed by anything on it. The only other exception is the player of YouTube, which comes after a click
in [the button of the video](website.md#video), and never before. The program itself MUST NOT send telemetry. The site MUST
resolve every asset through relative
paths, because Netlify serves nothing above the selected root, so brand
artwork used by the website is copied into `site/assets/img/`. The website terminal
palette MUST stay aligned with the interactive theme colors in
`internal/tui/theme`, and its ASCII wordmark MUST be the byte-exact content of
`assets/branding/elo.asc`.

New packages require one responsibility, tests, and an architecture update.
Generated artifacts must use specific
`.gitignore` rules.

Plans live in GitHub issues, not in the repository. See
[project tracking](../skills/project-tracking.md).
