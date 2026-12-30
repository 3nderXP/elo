# Symlinks and backups

An Elo-owned symlink requires a `LINKED_<folder>` record, a symlink at the
expected `.minecraft` path, and an exact target under the recorded instance.
Refuse automatic removal on any mismatch.

Keep at most one original backup per managed folder. Backups belong to the
configured `.minecraft`, not an instance. Link and switch must never overwrite
them. Reset restores `backed_up` paths and leaves `absent` or `removed` paths
missing.

Record state in an order that preserves recovery after failure.

## How a change is made

`internal/link` makes every change in three moments:

1. **Plan:** inspect every path and decide its steps, and report every problem. One
   unsafe path stops an activation before it changes anything. A reset releases the
   other paths, so that one problem does not keep the user from the rest.
2. **Confirm:** the interface asks the user, naming what replace mode deletes.
3. **Apply:** inspect each path again. If the decision is no longer the same, stop
   before touching that path.

While it changes something, Elo holds the lock `elo.lock` in its home, so two
processes never mix their changes. Versions up to v0.6 ignore the lock.

An interrupted operation is not undone, and there is no journal. Instead, repeating
the operation, or resetting, continues from any point. The order of the steps
guarantees it:

| Operation | Order | If interrupted in between |
| --- | --- | --- |
| Back up | record `backed_up`, move | the files are still in place, and are moved now |
| Link | record `LINKED_`, create the link | nothing is there, and the link is created now |
| Unlink | remove the link, forget `LINKED_` | nothing is there, and the record is forgotten |
| Restore | move back, forget `ORIGINAL_` | the files are in place, and the record is forgotten |

`interruption_test.go` stops every operation before and after each change to the
disk, and requires the original files to come back. A new step must keep it passing.

### On Windows

Windows lets only an administrator make symbolic links, or anyone while the
[Developer Mode](https://learn.microsoft.com/en-us/windows/advanced-settings/developer-mode) is on. The other
kinds of links do not serve: a junction is only for folders, and a hard link cannot lead to another disk and
is lost when the game puts a new file in its place. So Elo asks for an administrator there, as decided in
[#39](https://github.com/3nderXP/elo/issues/39).

- **Elo tests what it can do, and not who runs it.** Before the first change it makes a link in
  `.minecraft` and removes it. Without the right it says how to open Elo, and changes nothing. Who has the
  Developer Mode needs nothing else.
- Only making a link needs the right. The game and the launcher read them as anybody else does.
- Windows does not move or delete a file that a program has open. Before the first change, Elo opens what will
  move, with nobody else allowed: the files in the folder and in the folders inside of it. A file in use stops
  everything, with its name, and what is in use for only a moment, such as by an antivirus, gets a second
  chance. A file that is deeper, or that opens after this, stops the operation in the middle, and repeating it
  continues, as above.
- A new instance cannot have a name that [Windows reserves](https://learn.microsoft.com/en-us/windows/win32/fileio/naming-a-file),
  such as `con` or `nul`, on any system, because an instance can go to another computer. The ones that exist
  keep working.
- When the administrator is another account, as for who has a standard one, Elo uses the folders of the person
  at the computer: the user of the session of Windows, whose `.minecraft` and `.elo` are the ones that matter.

### Moving to another disk

A rename does not work between disks, so `internal/platform` copies. It never shows
half of the files at either place:

1. copy to `.elo-copy-<name>` beside the destination, and sync it to the disk;
2. check that the source did not change during the copy, rename it to
   `.elo-moved-<name>`, and check again;
3. give the copy its final name;
4. rename the old source to `.elo-trash-<random>`, and delete it.

If a game writes during the copy, the move stops and the source stays. Before every
plan, `SettleMove` finishes or undoes a move that was interrupted. While the copy
has its temporary name, the source is the one that counts.

### Files that the game replaces

The game saves `servers.dat` by putting a new file in its place, which turns the link into
a real file. When a path is recorded as linked, the instance has a file there (not a
folder), and `.minecraft` has a regular file, that file belongs to the instance. The next
activation or reset keeps the older version as `<file>.previous` and moves the new one to
the instance. `status` calls it "saved by the game". Folders are never collected: a real
folder in the place of a link is still refused.

### What each instance has for itself

`Ownerships` in `internal/instance` says who has each path beside the standard folders:

| Ownership | Example | What Elo does |
| --- | --- | --- |
| Own | `options.txt`, `xaero`, `kubejs` | links the one of the instance |
| Common | `screenshots`, `schematics`, `.bobby` | leaves the one in `.minecraft` to everybody |
| Untouched | `versions`, `logs`, accounts | never links, lists, or offers it |
| Undecided | anything unknown | leaves it, until the user chooses |

- The choice of the user wins over the lists, except for what is untouched.
- What did not exist at the activation and exists later was created while that instance was in
  use, so it is moved to the instance. `MISSING_FOR` and `MISSING_PATHS` in `state.conf` tell it.
- What the user had before Elo is copied to an instance that has none, and backed up like any
  original. A folder is never copied from one instance to another.
- A path that becomes common is unlinked and the original returns. If there was none, the one
  in use stays in `.minecraft`. The instances keep theirs, which return if the user separates
  the path again.
- A backup of a path inside a folder that is now linked whole is restored before that folder is
  touched.
- Versions before v0.8 ignore these records. They stop linking the folders at the next switch,
  and the data stays in the instances.

### Files of the game

The game keeps the choices of the player in files beside the folders: `options.txt`,
`servers.dat`, and, with OptiFine, `optionsof.txt` and `optionsshaders.txt`. The list is
`GameFiles` in `internal/instance`. Every instance has its own, because the game forgets the
resource packs that it does not find.

- An instance that has none receives, when it is activated, a copy of the file in use.
- A real file that no record mentions was saved while the active instance was in use, by
  the game or with a version of Elo before v0.7. When another instance is activated, the
  active one receives a copy too. The file itself is backed up like any original.
- The copies are the first steps, before anything leaves its place.
- A link that the user made stays, unless the instance has the file: it shares the file
  on purpose.
- The game renames `servers.dat` to `servers.dat_old` before saving. When that is a link to
  the instance, it is removed as the new file is collected.
- `status` leaves out the ones that do not exist, and calls one that is still of nobody
  "shared until the next switch".
- A modpack brings its own to an instance that has nothing else, and the replaced one is
  kept as `<file>.previous`. In any other instance, the ones of the player stay.

### Other rules

- The paths of an operation are the managed folders, the files of the game, the
  `MANAGED_PATHS` of the instance, and every path in `state.conf`. The last ones may belong to an instance
  that was active before, and are released when the new one does not have them.
- A path inside another managed path is not linked, but is still released if it has a
  record.
- A path of an instance that is invalid, differs from another only in letter case, or
  would share its backup location is ignored with a warning. The same path in
  `state.conf` is an error.
- A link to an instance or a backup without a record, left by an interrupted
  version up to v0.6 or a damaged `state.conf`, is adopted instead of ignored.
- A missing `.minecraft` stops everything. It may be on a disk that is not mounted.
- `state.conf` has the `.minecraft` it describes. Another one in `config.conf` is
  refused, unless the links are there, because the directory was only renamed.
- A managed path must not be, contain, or be inside Elo's home or its own source.
- Links are tested in `.minecraft` before the first change, because replace mode
  could delete files and then fail to create the link.
- A path is never followed through a parent that is a link.
- An instance with any link in `.minecraft` cannot be removed, even if it is not the
  active one. This is checked again after the user confirms.
- Instance names must match the directory exactly. On disks that ignore letter case,
  another spelling would hide that the instance is active.
