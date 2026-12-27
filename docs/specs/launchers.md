# Launchers and folders of the game

Elo never starts the game. It opens the launcher that the user chose, and it has to know the
folder where that launcher keeps the game. `internal/launcher` has the rules, and
`internal/platform` looks for both in each system.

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
  `launcher_profiles.json` for this.
- A folder that the user moved is not found, and is chosen by hand.

## One follows the other

A launcher with profiles only starts the game from its own folders, and any other one starts it from
anywhere. So the folders of the chosen launcher come first in the guide, and choosing such a
launcher in the settings also asks for the folder. The launcher is only saved with it: Play must not
open a launcher that does not see the instance.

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
