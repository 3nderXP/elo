# Product

What Elo is, what it is not, and the words for it. What is planned is in the
[roadmap](https://github.com/3nderXP/elo/issues/65), not here.

## What it is

Elo manages the modpacks of who plays Minecraft Java. Each modpack is an **instance**, with its own
mods, resource packs, shaders, settings, and worlds. One instance is active at a time: Elo links its
folders into the `.minecraft` that already exists, and the launcher opens the game as it always did.

- **The game is only one.** An instance does not contain Minecraft, and is never "a separate
  Minecraft".
- **Elo is not a launcher, and does not replace one.** Versions of the game, Java, and accounts
  belong to the launcher. **Play** activates the instance, gives the launcher the loader that it
  lacks, and opens it. The ones that have a way to be asked start the game by themselves.
- **Everything is in the terminal**, in an interface and in commands, on a computer or over SSH. Only
  Play needs a screen.
- **The files that the user had stay safe.** They are kept once, never overwritten, and come back with a
  reset.
- **The program sends no telemetry.** Only the website counts visits.

## Who it is for

Who has a launcher with only one `.minecraft`, such as the official one or Legacy Launcher, and wants
more than one modpack. Prism Launcher, PolyMC, MultiMC, and others with profiles already keep modpacks
separate; Elo works with them, and helps less.

## Words

| Word | Meaning |
| --- | --- |
| Instance | the mods, settings, and worlds of one modpack |
| Active | the instance that Minecraft uses now |
| Addon | a mod, a resource pack, or a shader |
| Provider | a public catalog, such as Modrinth |
| Launcher | the program that opens the game |
| Original files | what was in `.minecraft` before Elo |

The words of the screen, in both languages, are in
[localization](localization.md#words-of-the-interface).

## What is decided

Do not propose the opposite without a new reason, and never write it as if it existed.

| Decision | Where |
| --- | --- |
| One `.minecraft`, the one of the user. Elo never downloads the game or Java | [limitations](limitations.md) |
| Play installs Fabric, Quilt, Forge, and NeoForge where the launcher looks for them, since 2026-12-28. Before, no loader was installed, and the game opened without mods | [launchers](launchers.md#loaders) |
| The launcher starts the game, never Elo. Play asks it to, since 2026-12-28, only where the launcher has a way and surely has the version | [launchers](launchers.md#starting-the-game) |
| Elo is made for launchers with only one `.minecraft`, since 2026-12-29. The ones with profiles keep working, and nothing is made only for them. Elo does not become a launcher | [who it is for](#who-it-is-for) |
| Only links change on a switch. The mods, settings, and worlds of an instance stay in it | [linking](linking.md) |
| The official launcher is the first suggestion, and the ones of the community are mentions | [launchers](launchers.md#suggested-launchers) |
| A provider needs terms that allow Elo and a SHA-512 for each file. CurseForge is postponed | [providers](providers.md#rejected) |
| The output is for people. A format for programs comes with the GUI | [#61](https://github.com/3nderXP/elo/issues/61) |
| Windows uses symbolic links, as the other systems do, and Elo asks for an administrator there because of them | [linking](linking.md#on-windows) |
| Sharing addons between instances is being studied, and does not exist | [#192](https://github.com/3nderXP/elo/issues/192) |
| The art is original, and nothing comes from the files of the game | [website](website.md#design-system), [interface](tui.md#themes) |

## Limits

What it does not do is in [limitations](limitations.md). A text that presents Elo follows
[text of the website](website-copy.md), which has the claims that are not true.
