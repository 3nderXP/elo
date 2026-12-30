# References

Official documentation of what this project uses. Read the relevant page before
writing code against a tool, and again when updating it: APIs change, and memory,
human or model, is often about an older version.

## How to look something up

1. **Go modules:** `go doc` describes the exact version in `go.mod` and works
   offline. Start here.

   ```bash
   go doc charm.land/bubbletea/v2.View
   go doc -short charm.land/lipgloss/v2
   ```

2. **Raw files below:** plain text, easy for LLMs to read. They follow the newest
   code. To read the version in use, replace the branch with its tag, such as
   `main` with `v2.4.1`.
3. **Changes between versions:** the releases page of each repository.

A pull request that adds a tool or a module adds its link here. One that updates a
major version checks that the links still describe it.

## Interactive interface (Charm)

| Tool | Guide | Changes from v1 | API |
| --- | --- | --- | --- |
| Bubble Tea | [README](https://raw.githubusercontent.com/charmbracelet/bubbletea/main/README.md), [examples](https://raw.githubusercontent.com/charmbracelet/bubbletea/main/examples/README.md) | [upgrade guide](https://raw.githubusercontent.com/charmbracelet/bubbletea/main/UPGRADE_GUIDE_V2.md) | [pkg.go.dev](https://pkg.go.dev/charm.land/bubbletea/v2) |
| Lip Gloss | [README](https://raw.githubusercontent.com/charmbracelet/lipgloss/main/README.md) | [upgrade guide](https://raw.githubusercontent.com/charmbracelet/lipgloss/main/UPGRADE_GUIDE_V2.md) | [pkg.go.dev](https://pkg.go.dev/charm.land/lipgloss/v2) |
| Bubbles | [README](https://raw.githubusercontent.com/charmbracelet/bubbles/main/README.md) | [upgrade guide](https://raw.githubusercontent.com/charmbracelet/bubbles/main/UPGRADE_GUIDE_V2.md) | [pkg.go.dev](https://pkg.go.dev/charm.land/bubbles/v2) |
| Harmonica | [README](https://raw.githubusercontent.com/charmbracelet/harmonica/master/README.md) | | [pkg.go.dev](https://pkg.go.dev/github.com/charmbracelet/harmonica) |
| colorprofile | [README](https://raw.githubusercontent.com/charmbracelet/colorprofile/main/README.md) | | |
| VHS (screenshots) | [README](https://raw.githubusercontent.com/charmbracelet/vhs/main/README.md) | | |

Elo uses version 2 of these modules. Most examples on the internet are for version
1, which has other import paths and another `View`.

Also: [NO_COLOR](https://no-color.org/).

## Terminals

How each one opens a program, and hides its title bar where it can. The entries of [runtime](runtime.md#terminals-of-the-shortcut) follow them.

| Terminal | Documentation |
| --- | --- |
| Alacritty | [`alacritty(1)`](https://alacritty.org/cmd-alacritty.html) and [`window.decorations`](https://alacritty.org/config-alacritty.html) |
| foot | [`foot(1)`](https://codeberg.org/dnkl/foot/raw/branch/master/doc/foot.1.scd) and [`csd.preferred`](https://codeberg.org/dnkl/foot/raw/branch/master/doc/foot.ini.5.scd) |
| Ghostty | [configuration, `initial-command`, `-e`, and `window-decoration`](https://ghostty.org/docs/config/reference) |
| iTerm2 | [documentation](https://iterm2.com/documentation.html); its `Info.plist` declares that it runs programs |
| Kitty | [`kitty`](https://sw.kovidgoyal.net/kitty/invocation/) and [`hide_window_decorations`](https://sw.kovidgoyal.net/kitty/conf/) |
| Terminator | [`terminator(1)`](https://raw.githubusercontent.com/gnome-terminator/terminator/master/doc/terminator.adoc) |
| Tilix | `tilix --help`, from [its options](https://raw.githubusercontent.com/gnunn1/tilix/master/source/gx/tilix/application.d) |
| Warp | [launch configurations](https://docs.warp.dev/terminal/sessions/launch-configurations) and [where its files are](https://docs.warp.dev/terminal/settings/file-locations) |
| WezTerm | [`wezterm start`](https://wezterm.org/cli/start.html), [`--config`](https://wezterm.org/cli/general.html), and [`window_decorations`](https://wezterm.org/config/lua/config/window_decorations.html) |
| Windows Terminal | [command line](https://learn.microsoft.com/en-us/windows/terminal/command-line-arguments), with `--window new` and `--focus` |
| Xfce Terminal | [options](https://docs.xfce.org/apps/xfce4-terminal/command-line) |
| Any, on Linux | [`xdg-terminal-exec`](https://github.com/Vladimir-csp/xdg-terminal-exec) and the [desktop entry](https://specifications.freedesktop.org/desktop-entry/latest/) |

## Launchers

| Tool | Documentation |
| --- | --- |
| Fabric | [service of the loader](https://github.com/FabricMC/fabric-meta), and [what its installer does](https://github.com/FabricMC/fabric-installer/tree/master/src/main/java/net/fabricmc/installer/client) |
| Quilt | [service of the loader](https://meta.quiltmc.org), and [what its installer does](https://github.com/QuiltMC/quilt-installer/tree/master/src/main/java/org/quiltmc/installer) |
| Forge | [installer](https://github.com/MinecraftForge/Installer), and [recommended releases](https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json) |
| NeoForge | [installer](https://github.com/neoforged/LegacyInstaller), and [numbers of the versions](https://docs.neoforged.net/docs/gettingstarted/versioning) |
| Flatpak | [permissions of a sandbox](https://docs.flatpak.org/en/latest/sandbox-permissions.html), and `flatpak override` and `flatpak run` in the [commands](https://docs.flatpak.org/en/latest/flatpak-command-reference.html) |

## Windows

- [Symbolic links](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-createsymboliclinkw), and
  the [Developer Mode](https://learn.microsoft.com/en-us/windows/advanced-settings/developer-mode)
- [Names of files](https://learn.microsoft.com/en-us/windows/win32/fileio/naming-a-file), with the reserved ones
- [Format of a shortcut](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-shllink/16cb4ca1-9339-4d0c-a68d-bf1d6cc0f943)
- Smart App Control: [what it blocks](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)
- Signature: [terms of SignPath Foundation](https://signpath.org/terms) and
  [who can use Azure Artifact Signing](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)

## Command line

- Cobra: [README](https://raw.githubusercontent.com/spf13/cobra/main/README.md),
  [user guide](https://raw.githubusercontent.com/spf13/cobra/main/site/content/user_guide.md),
  [API](https://pkg.go.dev/github.com/spf13/cobra)
- pflag: [README](https://raw.githubusercontent.com/spf13/pflag/master/README.md)
- x/term: [API](https://pkg.go.dev/golang.org/x/term)
- x/sync: [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)
- x/image: [draw](https://pkg.go.dev/golang.org/x/image/draw),
  [webp](https://pkg.go.dev/golang.org/x/image/webp)

## Go

- [Release notes of Go 1.26](https://go.dev/doc/go1.26)
- [Module layout](https://go.dev/doc/modules/layout)
- [Effective Go](https://go.dev/doc/effective_go)
- Google style guide: [decisions](https://raw.githubusercontent.com/google/styleguide/gh-pages/go/decisions.md),
  [best practices](https://raw.githubusercontent.com/google/styleguide/gh-pages/go/best-practices.md)

## Modrinth

- [API](https://docs.modrinth.com/api/), with its limit of requests
- [`.mrpack` format](https://support.modrinth.com/en/articles/8802351-modrinth-modpack-format-mrpack)

## Feed The Beast

- [Who may use the API](https://www.feed-the-beast.com/blog/p/ftb-api); its endpoints have no
  documentation yet

## Website

- GSAP: [README](https://raw.githubusercontent.com/greensock/GSAP/master/README.md)
- Lenis: [README](https://raw.githubusercontent.com/darkroomengineering/lenis/main/README.md)
- [Netlify](https://docs.netlify.com/)
- PostHog: [without cookies](https://posthog.com/tutorials/cookieless-tracking),
  [configuration](https://posthog.com/docs/libraries/js/config.md)
- Google Search: [pages in more than one language](https://developers.google.com/search/docs/specialty/international/localized-versions),
  [structured data of a program](https://developers.google.com/search/docs/appearance/structured-data/software-app)

## Repository and releases

- GitHub Actions: [checkout](https://raw.githubusercontent.com/actions/checkout/main/README.md),
  [setup-go](https://raw.githubusercontent.com/actions/setup-go/main/README.md)
- GoReleaser: [index for LLMs](https://goreleaser.com/llms.txt),
  [action](https://raw.githubusercontent.com/goreleaser/goreleaser-action/master/README.md),
  [winget](https://goreleaser.com/customization/publish/winget/)
- winget: [sending a package](https://learn.microsoft.com/en-us/windows/package-manager/package/repository)
- [Conventional Commits](https://raw.githubusercontent.com/conventional-commits/conventionalcommits.org/master/content/v1.0.0/index.md)
- [Semantic Versioning](https://raw.githubusercontent.com/semver/semver/master/semver.md)
