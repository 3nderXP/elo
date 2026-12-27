# Repository layout

```text
elo/
├── cmd/elo/            Go entry point
├── cmd/elo-gallery/    preview of the interface, for developers
├── cmd/elo-gift/       gives exclusive themes, for the author of Elo
├── internal/           Go packages, listed in architecture.md
├── go.mod, go.sum
├── .goreleaser.yaml    files of each release
├── install.sh          installer
├── tests/              shell suites that test the executable
├── assets/branding/    brand artwork
├── site/               website
├── scripts/            website build tools and checks of release files
├── specs/              normative contracts
├── skills/             LLM knowledge
├── .github/workflows/  automation
├── AGENTS.md           starting point for LLMs
└── README.md           user documentation
```

Go tests sit next to the code they test, as `<name>_test.go`.

New program code belongs in `internal/`, brand artwork in `assets/branding/`, the
static project website in `site/`, LLM knowledge in valid skill folders,
normative contracts in `specs/`, and human documentation in README. Runtime data must never be created in the repository.

`site/` is the Netlify publishing root. It MUST stay plain HTML, CSS, and
vanilla JavaScript with no build step and no bundler. Its only external runtime dependency is
PostHog, which counts visits without cookies, profiles, or recordings, loads after the page, and
MUST NOT be needed by anything on it. The program itself MUST NOT send telemetry. The site MUST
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
[project tracking](project-tracking.md).
