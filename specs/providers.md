# Providers

A provider is a public catalog of addons or modpacks. Each one costs maintenance, so it has to
add something and to allow this use.

## Available

| Name | What it has | Files |
| --- | --- | --- |
| `modrinth` | mods, resource packs, shaders, and modpacks | one `.mrpack` for each modpack, SHA-512 |
| `ftb` | the modpacks of Feed The Beast | a list of files for each modpack, SHA-512 |

- The preferred provider MUST have mods, so `ftb` is only chosen with `--provider` or in the
  filter of the interface, which appears where more than one provider has that type.
- A provider that does not have a type of addon finds nothing, and is not an error.

### Feed The Beast

- [Its API is open to other launchers](https://www.feed-the-beast.com/blog/p/ftb-api), without a
  key. It asks for a `User-Agent` of the program, and expects to have other endpoints in a v2.
- A modpack has no archive. The API lists each file with its address, size, and SHA-512, and Elo
  downloads them one by one, up to eighteen thousand. A connection that breaks is tried again.
- Many mods have the CDN of CurseForge as the first address, which needs a key. Elo only uses the
  addresses of Feed The Beast. On 2026-12-26, every file of the newest version of all of its 96
  modpacks had one.
- Files for servers are left out, and so is what belongs to the launcher.
- Some lists have the same file twice, with names that differ only by letter case. The first one
  stays, and different contents are refused.
- The search only compares names. The filter by Minecraft version reads every modpack found, so
  the answers are remembered for five minutes.
- The mods are files without a project, because the list does not tell it. Recognizing the addons
  of the instance finds the ones that Modrinth has.

## Rejected

| Provider | Reason |
| --- | --- |
| Technic | no official documentation nor permission found, and files with MD5 or nothing |
| ATLauncher | [asks others not to use its CDN and modpacks](https://github.com/ATLauncher/ATLauncher#license) |
| GitHub Releases | does not tell the Minecraft version, the loader, or the dependencies |
| CurseForge | postponed: the key cannot be shared, and its [terms](https://support.curseforge.com/support/solutions/articles/9000207405-curse-forge-3rd-party-api-terms-and-conditions) forbid proxies and saved data, so a service that keeps the key needs their answer first |

## Adding one

Open an issue before the code, and answer:

1. Do its terms allow other programs, and does it have an API that is documented or promised?
2. Does every file have an HTTPS address and a SHA-512? Elo refuses anything weaker.
3. Does it work without an account? Elo cannot keep keys yet.
4. What does it have that the others do not?

Then:

1. Create `internal/<name>`, with a client that implements `addon.Provider`. `About` tells the
   types that it has. Use `internal/web` for the requests, and `web.Printable` for every text,
   because anyone can choose the name of a project.
2. A provider of modpacks without archives also implements `modpack.Lister`. `Trusts` accepts
   only its own hosts.
3. Connect it in `cmd/elo/main.go`, with a variable such as `ELO_FTB_API` for tests.
4. Test it with a local server, as `internal/ftb` and `tests/test_ftb.sh` do. No test uses the
   internet.
5. Update this file, the README, [limitations](limitations.md), and the site.
