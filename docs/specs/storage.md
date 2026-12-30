# Storage

```text
~/.elo/
├── config.conf
├── state.conf
├── instances/<instance-name>/{instance.conf,addons.conf,mods,resourcepacks,shaderpacks,config,saves,options.txt,servers.dat,<MANAGED_PATHS>}
├── instances/<instance-name>/.elo-history/<order>-<time>/{change.json,before,after,files,copies}
├── instances/<instance-name>/.elo-modpack.json
├── cache/addons/<instance-name>/integrity.conf
├── cache/icons/<addon-key-hash>
├── cache/loader-*                     a loader while it is being installed
├── gifts/<name>.toml
└── backups/original/<folder>.bak
```

`ELO_HOME` overrides the root. `.conf` files contain one `KEY=VALUE` pair per
line and are parsed as data. Values cannot contain newlines.

`config.conf` stores `MINECRAFT_PATH`, `ACTIVE_INSTANCE`, `MANAGED_FOLDERS`,
`PREFERRED_PROVIDER`, and `PREFERRED_CHANNEL`, and the preferences `LANGUAGE` (a code, empty for the
language of the system), `THEME`, `ANIMATIONS`, `ICONS`, `HOTBAR_NAMES`, `TITLE_BAR`,
`CLOSE_AFTER_PLAY`, and `TEST_VERSIONS`. The last six are `on` or `off`, and the last three are off until the
user chooses them.
`INSTANCE_ORDER`,
`ADDON_ORDER`, and `SEARCH_ORDER` are how the lists are sorted, such as `size` or
`size-reversed`. `LAUNCHER` is the
path of the launcher that the user chose, and is empty until then. A missing
or unknown preference has its default. `MINECRAFT_PATH` changes only while no instance
is active and nothing is linked or backed up, and is empty for who does not have the game yet. `OWN_PATHS` and `COMMON_PATHS`, separated by
commas, are what the user chose to separate and to share. `state.conf` stores `LINKED_<folder>` and
`ORIGINAL_<folder>`, whose values are `backed_up`, `absent`, or `removed`.
`MISSING_PATHS` are the paths that did not exist when the instance in `MISSING_FOR` became
active; see "What each instance has for itself" in [linking](linking.md).

`addons.conf` records provider/project IDs plus slug, display name, resolved
version, filename, SHA-512, addon type, who asked for it (`origin`), whether it is pinned, and
its relations with other addons: required, optional, incompatible, and embedded. It is parsed
as data. External files are discovered by scanning and are not persisted.

An addon that is off has the name of its file with `.disabled` at the end, on the disk and in the
record. `off_for` is the version of the game where it did not work, and is empty when the user turned
it off; see [addons.md](addons.md#turning-off-instead-of-removing). An older Elo sees a managed file
with another name, and leaves it there.

`addons_format=2` marks this format, from v0.9.0. The first change of an older file keeps it as
`addons.conf.before-v0.9.0`, and finds the origin of each addon by what it had. The keys of the
older format are still written, so an older Elo can read the file.

`.elo-history/` has one folder for each change that can be undone, with five at most:
`change.json` tells what moved, which names were followed, and whether the change finished, `files` has what it took away,
`copies` the settings from before, and `before` and `after` the `.conf` files. It stays inside
the instance, so files move without being copied, and it is not part of duplicates and exports.
The order in the name of the folder decides what is undone first, because a clock can go back. A
folder that starts with `.forgotten-` is being deleted.
Versions before v0.9.0 kept `.elo-migrations/` instead, which nothing reads anymore and can be
deleted.

`.elo-modpack.json` has the SHA-512 of everything that the installed version of the modpack
brought, and which of the files are addons, for its next update. A duplicate has a copy. When it is missing, damaged, or about another version, Elo
downloads that version again.

`instance.conf` has `LAST_USED_AT`, written by each activation. Only the order of the library
depends on it.

Instances that came from a modpack also record `MODPACK_NAME`,
`MODPACK_VERSION`, and local or provider source metadata in `instance.conf`.
Imported direct addon files are added to
`addons.conf`; nested configuration files remain instance data.

`cache/addons/<instance>/integrity.conf` has one line for each managed addon:
`<addon-key>=<size>:<modification-time>:<SHA-512>`. A list hashes a file again only
when its size or modification time changed. It is written only when it changes, is
removed with the instance, and is never authoritative for destructive operations. Files
named `<addon-key-hash>.conf` in the same directory come from versions before v0.7.0. All
of them can be deleted at any time.

`instances/<name>/icon.png` is the image that the user chose for the instance, at most
512 pixels wide and tall, so that a graphical interface can show it sharp. It wins over
the icon of the modpack. A modpack cannot bring this file.

`cache/icons/` has the original image of each project, and of who makes Elo, so that every
interface can show it in its own way. An empty file means that there is no image. Icons older than
30 days are downloaded again when they are needed, and the oldest are deleted when the
cache passes 64 MiB. The directory can be deleted at any time.

`gifts/` has the themes that secret codes opened, one file each, as [gifts.md](gifts.md) says. A
file that cannot be read is ignored. Without its file, a theme is no longer in the list.

The files where the game keeps the choices of the player, such as `options.txt`, are in
every instance after its first activation; see "Files of the game" in [linking](linking.md).

Each instance may store comma-separated `MANAGED_PATHS` for exact root files or
trees supplied by a modpack. These paths are linked, backed up and restored like
the standard managed folders. Elo records the outermost folder, such as
`kubejs`, so what a mod writes in it stays in the instance. `<file>.previous` is the
version that the game replaced; see "Files that the game replaces" in [linking](linking.md).

## Copies

`internal/replica` makes an instance from `.minecraft` or from another instance:

- It holds the lock and prepares everything in `instances/.elo-replica-*`, which becomes the
  instance only when it is complete. The next copy deletes what an interrupted one left.
- It follows links, so that two instances never write to the same world. A broken link and a
  link to a parent folder are left out.
- Each file is checked again after it is copied. If the game changed it, the copy stops.
- From `.minecraft`, it takes the standard folders and what is separate for each instance; see
  "What each instance has for itself" in [linking](linking.md). Unknown paths that the user
  includes are recorded in `MANAGED_PATHS`.
- A duplicate keeps the records of addons and of the modpack, and the icon. For the active
  instance, files that the game saved in `.minecraft` win over the ones in the instance.

## Exported files

A `.elo` file, from `internal/parcel`, has the addons themselves, so another computer imports
it without internet. It is a zip with the files of an instance in `files/` and
`elo-instance.json`: the format number, the name, the game, the modpack that it came from, and
the extra paths. A new format number is only for changes that older versions cannot read, which
then ask for an update.

- What does not get smaller is stored as it is. Mods, textures, and worlds are already
  compressed, and `internal/replica` finds that out from a sample of each file.
- An import accepts only safe paths that an instance can have, and never a file of the
  launcher. Names that differ only in letter case are refused.
- Names and sizes are checked before anything is extracted. The checksums of the zip find
  damage during the extraction.
- An export leaves out, and shows, the names that would not work on every system.
- What other people receive has three classes, in `internal/instance/audience.go`:
  - **Settings** (`options.txt` and the files of OptiFine) go unless the user leaves them out.
    They are harmless, and without them nobody can play right away: the resource packs would be
    off and out of order. The settings that every instance shares go too, from `.minecraft`.
  - **Servers and maps** tell where the player has been. They stay out unless the user includes
    them. The game writes the address of the last server in `options.txt`, so this line goes
    empty when they stay out.
  - **Worlds** stay out unless the user includes them.

A `.mrpack` export asks Modrinth which addons it has, by sending only their SHA-512. The ones
that it has become links, and the others go inside, with a warning about their licenses.

Both exports are written beside the destination as `.elo-export-*` and get their name when they
are complete.
