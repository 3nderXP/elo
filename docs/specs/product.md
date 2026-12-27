# Product

What Elo is, what it is not, and the words for it. What is planned is in the
[roadmap](https://github.com/3nderXP/elo/issues/65), not here.

## What it is

Elo manages the modpacks of who plays Minecraft Java. Each modpack is an **instance**, with its own
mods, resource packs, shaders, settings, and worlds. One instance is active at a time: Elo links its
folders into the `.minecraft` that already exists, and the launcher opens the game as it always did.

- **The game is only one.** An instance does not contain Minecraft, and is never "a separate
  Minecraft".
- **Elo is not a launcher, and does not replace one.** Versions of the game, Java, loaders, and accounts
  belong to the launcher. **Play** activates the instance and opens the launcher that the user chose.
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

## Limits

What it does not do is in [limitations](limitations.md). A text that presents Elo follows
[text of the website](website-copy.md), which has the claims that are not true.
