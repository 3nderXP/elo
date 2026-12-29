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
| [GitHub Releases](https://github.com/3nderXP/elo/releases) | the files that `install.sh` and `elo update` download |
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
| `ci.yml` | each pull request, and each push to `develop` and `main` | the Go checks on Linux and Windows, and on macOS only after a merge; the shell suites on Linux and macOS. Windows takes about ten minutes, and the others about one |
| `labels.yml` | an issue or a pull request opens or changes | labels, from the answers of the form and from the files that changed |
| `contributors.yml` | every Monday | writes the wall of the site, and opens a pull request when somebody is new |
| `og-banner.yml` | a stable version is published, or the template of the banner changes in `develop` | writes the version and the banner into the site, and opens a pull request |
| `discord.yml` | a stable version is published, or by hand with the tag of one | tells Discord about it, with the introduction of the notes and the name of each thing that changed |
| `release.yml` | a tag `v*` | builds the files, and leaves them in a draft of the release |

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
