# Launchers and folders of the game

Elo opens the launcher that the user chose, and asks it to [start the game](#starting-the-game) when it
has a way. It never starts the game without a launcher, and it has to know the folder where that launcher
keeps the game. `internal/launcher` has the rules, `internal/platform` looks for both in each system, and
`internal/loader` installs the loader that the launcher does not have.

## Launchers

`platform/products.go` lists the launchers that Elo recognizes. They are found, in this order:

1. in the menu of the system: `.desktop` files, which also have the ones from Flatpak, the Start
   Menu, or the applications of macOS;
2. as files that open without an installation, such as `TLauncher-2.9.jar` or an AppImage, in the
   home folder, Desktop, Downloads, Applications, Games, and `/opt`, and inside of a folder there with the
   name of a launcher. In Linux, Desktop and Downloads have translated names, which `user-dirs.dirs` tells.
   Installers and files that do not open are left out;
3. as commands, such as `minecraft-launcher`.

A step only adds launchers that the ones before it did not find. A file shows where it is, because
there may be two copies.

Anything else is **Another program**: a file, a command, or a name in the menu. A file that opens
nothing is refused with what to look for in that system, and one that may not run yet, such as an
AppImage without permission, says how to allow it.

## Folders

| Launcher | Folder |
| --- | --- |
| Official, and most others | `~/.minecraft`, `%APPDATA%\.minecraft`, or `~/Library/Application Support/minecraft` |
| Legacy Launcher and TLauncher | the same, or `minecraft.gamedir` in `.tlauncher/*.properties` |
| Prism Launcher, PolyMC, and MultiMC | `instances/<profile>/minecraft` or `.minecraft` |
| Modrinth App | `ModrinthApp/profiles/<profile>` |
| GDLauncher | `gdlauncher_carbon/data/instances/<profile>/instance` |
| CurseForge | `curseforge/minecraft/Instances/<profile>`, in the home folder or in Documents |
| ATLauncher | `instances/<profile>` |
| Any of them from Flatpak | the same, inside of `~/.var/app/<program>` |

- Only folders that exist are offered, each one once, with the launcher and the name of the profile.
- The files of the launchers may have accounts. Elo reads one key of them, and never opens
  `launcher_profiles.json` for this. Only [a loader](#loaders) changes that file.
- A folder that the user moved is not found, and is chosen by hand.

## One follows the other

A launcher with profiles only starts the game from its own folders, and any other one starts it from
anywhere. So the folders of the chosen launcher come first in the guide, and choosing such a
launcher in the settings also asks for the folder. The launcher is only saved with it: Play must not
open a launcher that does not see the instance.

## Starting the game

Read in the source code and in the documentation of each one on 2026-12-28.

| Launcher | Arguments | What it needs |
| --- | --- | --- |
| [Legacy Launcher](https://docs.llaun.ch/launcher/arguments) | `--version <version> --launch` | the file of the version, and of the one that it extends, in `versions` |
| Prism Launcher, PolyMC, MultiMC | `--launch <folder of the profile>` | the profile |
| ATLauncher | `--launch <folder of the profile>` | the profile |
| Modrinth App | a link with an identifier that is only in its database | not used, because Elo cannot check the version |
| Official, TLauncher, SKlauncher, HMCL, GDLauncher, CurseForge, and any other program | none found | |

- **Only with certainty.** A world that opens in another version, or without its mods, can be damaged. So
  Elo asks for the game only when it read, in the files of the launcher, that the version and the loader
  are the ones of the instance. In any other case it opens the launcher, and the user starts the game.
- **The user knows before.** The question of Play, and the command, say which of the two happens, before the
  launcher opens. When a launcher could do it and does not have the version yet, they say that too.
- They all download what is missing, such as libraries, before the game starts. None of them makes a profile
  or a version that does not exist.
- Legacy Launcher starts **the first version of its list** when it does not find the one that was asked for.
  So the version must be in the list: with its base on the disk, not hidden in its settings, and in the
  folder of the game that it uses. After an installation of [a loader](#loaders) the base may not be there,
  so the user starts the game once, and the launcher completes the file.
- Legacy Launcher takes the version of the arguments out of its settings, and forgets the last one that was
  chosen by hand.
- In the launchers with profiles, the name is the one of the folder, not the one on the screen. Elo reads
  the version in `mmc-pack.json`, or in `instance.json` of ATLauncher. A profile of Prism Launcher that
  goes to the newest version of the game by itself is not certain.
- On Windows, what opens a program of the menu takes no arguments, so Elo only opens the launcher.
- On Windows, Elo runs as an administrator, and the launcher does not. It opens as a child of the Explorer of
  the person at the computer, with the rights of that person, and so does a page in the browser. If that is not
  possible, nothing opens, and Elo asks to open it by hand: a game with mods must never receive these rights.

## Launchers from Flatpak

Flatpak shows to a program only the folders that it has permission for. The links of an instance lead to
`~/.elo/instances`, so without it they lead nowhere: the game does not find the mods and the worlds, and
Fabric stops with `FileAlreadyExistsException`, because it tries to create the folder of mods where the
link is.

- An entry of the menu with `X-Flatpak` is a launcher from there, and Play checks it before anything else.
- Elo asks the sandbox, with `flatpak run --command=test`, instead of reading the permissions: they come
  from the program, the system, the user, and rules for every program, and tools such as Flatseal
  change them too. It looks for something inside of the folder, because a sandbox may have an empty one
  with the same path.
- What does not answer counts as nothing missing. Elo never asks for a permission without being sure.
- The permission is only for the folder of the instances, only for that launcher, and only for this user.
  The backups and the settings of Elo stay out of its reach.
- The user sees the command, and Elo runs it only after a yes. `--yes` is not one.
- A launcher that is already open only has the permission after it opens again, which the question says.

`flatpak override --user --nofilesystem=~/.elo/instances <program>` takes it back.

## Loaders

Without the loader, the game opens without the mods of the instance, and says nothing. Play installs it
when the launcher does not have it, and says so in the question that it already asks.

| Launchers | Where a loader goes | Who installs it |
| --- | --- | --- |
| Official, [SKlauncher](https://docs.skmedix.pl/modding/mod-loaders/fabric) | `versions/<id>/<id>.json` in the folder of the game, and an installation in `launcher_profiles.json` | Elo |
| [Legacy Launcher](https://legacylauncher-docs.pages.dev/en/mods/fabric), TLauncher, HMCL, and any other program | `versions/<id>/<id>.json`, which appears in the list of versions | Elo |
| Prism Launcher, PolyMC, MultiMC, Modrinth App, GDLauncher, ATLauncher, CurseForge | a format of its own, inside of each profile | the launcher |

- **Fabric and Quilt** publish that file ready to use, at `meta.fabricmc.net` and `meta.quiltmc.org`, and
  the launcher downloads the rest when the game starts. Elo does the same as
  [their installers](https://github.com/FabricMC/fabric-installer), with the same names, so both change the
  same installation instead of making two.
- **Forge and NeoForge** publish an installer, a program in Java that downloads the game and makes a
  changed copy of it. Elo checks its SHA-512 and runs it with `--installClient`, in an empty folder in
  `~/.elo/cache`. Only what is complete goes to the folder of the game, and the version goes last.
- Elo runs it with the newest Java of the computer: the one of the system, or the ones that the launchers
  download into `runtime` and `mojang_jre`. Without any, it asks to start the game once in the launcher.
  Elo never downloads Java.
- The installers of Forge for Minecraft 1.12.2 and older cannot run without a window. From 1.7.10 on, they
  only have two files to put in place, so Elo does it without Java. Before that, they also change the file
  of the game, and Elo leaves them to the launcher. The last release for 1.12.2 is already of the new kind.
- Inside of the installer, the authors of Forge ask not to automate it, because the ads of their page pay
  for the project, and ask who does it to consider [supporting them](https://www.patreon.com/LexManos/).
  The README has this link, and must keep it.
- The release that a loader recommends is the one that Forge marks as recommended, and the newest one of
  NeoForge that is not a beta.
- A loader that does not exist for the version of the game is an alert, and nothing is activated.
- What another launcher installed counts, whatever its name is: Elo reads the version of the game and the
  release of the loader in the file. Legacy Launcher and TLauncher write `jar` instead of `inheritsFrom`.
- The release is the one that the modpack asks for, and a newer one serves too. Without it, it is the
  newest stable one. What cannot be read counts as installed, so Elo never installs without being sure.
- Elo only adds. A file that exists in `versions` or in `libraries` is never replaced. In the list of the
  launcher, only one installation is added or has its version changed, and everything else stays as it was.
  The list may have accounts, so it is never copied, printed, or put in an error.
- The official launcher and SKlauncher read the list only when they open, and write over it. So the
  question asks to close the launcher first. An installation that was lost this way is added again by the
  next Play.
- It happens before the activation, and a failure stops there: a world with mods that opens without them
  loses what the mods put in it.
- HMCL separates each version with a loader, so it does not see the mods of the instance; see
  [below](#suggested-launchers).

## Suggested launchers

The site suggests launchers to who has none. Recognizing a launcher is not suggesting it, and being
in the list of the program is not a recommendation.

A suggested launcher:

1. uses only one `.minecraft` unless the user changes it, because that is where Elo helps the most;
2. had a version in the last year;
3. has an official site that can be named without doubt.

The official one always comes first. The others are honorable mentions, with a notice that they are
made by the community, that they are not linked to Mojang or to Elo, and that fake copies exist. The
addresses live only in the site, where they can be corrected without a version of the program, and
are checked before each publication. Checked on 2026-12-27:

| Launcher | Suggested | Reason |
| --- | --- | --- |
| Minecraft Launcher | yes | the official one |
| Legacy Launcher | mention | one folder, code available, [verified in Flathub](https://flathub.org/apps/ch.tlaun.TL) |
| SKlauncher | mention | [one folder unless each installation gets its own](https://docs.skmedix.pl/faq/launcher-related); its code is closed |
| HMCL | no | [separates every version with a loader](https://github.com/HMCL-dev/HMCL/blob/main/HMCL/src/main/java/org/jackhuang/hmcl/setting/GameSettings.java) unless the user changes it, so it does not see the mods of the instance |
| TLauncher | no | detected as [potentially unwanted](https://www.malwarebytes.com/blog/detections/pup-optional-tlauncher) |
| Prism Launcher and others with profiles | no | they already keep modpacks separate |

The version of Legacy Launcher from Flatpak may not read `~/.elo`, so the address is of its own site.

## Without Minecraft

Who does not have the game can use Elo anyway. `MINECRAFT_PATH` stays empty, and what needs the
folder is replaced by one button that chooses it: playing, activating, and copying the
Minecraft of the user. The menu says it as a situation, not as a problem. A folder that was chosen and
is gone is a problem, because it may be on a disk that is not mounted.
