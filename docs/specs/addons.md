# Addons and modpacks

How Elo changes the addons of an instance without breaking what works. The commands are in
[cli-contract.md](cli-contract.md) and the files in [storage.md](storage.md).

## One plan for every change

Installing, updating, removing, changing the Minecraft version, and updating a modpack
follow the same steps, for every interface:

1. `internal/addon` or `internal/modpack` works out the whole change and returns a plan.
2. The interface shows the plan and asks.
3. Every file is downloaded to a separate directory and checked by its SHA-512.
4. The plan is checked again. If something changed after the question, nothing happens.
5. `internal/history` moves the files and keeps what is needed to undo it.

A plan MUST tell what else changes, what would stop working, and what Elo could not find
out. It MUST NOT promise that something is safe when a requirement is unknown. When there is
no solution, the default is to change nothing.

## What mods say about themselves

The provider names the projects that a release needs, but not the versions. Each mod file
does, so `internal/manifest` reads it: `fabric.mod.json`, `quilt.mod.json`, `mods.toml`, and
`neoforge.mods.toml`, also from the mods inside the file. Before a download, it reads only the
parts of the file that it needs, with `Range` requests.

`internal/lineup` joins the mods of an instance and finds what does not work together:
missing, repeated, and incompatible mods, versions that do not serve, and files for another
game or loader. A plan compares the lineup before and after, so it only speaks about problems
that the change brings.

- Each loader compares versions and writes ranges in its own way. A version or range that
  Elo does not understand is unknown, never wrong.
- The game, the loader, and what comes with them are not checked against an exact version,
  because the launcher has them. Forge and NeoForge accept some mods for an older game, such as
  1.21 in 1.21.1, and so does Elo.
- When the provider names a project that has nothing for the instance, the file decides: it may
  not need it with this loader.
- A new file that could not be read is expected to bring the same mods as before. It is shown
  as not checked, never as safe or broken.
- Anyone can write these files. Texts lose what could control the terminal, and a file that
  would take too much time or memory to read counts as unclear.

The planner solves a problem by looking for another release of who is in it, among the five
newest that fit. It changes each addon once, and never one that is pinned, changed by the
user, or without a provider.

## Who asked for an addon

| Origin | Meaning | Leaves when nothing uses it |
| --- | --- | --- |
| `user` | installed or added by the user | never |
| `modpack` | came with the modpack | never; the next version of the modpack decides |
| `dependency` | another addon needs it | yes |

Removing an addon also removes the dependencies that become unused, and tells which ones stay
and who uses them. An addon is in use when a provider or the file of another mod says so. What
was unused before the removal is not touched; the cleanup of unused addons finds it.

## Turning off instead of removing

An addon that is off stays in the instance, with its settings, and the game does not open it. Its
file gets the ending `.disabled`, in the same folder: the game reads only `.jar` and `.zip`, and
other launchers use the same ending. The name of the file is the only record of it, so what the
user or another launcher turned off by hand counts too.

| Who turned it off | It comes back |
| --- | --- |
| a change of the Minecraft version | by itself, in a version where it works |
| the user | only when the user turns it on |

- What does not work without it is turned off too, and the question names it. The file of a mod
  counts more than the provider, which may name something that the mod does not need.
- Turning on also turns on what the addon needs and is off. One that did not work gets a release
  for the version of the instance. When there is none, the user may still turn it on, after a
  warning.
- What an addon that is off needs is still in use, so removing and cleaning do not take it away.
- A plan does not count what is off among the mods that the game opens, so a check never speaks
  about it. When a mod needs it, the solution is to turn it on.
- Updates leave alone what the user turned off, and offer a version that works for what a change
  of version turned off.
- The question about a mod warns that a world opened without it may lose its blocks and items.
- The game forgets a resource pack whose file it does not find. After being off, the pack has to be
  chosen in the game again.

## Solving a problem

The check says who has each problem, and every way to end it, the best first:

| Way | When |
| --- | --- |
| update, install, download again, or turn on | it may solve the problem, and the addon keeps working |
| turn off | the file is there; nothing is lost |
| remove | always |

- Turning off and removing act on who has the problem. When two files have the same mod, they act on the one that
  no provider can update.
- The check only reads files, so it does not know whether an update exists. The interface asks the providers
  for a few seconds. When nothing is newer it says so, and looks for another addon of the problem to update.
  Without an answer it still offers the update.
- Several can be turned off or removed at once, in one change that is undone at once. The question names all
  of them, what else stops working, and what leaves together, as for one.

## Updates

- The verdict of an update is `safe`, `not checked`, `changes others`, or `breaks something`,
  from a plan of its own. An update that cannot be planned breaks only itself.
- "Update everything" leaves out what breaks something, and explains it. The addons of a
  modpack wait for its next version, unless the user includes them.
- An older release is never offered, except to an addon that is for another version of the
  game, where any release that fits is better.
- A pinned addon stays at its version, also when the modpack is updated or its missing file is
  downloaded again.
- Settings, controls, and worlds are never reset. The settings of a mod that changes are
  copied to the history first, because the new version may write them in another way.
- The game remembers resource packs and shaders by the names of their files. When a new version
  has another name, Elo changes this name in `options.txt` and in the files of Iris and
  OptiFine, and renames the settings of the shader. What was on stays on.

The channels are `release`, `beta`, and `alpha`, and each one includes the more finished
ones. An addon that is already less finished than the preferred channel keeps its own, and a
project that only has a beta is still offered.

## Changes of the Minecraft version

Every addon gets a state, listed in the contract. New files may need something that the
instance does not have, which is downloaded too. An addon is blocked only when something that
it needs has nothing for the new version.

- The new files are checked together, as in any other plan. When the newest ones do not fit,
  Elo looks for others, and tells what is left.
- An addon never goes back to an older release while the installed one serves the new version,
  and a pinned one changes only when it does not serve.
- What has nothing for the new version, and what needs it, is turned off. It comes back by itself
  in a version where it works, no matter how many changes later. The user may remove it instead.
- Of what no provider knows, only a mod whose own file says that it is for another version is
  turned off. A file that Elo does not manage is never touched.

## Files added by hand

Elo identifies them by their SHA-512, which is all that it sends. A recognized file is managed
from then on, without being moved. An installation manages a file that is already there when it
is exactly the right one, and never downloads a mod that the user has in another file.

## Recommended addons

Elo recommends a few addons, in the search of the program and in section 07 of the site. The list is in
`internal/recommended`, and a test compares it with the cards of the site: the two MUST be the same.

- Who maintains Elo chooses each one, because it is good to play with. Nobody pays to be there, and both places
  say so.
- When who makes Elo also helps to make the addon, the card says it.
- The word is "recommended". "Partner" says that there is an agreement, so it MUST NOT appear without one, and
  then the text tells what the agreement is.
- A recommendation never installs anything, never changes the order of what the user looks for, and never hides
  another addon.
- It is asked to the provider with the search, so an addon that left the provider, or that has nothing for the
  chosen instance, does not appear. A modpack always appears, because it makes an instance of its own.

To add one, write its key in `internal/recommended`, and a card in `site/index.html` with the same key in
`data-recommended`, its texts in both languages, and its icon in `site/assets/img/addons/`, reduced to 40x40.

## Undoing

- The last five changes of each instance can be undone, one at a time, the newest first. The
  next change deletes the oldest.
- A change is written down before it starts. If something interrupts it, no other change is
  accepted until it is undone, which the interface offers when it opens. Undoing can be
  interrupted too, and is repeated in the same way.
- `addons.conf` goes back by whole records, because lines of two versions of an addon do not
  fit together. A pin that the user set or removed later stays.
- What the user changed afterwards is not lost: it gets a name that ends in `.previous`. In
  `options.txt`, only the names of packs go back.
- Worlds are not part of it. The question says that a world opened with newer mods may not
  open with the old ones.
- The files that a change replaced stay on the disk, and the list of changes shows their size.
- A modpack that is installed over an instance, and what is edited outside of Elo, cannot be
  undone.

## Installing a modpack over an instance

What the instance has stays, and the rest of the modpack comes. The user chose what is there, so nothing in
it stops the installation or is replaced.

| In the instance | Result |
| --- | --- |
| the same addon, in any version | stays, and the plan names it when the version is another one |
| a file added by hand that is equal to one of the modpack | stays, and Elo manages it from then on |
| another file with the same path | stays, and the plan names it |
| an addon of the modpack whose file is missing | comes, unless it is pinned |
| a world with the same name | stays, and nothing of the other one is mixed with it |

- The version of the game and the loader must be the same, and the plan recommends an empty instance. Where
  the instance does not say one of them, the modpack decides.
- The plan counts only what is going to be downloaded.
- The instance is compared again right before the change. If something else would stay by then, nothing is
  installed.
- Afterwards the interface tells when the instance has problems, because an addon that stayed may not work
  with the others.

## Updating a modpack

The update compares what the installed version brought, what the other one has, and what is
in the instance. The instance remembers the first in `.elo-modpack.json`; without it, the
installed version is downloaded again.

| The user | The modpack | Result |
| --- | --- | --- |
| did nothing | changed, added, or removed the file | as in the modpack |
| changed the file | did not change it | stays |
| changed the file | changed it too | stays, and the plan says so |
| chose another version of an addon | changed it too | stays, and the plan says so |
| removed the file | has it | stays out |
| added an addon | does not have it | stays |
| pinned the addon | changed or removed it | stays |
| turned off the addon | has it, in any version | follows the modpack, and stays off |

- Every path has one decision, addon or not. A mod may come from a provider in one version of
  the modpack and inside the file in the next, or be recognized by the user in between.
- An addon that the modpack removed stays while something that stays needs it, and becomes a
  dependency.
- A folder where the modpack has a file, or the reverse, is left alone.
- After the update, the interface tells when the instance has problems, and that it must be
  activated again when a linked file or folder came or left.
- An addon that was off because of the version of the game is on again when the other version of the
  modpack has it.
- With `--replace-changed`, the modpack wins where both changed a file.
- Worlds, the list of servers, and the choices in `options.txt` never change. Only the name of
  a pack that is on follows its new file.
- Without what the installed version brought, every different file counts as changed by the
  user.
- Another version of the loader is shown, because the launcher needs it. The next Play
  [installs it](launchers.md#loaders) when it can.
- An update stays on the same Minecraft version. A release for another one must be asked for.
