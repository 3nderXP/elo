# Text of the website

What the site may say, to whom, and how. The same rules are for the README of the repository, the link
preview banner, and any text that presents Elo. How to change the page is in
[changing the website](../skills/website.md).

## Brief

Every text of the page serves this. A change in the proposition starts here, and then goes to the
page, the social banner, and the README of the repository.

| | |
| --- | --- |
| Who | Plays Minecraft Java with a launcher that uses only one `.minecraft`, such as the official one or Legacy Launcher, and wants more than one modpack. Also who lives in the terminal |
| Problem | Mods of one modpack break the other, and separating them by hand is work. The other launchers ask to start over: another program, and another download of the game |
| Promise | All of the modpacks in the Minecraft and the launcher that the player already has |
| Proof | One game on the disk, a warning before an update breaks something, one button to undo, the original files kept, and everything in the terminal, even over SSH |
| Doubts | Is it another launcher? Is it another game? Can I lose my worlds? Do I have to understand the terminal? |
| Action | Press **Install Elo**, and paste one command |

Each section has one job, and hands over to the next:

| Section | What the reader thinks at the end |
| --- | --- |
| Hero | "I can have many modpacks without changing what I use" |
| 01 why | "That solves what annoys me" |
| 02 compare | "I know when it is for me, and when it is not" |
| 03 instances | "It is simple" |
| 04 safety | "My worlds are safe" |
| 05 requirements | "I already have what it needs" |
| 06 faq | "No doubt is left" |
| 07 install | "I will try it", with the steps of their system |
| 08 community | "There are people here, and I can help too" |

## Voice

Who arrives knows Minecraft, but may never have heard of an instance, a symlink, or Elo. People
have read the page and still asked what makes it better, so:

- **Say what the player gets, and then how.** The title is the result, and the text has the
  situation: "You changed the mods, and the game does not open anymore? Undo the last change." A
  sentence that is only about how Elo is made stays out of the hero and of section 01.
- **Lead with one game.** Using the Minecraft that is already there, without space for a second one,
  comes before warnings and undo, also when the text is about Prism.
- **Answer the question of who compares.** Section 02 says why not to just use another launcher,
  and also when another launcher is the better choice. Elo comes first: it has the first column, and what
  the player gets with it is right after the table. The others are in a list that starts closed, because
  open it made the reader leave knowing more about them than about Elo. The README has the same order.
- **Answer the row, and only the row.** A cell of section 02 that says "Yes" goes on about the same
  question. Pressing Play means starting the game, so it does not explain how to switch modpacks:
  say "choose", and then "play".
- **Catalogs are an open list.** Say "catalogs such as Modrinth": one known name is enough, and the
  page does not read as if they were the only ones. The complete list is in the README of the
  repository. Today mods come only from Modrinth, so the sentence is about mods and modpacks.
- **A plan is called a plan.** Sharing addons between instances (#192) may appear as "in the plans",
  with the link, and never as something that Elo does. If the plan is given up, it leaves the page.
- **Explain a word the first time.** An instance has the mods, worlds and settings of one modpack.
  Never "a separate Minecraft" or "a separate game": the game is only one, and is not in the instance.
- **Never** "content layer", "lock-in", "relink", "setup", or "handler". A link appears only from
  section 03 on, where the drawing shows it. Commands are in the FAQ, for who writes scripts.
- **The systems come at the top.** Who arrives finds out before reading the page that Elo works in their system.
- **Windows asks for an administrator, and the page says it.** The installation does not need one, and opening Elo
  does, because of the links. Never say "without an administrator" about all of Elo, and leave the subject out of the
  hero, where there is no space for both halves. The launcher and the game do not receive these rights. The guide also
  says that the publisher is unknown, until Elo has [a signature](infrastructure.md#signature-on-windows).
- **Say where Elo opens.** It is a terminal window with menus, for the mouse or the arrows, and nobody has to type a
  command. "Windows and buttons" alone promises a native window. The caption of the video, the FAQ, and the guide say
  it, and the hardcore mode is only about commands. "TUI" and "CLI" stay out: say menus and commands.
- **A step says what to press.** The guide is for who never opened a terminal, so each step names the keys of
  that system, and only what is true for most of its users.
- **Humor is welcome, and never explains.** A joke may close a text, as in the card of the hardcore
  mode, but who does not get it still understands the feature.
- **One test:** read each title alone. If a friend who plays would ask "and what does that mean?",
  write it again.

## Positioning

The reference competitors are Prism Launcher, PolyMC and MultiMC, and section 02 also names the ones
in [other programs](#other-programs). The honest framing, and the one the code supports:

- a launcher manages the game — Java, versions, accounts, launching;
- Elo manages content inside the folder — mods, resource packs, shaders, config
  and saves;
- the two do not overlap, and Elo does not ask you to give up the launcher.

The differentiators that are actually implemented and therefore safe to claim:
SHA-512 verification of every managed file, recursive dependency resolution, collision
detection that hard-blocks, removal of unused dependencies, updates with a verdict from what
the mods say that they need, undoing the last changes, and recognition of external
addons without moving them (`internal/addon`, `internal/history`); modpack updates that keep
what the user changed (`internal/modpack`); validated `.mrpack` import with SHA-512
(`internal/modpack`); and `elo status` diagnostics of every link (`internal/link`).

### Other programs

Section 02 and the README tell what each one is the better choice for. A program enters the list with a
merit that Elo does not have, and that was found in its own code or documentation. One without
versions for years does not enter: nobody is helped by it. Checked on 2026-12-27, and again before
a text about them changes:

| Program | Merit | License |
| --- | --- | --- |
| [Prism Launcher](https://github.com/PrismLauncher/PrismLauncher) | game, Java, loaders, and mods in one program | GPL-3.0 |
| [Modrinth App](https://github.com/modrinth/code/tree/main/apps/app) | from the catalog itself, and its ads pay the creators | GPL-3.0 |
| [CurseForge](https://support.curseforge.com/) | modpacks that are only there | closed, and the [terms](https://www.overwolf.com/legal/terms/) forbid to look for the code |
| [ATLauncher](https://github.com/ATLauncher/ATLauncher) | `BackupMode.FULL` copies the whole instance | GPL-3.0 |
| [ferium](https://github.com/gorilla-devs/ferium) | `ferium upgrade`, from Modrinth, CurseForge, and GitHub | MPL-2.0 |
| [packwiz](https://github.com/packwiz/packwiz), [Pakku](https://github.com/juraj-hrivnak/Pakku) | the modpack is text that git compares | MIT, EUPL-1.2 |

- **Updating everything at once is not only of Elo.** Prism, Modrinth App, CurseForge, GDLauncher, and
  ferium do it too. What Elo adds is to leave out what the mods say that would break, and to undo.
- **Open source depends on which one.** CurseForge is closed, and GDLauncher shows its code under the
  Business Source License, which is not an open source license.
- **Undo and warnings depend on which one.** Modrinth App goes back by itself only when an installation
  fails, Prism undoes the deletion of an instance and warns of a missing dependency, and in both an
  older version of a mod is chosen by hand.
- **Elo has no version control.** The history of a modpack in git is of packwiz and Pakku.

## Accuracy rules

The terminal blocks in `index.html` are transcriptions, not illustrations.
Before editing one, read the source it claims to come from and copy the strings
verbatim.

| Block | Source of truth |
| --- | --- |
| Texts of the `elo status` that breaks | `internal/i18n`, compared by a test there |
| `elo status` output and its columns | the output of the command, in each language |
| What `status.js` shows when a link breaks | the output of `elo status` and `elo instances activate`, with the same problem made by hand in a temporary folder |
| Names of the folders | [storage](storage.md) |
| States and values of `YOUR FILES` | `internal/link`, with the words of `internal/i18n` |
| Commands shown in the example | repository `README.md` |

Run the program to copy its output, with `ELO_LANG=en` and `ELO_LANG=pt`, and an
`ELO_HOME` in a temporary directory. Only paths may change, to the ones of a fictional
user.

### Claims to keep honest

The site is not allowed to describe features the code does not have. These came
up while writing the copy, and each one is a trap:

- **Do not say "atomic switching" or "transactional".** Activation links one
  folder at a time, and [limitations](limitations.md) states there is no transaction journal.
  The site says that only the links change, which is what actually happens.
- **Do not say that another launcher lacks something** without checking it in its documentation
  or code. They change often, so section 02 says "depends on which one" when they are not all the
  same. Its marks mean the same in every column, and each column has what it is good for.
- **Do not say that another launcher makes one Minecraft for each instance.** They keep the game
  only once for all of their instances, so an instance of Elo is not smaller than theirs. What is
  true: each launcher downloads a game of its own, and Elo uses the one that is already there.
  Checked in December 2026, in the code or documentation of
  [Prism](https://github.com/PrismLauncher/PrismLauncher/blob/develop/launcher/Application.cpp),
  [Modrinth App](https://github.com/modrinth/code/blob/main/packages/app-lib/src/state/dirs.rs),
  [ATLauncher](https://github.com/ATLauncher/ATLauncher/blob/master/src/main/java/com/atlauncher/FileSystem.java),
  and [GDLauncher](https://gdlauncher.com/docs/runtime-path-vs-app-data). None was found that repeats
  the whole game.
- **Do not present the community launchers as official, or as a way to play without buying the
  game.** Section 05 suggests them by the rules of [launchers](launchers.md#suggested-launchers), with the address of their own
  site. Check the addresses before each publication.
- **Do not say that Elo manages the mods of a Minecraft server.** It runs on a server, over SSH, but
  takes care of the folder of who plays.
- **Do not imply content-addressed storage, dedup, or hardlinks.** They do not
  exist. Each instance holds real copies; `~/.elo/cache/addons/` stores
  integrity results, not blobs.
- **Do not promise Java or Minecraft installs, nor the loader in every launcher.** Play installs Fabric,
  Quilt, Forge, and NeoForge in launchers with only one `.minecraft`. The ones with profiles do it
  themselves ([launchers](launchers.md#loaders)).
- **Do not say that Play always starts the game.** It opens the launcher, and only five of them start the game
  by themselves, when they already have the version ([launchers](launchers.md#starting-the-game)). The
  official one does not.
- **Do not promise to undo everything.** Only changes of addons and modpacks can be undone,
  the last five of each instance. An activation and a world cannot
  ([limitations](limitations.md)).
- **Do not say that an update never breaks anything.** Elo shows what the mods say about
  themselves, and some say nothing.
- **Do not promise output for other programs.** What the commands print is for people. There is no JSON.
- **Do not call a recommended addon a partner**, and say when who makes Elo also helps to make it
  ([recommended addons](addons.md#recommended-addons)).
- **Elo does not replace a launcher, and must not say it does.** It never
  touches Java, accounts or the game, and in the list of installations of a launcher it only adds the
  loader. It relinks five folders
  and a few settings files inside
  an existing `.minecraft`. The pitch is "keep your launcher", not "abandon
  your launcher".
