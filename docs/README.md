# Documentation of Elo

For who changes this repository, a person or an LLM. How to use Elo is in the
[README](../README.md), and which files to read for each task is in [AGENTS.md](../AGENTS.md).

## Specs

What Elo is, and what must stay true. **MUST**, **MUST NOT**, and **MAY** are requirements,
prohibitions, and options.

Everything:

- [Product](specs/product.md): what Elo is, what it is not, its words, and what is decided
- [Architecture](specs/architecture.md): packages, direction of the dependencies, installed files
- [Repository layout](specs/repository-layout.md): where each file goes
- [Code style](specs/code-style.md): comments, SOLID, object calisthenics, idioms
- [Safety](specs/safety.md): what may never happen to the files of the user
- [Localization](specs/localization.md): languages, and the words of the interface
- [Limitations](specs/limitations.md): what Elo does not do
- [Infrastructure](specs/infrastructure.md): branches, services, workflows, protection
- [References](specs/references.md): official documentation of every tool

The program:

- [CLI contract](specs/cli-contract.md): commands, options, output, exit codes
- [Interactive interface](specs/tui.md): windows, keys, themes, widgets
- [Storage](specs/storage.md): files in `~/.elo`
- [Symlinks and backups](specs/linking.md): activation, reset, and who owns each path
- [Addons and modpacks](specs/addons.md): installation, updates, undo
- [Providers](specs/providers.md): the catalogs that exist, and the rejected ones
- [Launchers](specs/launchers.md): how they are found, and the suggested ones
- [Gifts](specs/gifts.md): themes that a secret code opens
- [Runtime](specs/runtime.md): systems, environment variables, terminals, shortcuts

The website:

- [Website](specs/website.md): structure, design system, languages, search engines, telemetry
- [Text of the website](specs/website-copy.md): brief, voice, and the claims that are not true

## Skills

How to do each kind of work, without having to interpret the specs again.

- [Changing the program](skills/feature-development.md)
- [Testing](skills/testing.md): checks, suites, and trials by hand
- [Changing the website](skills/website.md), and publishing it
- [Adding a provider](skills/add-provider.md)
- [Adding a terminal](skills/add-terminal.md)
- [Git and GitHub](skills/git-workflow.md): branches, commits, pull requests
- [Project tracking](skills/project-tracking.md): issues, board, roadmap
- [Releases](skills/release.md): versions, tags, milestones

## Tasks

They are in the [issues](https://github.com/3nderXP/elo/issues) and in the
[board](https://github.com/users/3nderXP/projects/2), never in files of the repository.

## Keeping it right

- A change of behavior updates its spec, and a change of procedure updates its skill, in the same pull
  request.
- Each rule is written in one place, and the others link to it.
- What had to be explained twice in a conversation belongs here.
- A new file gets a line in this index, and in the table of [AGENTS.md](../AGENTS.md) when a task needs
  it.
- When the code and a document disagree, find out which one is right, and correct the other in the same
  task.
