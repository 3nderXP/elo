# Elo landing page

Static project website for [Elo](https://github.com/3nderXP/elo). Plain HTML,
CSS, and vanilla JavaScript — no build step, no bundler, no external runtime
dependency, no analytics.

## Publish with Netlify

This folder is the published root. The production site is
`https://elo-cli.netlify.app/`, with `site/` configured as the publish
directory in the Netlify UI; the repository holds no deploy config, so there is
no `netlify.toml` to keep in sync.

Netlify publishes production from `main`. A merge into `develop` does not change
the live site: open a site-only pull request from `develop` to `main`, with no
tag, as described in `specs/release-management.md`. A pull request may get its
own Deploy Preview URL, which is not the canonical one.

`canonical`, `og:url` and the social image URLs are absolute and pinned to the
production host. A custom domain means changing the host in six places in
`index.html` (canonical, `og:image`, `og:image:secure_url`, `og:url`,
`twitter:image` and the JSON-LD `image`).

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
├── .nojekyll
└── assets/
    ├── css/style.css
    ├── fonts/{monocraft.woff2,OFL.txt}
    ├── i18n/pt-BR.js
    ├── js/{main,i18n,terminal,sound,motion}.js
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
`https://elo-cli.netlify.app/`, matching `<link rel="canonical">` and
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

## Version

Two slots show the CLI version: the navbar chip and the `v…` chip in the hero
terminal. They are one number, written by `scripts/inject-version.py`, which
takes the highest version tag in the repo (`git tag --list 'v*' --sort=-v:refname`)
and refuses anything that is not a version tag. Run it on every release instead
of typing a version into the HTML:

```bash
python3 scripts/inject-version.py            # from the tags
python3 scripts/inject-version.py v1.2.3     # explicit
```

At runtime `initVersion` asks GitHub for the latest release and rewrites every
`[data-repo-version]` slot from that single response, so the navbar and the hero
can never show two different numbers. The `update available · v…` notice is
rendered only when the release is ahead of the version in the HTML, which is the
build-time one; when a fetch fails the notice stays empty and the shipped value
is what the visitor sees. There is no "check unavailable" line — a terminal
block that invents output it did not produce is worse than silence.

## Design system

The site looks like the brand banner: a Minecraft title screen on top, and the
terminal application as a monitor inside that world. Scrolling digs down, from
sky and grass through dirt and stone to deepslate.

- **Pixel art** is original and generated by `scripts/gen-pixel-art.py` with
  fixed seeds. Never add textures or fonts extracted from the game. Edit the
  script and rerun it (needs Pillow) instead of touching the PNG files. The
  exception is `sign.png`, which the script cuts from `banner.png`.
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
  gradients. Clouds and the splash text are the only ambient
  motion, and `prefers-reduced-motion` stops both. Animate `transform` with
  continuous easing, never `steps()` (the caret blink aside): the art is
  pixelated, the frame rate is not.
- **Terminal colors** still come from `internal/tui/theme`: `--grass`,
  `--wood`, `--sky`, `--text`, `--alert`. The `-lit` variants and `--oak` are
  lighter versions for small text on wood.
- **Sections:** each one has its own composition: a sideways tunnel (01), copy
  beside a terminal (02), the relink stage (03), a bento grid (04), a crafting
  recipe (05), a sticky title with answers (06) and a full-height ending (07).
  Do not go back to seven equal panels.
- **Motion:** `assets/js/motion.js`, on self-hosted GSAP, ScrollTrigger and
  Lenis in `assets/vendor/`. It only enhances: the page must stay complete with
  the script blocked, with JavaScript off and under `prefers-reduced-motion`. A
  section is pinned only when it fits between the top bar and the hotbar.
- **Strata:** `.sec--dirt`, `.sec--stone`, `.sec--deep`. Add `.sec--edge` to the
  first section of a new stratum to get the ragged transition.
- **Level:** the number over the XP bar is a visit counter in `localStorage`
  under `elo.level`. It gains one, at most once per page load, when the bar
  fills. The orbs and the chime play only for that gain. It never leaves the
  browser.
- **Hotbar:** the section navigation. Keys 1 to 7 jump to a section, except
  while the live terminal has focus.

## Accuracy rules

The terminal blocks in `index.html` are transcriptions, not illustrations.
Before editing one, read the source it claims to come from and copy the strings
verbatim.

| Block | Source of truth |
| --- | --- |
| Menus and hints of the live terminal | the interface itself, with the words of `internal/i18n` |
| `elo status` output and its columns | the output of the command, in each language |
| Managed folder names | `specs/storage.md` |
| Link states and `ORIGINAL` values | `internal/link`, with the words of `internal/i18n` |
| Commands shown in the example | repository `README.md` |

Run the program to copy its output, with `ELO_LANG=en` and `ELO_LANG=pt`, and an
`ELO_HOME` in a temporary directory. Only paths may change, to the ones of a fictional
user.

### Claims to keep honest

The site is not allowed to describe features the code does not have. These came
up while writing the copy, and each one is a trap:

- **Do not say "atomic switching" or "transactional".** Activation links one
  folder at a time, and `specs/limitations.md` states there is no transaction journal.
  The site says "switching is a relink", which is what actually happens.
- **Do not imply content-addressed storage, dedup, or hardlinks.** They do not
  exist. Each instance holds real copies; `~/.elo/cache/addons/` stores
  integrity results, not blobs.
- **Do not promise loaders, Java, or Minecraft installs.** `loader` and
  `version` are metadata strings.
- **Do not promise a rollback command.** There is none
  (`specs/limitations.md`).
- **Elo does not replace a launcher, and must not say it does.** It never
  touches profiles, Java, accounts or the game. It relinks five folders
  and a few settings files inside
  an existing `.minecraft`. The pitch is "keep your launcher", not "abandon
  your launcher".

## Positioning

The reference competitors are Prism Launcher, PolyMC and MultiMC. The honest
framing, and the one the code supports:

- a launcher manages the game — Java, versions, accounts, launching;
- Elo manages content inside the folder — mods, resource packs, shaders, config
  and saves;
- the two do not overlap, and Elo does not ask you to give up the launcher.

The differentiators that are actually implemented and therefore safe to claim:
SHA-512 verification of every managed file, recursive dependency resolution, collision
detection that hard-blocks, removal of unused dependencies, and adoption of external
addons without moving them (`internal/addon`); validated `.mrpack` import with SHA-512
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

- The switcher is a `[data-lang]` element; `assets/js/i18n.js` sets
  `document.documentElement.lang` and persists the choice in `localStorage`
  under `elo.lang`.
- First visit follows `navigator.languages`, then falls back to `en`.
- A missing key keeps the English text. Never rename a key without updating
  both `index.html` and every catalog.
- Catalogs are `.js`, not `.json`, so the page also works from `file://`, where
  `fetch` of a local JSON file is blocked by the origin rules.
- `tui.subtitle`, `tui.active`, `sa.fig.out`, and the texts in `terminal.js` are what
  the program shows in that language. Copy them from it, never translate them here.

Adding a language means adding `assets/i18n/<tag>.js` and the `[data-lang]`
link. Nothing else needs to change.

## Interactive terminal

The hero terminal is a live simulation, not a recording. `assets/js/terminal.js` has the
menus of the program in each language. It is a sketch: the program has windows, a
landscape, and the mouse, and only the menus that `OPENS` names exist here.

It runs in two phases, and the order matters:

1. `prompt` — the command line is empty and **the menu is hidden**. Typing fills
   the command; nothing is selectable.
2. `menu` — only after the command is exactly `elo` and Enter is pressed. This
   matches the real entry point, since bare `elo` is what opens the UI. A command in
   `COMMANDS`, such as `elo status`, shows its output instead.

Autoplay starts when the terminal scrolls into view, repeats, and hands over on any key
press. The keys are real: printable characters type into
the prompt, Backspace deletes, Enter opens the menu, and then `↑ ↓ ↵ esc q`, `Home`
and `End` navigate it. Clicking an option works too.

Accessibility: the screen is a focusable `role="listbox"`, each option is a
`role="option"` with `aria-selected`, and `aria-activedescendant` tracks the
cursor, so the interaction is announced rather than purely visual. Under
`prefers-reduced-motion: reduce` autoplay never starts; the terminal renders in
its resting state with the command already entered.

The `80×24` in the title bar is set dressing. The rendered menu is not a real
framebuffer and does not model wrapping.

## Maintaining content

- Section order and copy follow the repository `README.md`. Keep both in sync
  when commands, flags, or supported systems change.
- The authoritative command reference is `specs/cli-contract.md` and
  `elo help`. The site deliberately shows only a few commands, since a full
  table belongs in the README.
- The version strings are written by `scripts/inject-version.py` and refreshed
  at runtime from the GitHub API; see "Version" above.
- Social image URLs are absolute and pinned to the production host. See "Publish
  with Netlify" above for the six places a custom domain would change.
- All tracked text is English, per `specs/development-rules.md`. The one
  documented exception is `assets/i18n/pt-BR.js`: it is a locale catalog, not
  product copy, and it exists so the site and a future multilingual CLI share
  the same key names. `index.html` itself stays English.

