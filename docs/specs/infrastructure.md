# Infrastructure

What Elo uses outside of this repository, and what runs by itself.

## Branches and tags

| Name | What it does |
| --- | --- |
| `develop` | gathers the work. Nothing in it reaches the users |
| `main` | what is public. Netlify publishes `site/` after each merge, with or without a version |
| `gifts` | the encrypted gifts, always with a single commit. `elo-gift` writes it. Never merge it or delete it; see [gifts](gifts.md) |
| `v*` | a version. The tag builds the files of the release |

## Services

| Service | Use |
| --- | --- |
| [GitHub Releases](https://github.com/3nderXP/elo/releases) | the files that `install.sh`, `install.ps1`, and `elo update` download |
| winget | the catalog of programs of Microsoft. Each release prepares the package, and [a person sends it](../skills/release.md#winget). It was not sent yet |
| Netlify | publishes <https://elomc.netlify.app/>. Its settings are in its own panel, and the repository has no file for it. A pull request into `main` gets a preview at `deploy-preview-<number>--elomc.netlify.app` |
| `elo-cli.netlify.app` | the old address. It only redirects to the new one, and stays, because people still have links to it |
| PostHog | counts the visits of the site, as [telemetry](website.md#telemetry) says. The project also has other sites, so filter by the domain |
| Google Search Console | how people find the site. The sitemap was sent on 2026-12-27 |
| Discord | a channel hears of each stable version. The address of its webhook works as a password, so it is only in the secret `DISCORD_RELEASES_WEBHOOK` of the repository. The name and the picture of the sender are set in Discord |
| Modrinth and Feed The Beast | the catalogs that the program asks; see [providers](providers.md) |

The program talks only to GitHub and to the catalogs. It has no server of its own, no account, and no
telemetry.

## Workflows

| File | When | What |
| --- | --- | --- |
| `ci.yml` | each pull request, and each push to `develop` and `main` | the Go checks on Linux and Windows, and on macOS only after a merge; the shell suites on Linux and macOS, and `test_install.ps1` on Windows, in both versions of PowerShell. Windows takes about ten minutes, and the others about one |
| `labels.yml` | an issue or a pull request opens or changes | labels, from the answers of the form and from the files that changed |
| `contributors.yml` | each push to `develop`, and every hour | writes who helps into [the wall of the site and the program](website.md#wall-of-contributors), and opens a pull request when somebody is new |
| `og-banner.yml` | a stable version is published, or the template of the banner changes in `develop` | writes the version and the banner into the site, and opens a pull request |
| `discord.yml` | a stable version is published, or by hand with the tag of one | tells Discord about it, with the introduction of the notes and the name of each thing that changed |
| `release.yml` | a tag `v*` | builds the files, and leaves them in a draft of the release, and the package for winget in the page of the run |

## Signature on Windows

The program has no signature. What that means, checked on 2026-12-30:

- **The command of the installation shows no warning of SmartScreen**, because only browsers and programs of
  mail mark a file as coming from the internet. Who downloads the `.zip` by hand sees one, and goes on with
  **More info** and **Run anyway**.
- **The question about an administrator says that the publisher is unknown**, every time that Elo opens from the
  Start menu. Somebody saw it in the first test on a real Windows. A signature puts a name there at once, but the
  question stays, because of [the links](linking.md#on-windows).
- **Smart App Control**, when it is on, blocks a program that has no signature and that Microsoft does not know
  yet. It has no exception for one program.

| Way to sign | What it needs |
| --- | --- |
| [SignPath Foundation](https://signpath.org/terms) | free for open source. The publisher on the screen is SignPath Foundation. It asks for two-factor authentication, a person who approves each release, the name and the version in the program, and a page with the policy of signatures |
| [Azure Artifact Signing](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart) | paid. For a person, only in the United States and Canada; for a company, in some countries |

The recommendation is SignPath Foundation, after the first version for Windows. Asking for it is up to who
maintains Elo, because it is an agreement in the name of a person.

## Protection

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
