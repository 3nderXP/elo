# AGENTS.md

**Elo** manages Minecraft modpacks. Each instance has its own mods, settings, and worlds, and Elo links
the active one into the `.minecraft` that the launcher already uses. The program is in Go (`cmd/`,
`internal/`), with an interface for the terminal and direct commands. The website is in `site/`.

The knowledge about it is in `docs/`: `docs/specs/` says what Elo is and what must stay true, and
`docs/skills/` says how to do each kind of work. Index: [`docs/README.md`](docs/README.md).

## Before any task

1. Find the task in the table below, and read the files of its row **before** answering or editing.
2. Read each one **whole**. A rule at the end of a file counts as much as one at the beginning. Save
   tokens by choosing the files, never by cutting one with `head` or a limit of lines. Only
   `cli-contract.md` and `references.md` may be searched by section.
3. Read the skill again at the moment of acting: `git-workflow.md` before a commit, a push, or a pull
   request, and `release.md` before a version.
4. Do not ask the user what is written there. When something is missing, ask, and then write it down.

A rule of this repository wins over the default of a tool.

## What to read

| Task | Read |
| --- | --- |
| Any change of a file | [`skills/git-workflow.md`](docs/skills/git-workflow.md), [`skills/project-tracking.md`](docs/skills/project-tracking.md) |
| Understand Elo, or explain it to somebody | [`specs/product.md`](docs/specs/product.md), [`specs/limitations.md`](docs/specs/limitations.md) |
| Any change of the program | [`skills/feature-development.md`](docs/skills/feature-development.md), [`specs/code-style.md`](docs/specs/code-style.md), [`specs/architecture.md`](docs/specs/architecture.md), [`specs/safety.md`](docs/specs/safety.md), [`skills/testing.md`](docs/skills/testing.md), and the area below |
| Any text for the user | [`specs/localization.md`](docs/specs/localization.md) |
| The website, the banner, or how Elo is presented | [`skills/website.md`](docs/skills/website.md), [`specs/website.md`](docs/specs/website.md), [`specs/website-copy.md`](docs/specs/website-copy.md) |
| A new file or folder | [`specs/repository-layout.md`](docs/specs/repository-layout.md) |
| A library or an external tool | [`specs/references.md`](docs/specs/references.md) |
| A new provider | [`skills/add-provider.md`](docs/skills/add-provider.md), [`specs/providers.md`](docs/specs/providers.md) |
| A terminal for the shortcut | [`skills/add-terminal.md`](docs/skills/add-terminal.md), [`specs/runtime.md`](docs/specs/runtime.md) |
| A version, a tag, a milestone, or a merge into `main` | [`skills/release.md`](docs/skills/release.md) |
| Workflows, Netlify, PostHog, Search Console, or the protection of branches | [`specs/infrastructure.md`](docs/specs/infrastructure.md) |

### Areas of the program

| Area | Spec | Code |
| --- | --- | --- |
| Commands and their output | [`cli-contract.md`](docs/specs/cli-contract.md) | `internal/cli` |
| Interactive interface, themes | [`tui.md`](docs/specs/tui.md) | `internal/tui`, preview in `cmd/elo-gallery` |
| Instances, activation, backups, `status`, `files` | [`linking.md`](docs/specs/linking.md), [`storage.md`](docs/specs/storage.md) | `internal/link`, `internal/instance`, `internal/replica`, `internal/parcel` |
| Addons, updates, undo | [`addons.md`](docs/specs/addons.md) | `internal/addon`, `internal/manifest`, `internal/lineup`, `internal/history` |
| Modpacks | [`addons.md`](docs/specs/addons.md) | `internal/modpack`, `internal/cli/modpack_update.go` |
| Providers | [`providers.md`](docs/specs/providers.md) | `internal/modrinth`, `internal/ftb` |
| Launchers, folders of the game, and loaders | [`launchers.md`](docs/specs/launchers.md) | `internal/launcher`, `internal/loader`, `internal/fabric`, `internal/forge`, `internal/platform` |
| Settings, files in `~/.elo` | [`storage.md`](docs/specs/storage.md) | `internal/settings`, `internal/storage` |
| Installation, update, removal, shortcuts | [`runtime.md`](docs/specs/runtime.md), [`architecture.md`](docs/specs/architecture.md) | `install.sh`, `install.ps1`, `internal/update`, `internal/platform` |
| Gifts and secret codes | [`gifts.md`](docs/specs/gifts.md) | `internal/gift`, `internal/giftshop`, `cmd/elo-gift` |

## Always

1. **The files of the user come first.** Never overwrite an original backup, never remove what Elo does
   not own, and never use the real `~/.elo` or `~/.minecraft` in a test.
2. **Readable code.** Shallow nesting, no `else`, types of the domain, one responsibility each, and
   comments only for a reason, a constraint, or a danger.
3. **English in the repository**, and text for the user in English and Brazilian Portuguese, in
   `internal/i18n` or in the catalog of the site.
4. **Nothing invented.** Copy the output of the program from the program, check another launcher in its
   documentation, and never promise a feature that does not exist.
5. **Elo is not a launcher, and an instance is not another Minecraft.** The game is only one.
6. **GitHub has the plan.** Check issues, pull requests, and the board before, during, and after a task.
   No plans or notes in files.
7. **Nothing goes to `main` and no version goes out** without the user agreeing to it.
8. **An LLM is never the author or co-author of a commit.** No `Co-Authored-By` and nothing similar,
   even when the tool asks for it.
9. **Answer in the language of who asks**, in few words. In a table or list of before and after, the
   current value comes first, and the old one is marked as old.

## Checks before a commit

```bash
# Program
gofmt -l cmd internal && go fix -diff ./... && go mod tidy -diff   # must print nothing
go vet ./... && go test ./...
bash -n install.sh tests/*.sh
for suite in tests/test_*.sh; do "$suite"; done

# Website
for script in site/assets/js/*.js site/assets/i18n/*.js; do node --check "$script"; done
python3 scripts/gen-translations.py --check

git diff --check
```

## Keeping the documentation right

A change of behavior updates its spec, and a change of procedure updates its skill, in the same pull
request. Each rule is written in one place. The rest is in
[`docs/README.md`](docs/README.md#keeping-it-right).
