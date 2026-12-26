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

## Without Minecraft

Who does not have the game can use Elo anyway. `MINECRAFT_PATH` stays empty, and what needs the
folder is replaced by one button that chooses it: playing, activating, and copying the
Minecraft of the user. The menu says it as a situation, not as a problem. A folder that was chosen and
is gone is a problem, because it may be on a disk that is not mounted.
