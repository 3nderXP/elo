# Elo landing page

Static project website for [Elo](https://github.com/3nderXP/elo). Plain HTML,
CSS, and vanilla JavaScript — no build step, no bundler, no cookies. The only script
of somebody else is the one that counts visits, described in [Telemetry](#telemetry).

## Publish with Netlify

This folder is the published root. The production site is
`https://elomc.netlify.app/`, with `site/` configured as the publish
directory in the Netlify UI; the repository holds no deploy config, so there is
no `netlify.toml` to keep in sync.

Netlify publishes production from `main`. A merge into `develop` does not change
the live site: open a site-only pull request from `develop` to `main`, with no
tag, as described in `specs/release-management.md`. A pull request may get its
own Deploy Preview URL, which is not the canonical one.

`canonical`, `og:url` and the social image URLs are absolute and pinned to the
production host, and so are `hreflang`, the JSON-LD, `robots.txt`, `sitemap.xml`, and
`PRODUCTION` in `analytics.js`. A custom domain means changing the host in all of them, which
`grep -rn elomc.netlify.app site` lists, and writing the translations again.

## Local preview

Any static file server works:

```bash
python3 -m http.server --directory site 8080
```

Then open <http://localhost:8080>.

Opening `site/index.html` directly from disk also works, since every asset path
is relative. The GitHub release lookup in `assets/js/main.js` uses the public
REST API, fails silently offline, and never blocks rendering.

## Structure

```text
site/
├── index.html
├── pt-br/index.html   # written by a script, never by hand
├── robots.txt, sitemap.xml
├── .nojekyll
└── assets/
    ├── css/{style,end}.css
    ├── fonts/{monocraft.woff2,OFL.txt}
    ├── i18n/pt-BR.js
    ├── js/{theme,main,i18n,terminal-text,terminal,sound,board,motion,analytics}.js
    ├── vendor/{gsap,ScrollTrigger,lenis}.min.js
    └── img/   # brand icons, social card and generated pixel art
```

`assets/img/` holds optimized copies of `assets/branding/`, because files
outside the published root are not served by Netlify. Regenerate them after a
brand change:

```bash
convert assets/branding/shortcut-icon.png -resize 512x512 -strip -colors 128 \
  site/assets/img/icon.png
convert site/assets/img/icon.png -resize 180x180 -strip -colors 128 \
  site/assets/img/apple-touch-icon.png
convert site/assets/img/icon.png -resize 32x32 -strip -colors 64 \
  site/assets/img/favicon.png
```

### Link preview banner

`og:image` and `twitter:image` point at `og-banner-<version>-<hash>.jpg`, a
2400x1260 render of `scripts/og-banner.html`. Never edit the image: change the
template, or the page it reads from, and run

```bash
./scripts/og-banner.sh          # needs Firefox and ImageMagick
./scripts/og-banner.sh --force  # after a change in style.css or the pixel art
```

The template uses the site stylesheet and takes title, splash, version, install
command and host from `index.html`. The script also updates the social tags and
deletes the previous file. The name changes with the content because Discord,
WhatsApp and X cache previews by URL. The hash covers the filled template only,
so a `--force` render keeps its name.

`.github/workflows/og-banner.yml` does this on every stable release and on
template changes, and opens a pull request against `develop`.

Image URLs in the social tags are **absolute** and hardcoded to
`https://elomc.netlify.app/`, matching `<link rel="canonical">` and
`og:url`. Crawlers resolve relative paths inconsistently, so a relative
`og:image` is the most common reason a preview renders without an image. See
"Publish with Netlify" above for the full list of places the host appears.

`twitter:site` and `twitter:creator` both carry `@3nderXP`, the account that
maintains the project. They are the only Twitter-specific tags besides the card
type, the text and the image; keep the handle in sync with the account and do not
invent a handle for a platform the project does not use.

The ASCII wordmark in `index.html` is the byte-exact content of
`assets/branding/elo.asc`. Replace it mechanically; leading and trailing spaces
are structural. `scripts/inject-ascii.py` rewrites every `data-ascii-logo` slot
from that source, so run it after a brand change instead of hand-editing the
copies:

```bash
python3 scripts/inject-ascii.py
```

### Wall of contributors

`scripts/gen-contributors.py` writes the people between the `people:start` and `people:end`
marks of `index.html`, and their pictures in `assets/img/people/`. Who opened an issue counts
too. Bots and language models are left out, and so are issues with the label `invalid`. A
workflow runs it each week and opens a pull request when something changed. `main.js` only
changes the order at each visit, so the wall also works without it.

The wall is the last section, after the installation, because it asks for something else: who came
to install must not have to choose between two invitations. It is where who got to the end of the
page finds how to help. With ten people or more, a row of small faces can go below the install
command, as a proof that others trust Elo; with fewer, it would say the opposite.

A person who does not want to be there goes to `LEFT_OUT` in the script.

Two frames are special, on the same wall. `CREATOR` has a synthwave one, after the portfolio of
its owner. The `CHAMPIONS` are the people with the most commits and issues closed as completed,
and need at least `LEAST`. The script chooses them again at each run. Their art comes from
`scripts/gen-portrait-frames.py`, drawn around a portrait of 40x40 in a canvas of 80x80, and is
the same in both themes.

## Version

Two slots show the CLI version: the navbar chip and the title of the first window in the
hero terminal. They are one number, written by `scripts/inject-version.py`, which
takes the highest version tag in the repo (`git tag --list 'v*' --sort=-v:refname`)
and refuses anything that is not a version tag. Run it on every release instead
of typing a version into the HTML:

```bash
python3 scripts/inject-version.py            # from the tags
python3 scripts/inject-version.py v1.2.3     # explicit
```

Then write the translations again, as in [Languages](#languages).

At runtime `initVersion` asks GitHub for the latest release and rewrites every
`[data-repo-version]` slot from that single response, so the navbar and the hero
can never show two different numbers. When the request fails, the version in the HTML stays.

## Design system

The site looks like the brand banner: a Minecraft title screen on top, and the
terminal application as a monitor inside that world. Scrolling digs down, from
sky and grass through dirt and stone to deepslate.

- **Themes:** the Overworld is the light theme and the End is the dark one, as in the
  program. `style.css` has the whole layout and the colors of the Overworld, and `end.css`
  only gives other values to the variables in `:root`. Never write a color or an image of
  the world directly in a rule: make it a variable, with a value in both files. The page
  follows the system, light when there is no preference, and works that way without
  JavaScript. The button in the top bar changes the theme, and `theme.js` keeps the choice in
  `localStorage` under `elo.theme`. It loads before the first paint, so it must stay small.
- **Pixel art** is original and generated by `scripts/gen-pixel-art.py` with
  fixed seeds. Never add textures or fonts extracted from the game. Edit the
  script and rerun it (needs Pillow) instead of touching the PNG files. The
  exception is `sign.png`, which the script cuts from `banner.png`. The art of the End is
  in `img/end/`, with the same file names.
- **Icons** are 16x16 drawings in `ICONS`, in the same script. The light comes from the top left,
  and the outline is the darkest tone of each material. Solid cubes have the three-quarter view of an
  inventory slot, chests, signs and screens are seen from the front, and tools lie on the diagonal.
  An icon means one thing on the whole page: the ender chest is the backup, the barrier is a
  refusal, the spyglass is a check of the files. To add one, draw it at the end of `ICONS` and give
  its place to `--icon` in `style.css`. `--size` is always a multiple of 16px.
- **Scale:** art is drawn at integer multiples (3x for the world, 2x or 3x for
  icons) with `image-rendering: pixelated`.
- **Kit:** `.panel` (planks in a stone frame), wells (`.block`, `.def`,
  `.steps li`...), `.slot` and stone buttons (`.btn`, `.copy`...).
- **Windows:** `.win` with a `.win__bar`, or `.term` with a `.term__bar`. The
  `.ctl` buttons are mac traffic lights on the right, GNOME style. Every popup,
  alert and toast uses them, and every button must do something: minimize,
  maximize or close. No decorative controls.
- **Sound:** `assets/js/sound.js` synthesizes every effect with Web Audio. No
  samples, least of all from the game. Sound only answers a user action, never
  autoplay (the terminal tour is silent). The XP chime is triggered by scroll,
  so it stays quiet until the visitor has clicked or typed. The top bar toggle persists the
  choice in `localStorage` under `elo.sound`. `LEVEL` in that file is a measured
  loudness match: remeasure it when an effect changes.
- **Type:** `--pixel` (Monocraft, self-hosted subset, OFL in
  `assets/fonts/OFL.txt`) for headings, labels and buttons. `--mono` for prose
  and everything inside a terminal, where legibility and alignment matter.
- **Edges:** square corners, hard bevels, no blur, no glassmorphism, no smooth
  gradients. Clouds, the splash text, and the special frames of the wall are the only ambient
  motion, and `prefers-reduced-motion` stops them. Animate `transform` with
  continuous easing, never `steps()` (the caret blink aside): the art is
  pixelated, the frame rate is not.
- **Change of language:** `board.js` turns the letters on the screen like an airport board, and
  `sound.js` knocks at the same moments. It only changes letters, and the fonts give all of them
  the same width, so the layout never moves. Text that a screen reader announces is left alone,
  and `prefers-reduced-motion` shows the new words at once.
- **Terminal colors** still come from `internal/tui/theme`: `--grass`,
  `--wood`, `--sky`, `--text`, `--alert`. The `-lit` variants and `--oak` are
  lighter versions for small text on wood. A test in `internal/tui/theme` compares both
  stylesheets with the themes of the program.
- **Sections:** each one has its own composition: a sideways tunnel (01), a table
  that compares (02), the relink stage (03), a bento grid (04), a crafting
  recipe (05), a sticky title with answers (06) and a full-height ending (07).
  Do not go back to seven equal panels.
- **Relink stage:** a circuit made of `.wire` elements, with no SVG, so the pixels never
  stretch. `motion.js` sets `data-step`, and CSS has the animations: gold carries the
  original files to the backup and back, and the color of the active instance runs from its
  block and lights the lamp of each folder. Keep one shared trunk; a line for each folder
  becomes a tangle. While pinned, each step takes its `STEP_SCROLL` pixels, and the
  animations follow the scroll instead of the clock. Never make the scroll wait for one: the
  scrollbar, the keyboard, and touch pass through, and steps are lost.
- **Motion:** `assets/js/motion.js`, on self-hosted GSAP, ScrollTrigger and
  Lenis in `assets/vendor/`. It only enhances: the page must stay complete with
  the script blocked, with JavaScript off and under `prefers-reduced-motion`. A
  section is pinned only when it fits between the top bar and the hotbar. Pinning is
  `position: sticky` inside a `.hold`, because a section moved by a script shakes while the
  scrollbar is dragged.
- **Strata:** `.sec--dirt`, `.sec--stone`, `.sec--deep`. Add `.sec--edge` to the
  first section of a new stratum to get the ragged transition.
- **Level:** the number over the XP bar is a visit counter in `localStorage`
  under `elo.level`. It gains one, at most once per page load, when the bar
  fills. The orbs and the chime play only for that gain. It never leaves the
  browser.
- **Hotbar:** the section navigation. Keys 1 to 8 jump to a section, except
  while the live terminal has focus.

## Accuracy rules

The terminal blocks in `index.html` are transcriptions, not illustrations.
Before editing one, read the source it claims to come from and copy the strings
verbatim.

| Block | Source of truth |
| --- | --- |
| Texts of the live terminal | `internal/i18n`, compared by a test there |
| `elo status` output and its columns | the output of the command, in each language |
| Names of the folders | `specs/storage.md` |
| States and values of `YOUR FILES` | `internal/link`, with the words of `internal/i18n` |
| Commands shown in the example | repository `README.md` |

Run the program to copy its output, with `ELO_LANG=en` and `ELO_LANG=pt`, and an
`ELO_HOME` in a temporary directory. Only paths may change, to the ones of a fictional
user.

### Claims to keep honest

The site is not allowed to describe features the code does not have. These came
up while writing the copy, and each one is a trap:

- **Do not say "atomic switching" or "transactional".** Activation links one
  folder at a time, and `specs/limitations.md` states there is no transaction journal.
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
  game.** Section 05 suggests them by the rules of `specs/launchers.md`, with the address of their own
  site. Check the addresses before each publication.
- **Do not say that Elo manages the mods of a Minecraft server.** It runs on a server, over SSH, but
  takes care of the folder of who plays.
- **Do not imply content-addressed storage, dedup, or hardlinks.** They do not
  exist. Each instance holds real copies; `~/.elo/cache/addons/` stores
  integrity results, not blobs.
- **Do not promise loaders, Java, or Minecraft installs.** `loader` and
  `version` are metadata strings.
- **Do not promise to undo everything.** Only changes of addons and modpacks can be undone,
  the last five of each instance. An activation and a world cannot
  (`specs/limitations.md`).
- **Do not say that an update never breaks anything.** Elo shows what the mods say about
  themselves, and some say nothing.
- **Elo does not replace a launcher, and must not say it does.** It never
  touches profiles, Java, accounts or the game. It relinks five folders
  and a few settings files inside
  an existing `.minecraft`. The pitch is "keep your launcher", not "abandon
  your launcher".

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
| Action | Paste one command |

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
| 07 install | "I will try it" |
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
  and also when another launcher is the better choice.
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
- **Humor is welcome, and never explains.** A joke may close a text, as in the card of the hardcore
  mode, but who does not get it still understands the feature.
- **One test:** read each title alone. If a friend who plays would ask "and what does that mean?",
  write it again.

## Positioning

The reference competitors are Prism Launcher, PolyMC and MultiMC. The honest
framing, and the one the code supports:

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

## Languages

English is the source language and lives inline in `index.html`, so the page is
complete with JavaScript disabled. Translations are catalogs under
`assets/i18n/<tag>.js` that register into `window.ELO_I18N[tag]`.

| Attribute | Applies to |
| --- | --- |
| `data-i18n` | `innerHTML` of the element |
| `data-i18n-aria-label` | `aria-label` of the element |
| `data-i18n-content` | `content` attribute, for `<meta name="description">` |

Each translation also has an address of its own, such as `/pt-br/`, because a search engine
reads one language at each address and never sees the words that JavaScript puts in place.
That page is a copy of `index.html` with the words of the catalog. After a change in the page or
in a catalog, write it again; CI fails when it is out of date:

```bash
python3 scripts/gen-translations.py
```

- The switcher is a `[data-lang]` element; `assets/js/i18n.js` sets
  `document.documentElement.lang` and persists the choice in `localStorage`
  under `elo.lang`.
- At `/`, the first visit follows `navigator.languages`, then falls back to `en`, and the
  language changes in place. A translated page always keeps the language of its address, and
  its switcher is a link to the other page.
- A missing key keeps the English text. Never rename a key without updating
  both `index.html` and every catalog.
- Catalogs are `.js`, not `.json`, so the page also works from `file://`, where
  `fetch` of a local JSON file is blocked by the origin rules.
- The words of the program inside `tui.*`, `sa.fig.out`, and `terminal-text.js` are what it
  shows in that language. Copy them from it, never translate them here.

Adding a language means adding `assets/i18n/<tag>.js`, the `[data-lang]` link, its folder in
`FOLDERS` of `gen-translations.py`, and its address in `hreflang` and `sitemap.xml`.

## Search engines

- The title and the description use the words that people search for: mod manager, modpack,
  Minecraft, Linux, macOS. The name alone finds nothing, because "Elo" means many other things.
- `canonical`, `hreflang`, and `sitemap.xml` tell the same addresses. Change them together.
- The JSON-LD describes the program with facts only. Never add a rating or a review that does not
  exist.
- The site is in Google Search Console, which shows the searches that bring people. Look there
  before changing the title or writing a new page. The `google-site-verification` tag proves who
  owns the site and must stay.

## Telemetry

`analytics.js` counts visits with [PostHog](https://posthog.com/tutorials/cookieless-tracking), to
know where people come from, what they read, and if they copy the install command. The program
itself sends nothing.

- Without cookies and without anything saved in the browser. PostHog counts people with a hash
  that changes every day, so nobody is followed from one day to another. There are no profiles and
  no recordings of the screen.
- Only at the production address, and never when the browser asks for privacy with
  [Global Privacy Control](https://globalprivacycontrol.org/).
- It loads after the page, which works the same without it.
- To not count your own visits, open the site once with `?eu=1` in each browser. `?eu=0` counts
  them again. This choice is the only thing that it saves.

Beside the automatic events (visits, clicks, heatmap, and loading times):

| Event | When | Properties |
| --- | --- | --- |
| `install_copy` | the install command was copied, which is the goal of the site | `place`, `way` |
| `command_copy` | another command was copied | `command`, `way` |
| `section_view` | a section stayed on the screen for one second | `section` |
| `question_open` | an answer of the FAQ was opened | `question`, `text` |
| `terminal_use` | somebody took over the terminal of the hero | |
| `github_click` | a link to GitHub was opened | `page`, `place` |
| `language_change` | another language was chosen | `to` |

All of them have `language`, the one on the screen. A new event needs a line here.

## Interactive terminal

The hero terminal is a live simulation, not a recording. It is a sketch of the program:
the same windows, words, colors, and keys, with two made-up instances. Nothing in it
touches the computer of the visitor.

- `terminal-text.js` has the words of the program in each language.
- `terminal.js` keeps the state (pages, dialogs, instances) and draws the whole screen again
  after each key or click. A page returns its title, hint, and body, and `area()` says what
  Tab and the arrows can reach. The `.app` rules in `style.css` give it the look.
- What needs the real program, such as a search in Modrinth, calls `onlyInProgram`, and the
  line below the terminal says so. Never invent a result for it.

It starts in the shell, where `elo` opens the program and `elo status` shows its output.
`TOUR` plays when the terminal scrolls into view, repeats, and hands over on any key or
click. The theme and the language in the settings are the ones of the page, and the `t` key
changes the theme as in the program.

Accessibility: the screen is one focusable `role="application"`, and a live region announces
the selected item. Tab only stays inside after the visitor has used another key there, so
the keyboard is never trapped. Under `prefers-reduced-motion: reduce` the tour never starts,
and the program is already open. Without JavaScript, the HTML shows its first window.

The `80×24` in the title bar is set dressing: the screen is made of HTML elements, not of
terminal cells.

## Maintaining content

- Section order and copy follow the repository `README.md`. Keep both in sync
  when commands, flags, or supported systems change.
- The authoritative command reference is `specs/cli-contract.md` and
  `elo help`. The site deliberately shows only a few commands, since a full
  table belongs in the README.
- The version strings are written by `scripts/inject-version.py` and refreshed
  at runtime from the GitHub API; see "Version" above.
- Social image URLs are absolute and pinned to the production host. See "Publish
  with Netlify" above for the places that a custom domain would change.
- All tracked text is English, per `specs/development-rules.md`. The one
  documented exceptions are the catalog `assets/i18n/pt-BR.js` and the page written from it,
  `pt-br/index.html`. `index.html` itself stays English.

