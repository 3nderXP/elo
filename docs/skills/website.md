# Changing the website

Read before any change in `site/`, in the banner, or in the scripts that write them.

## Before editing

- [ ] For the look or the behavior: [website](../specs/website.md).
- [ ] For any text: [text of the website](../specs/website-copy.md), whole. It has the claims that are
  not true, and each one was already written by mistake.
- [ ] For a block of the terminal: run the program, and copy what it shows.

## Changing

- [ ] English goes in `site/index.html`, and Portuguese in `site/assets/i18n/pt-BR.js`, in the same
  change. Portuguese is natural, not literal.
- [ ] Never edit `site/pt-br/index.html`, the banner, the pixel art, or the version by hand. A script
  writes each one.
- [ ] Every asset has a relative path, without `/` at the beginning.
- [ ] A color or an image of the world is a variable, in `style.css` and in `end.css`.
- [ ] A new event of the telemetry gets its line in [Telemetry](../specs/website.md#telemetry).

| After a change in | Run |
| --- | --- |
| `index.html` or a catalog | `python3 scripts/gen-translations.py` |
| the title, the splash, the install command, or `og-banner.html` | `./scripts/og-banner.sh`, and then the translations |
| `assets/branding/elo.asc` | `python3 scripts/inject-ascii.py`, and then the translations |
| the drawings in `gen-pixel-art.py`, or the logo and the icons of the program | `python3 scripts/gen-pixel-art.py` |
| texts of the program in `internal/i18n` | copy them to `terminal-text.js`; `go test ./internal/i18n` compares them |

## Checking

- [ ] `node --check` in each script, one at a time because it only reads the first, and `python3 scripts/gen-translations.py --check`.
- [ ] Open the page in English and in Portuguese, in both themes, and with the width of a phone (360
  pixels): no horizontal scroll, no missing file, and no error in the console.
- [ ] The page is complete without JavaScript and with `prefers-reduced-motion`.

## Local preview

Any static file server works:

```bash
python3 -m http.server --directory site 8080
```

Then open <http://localhost:8080>.

Opening `site/index.html` directly from disk also works, since every asset path
is relative. The GitHub release lookup in `assets/js/main.js` uses the public
REST API, fails silently offline, and never blocks rendering.

## Publishing

A merge into `develop` changes nothing for who visits the site. Netlify publishes `site/` from `main`,
so a publication is a merge of `develop` into `main`, without a tag when the program has no new version
([what counts as a release](release.md#what-counts-as-a-release)). It needs a yes from the user each
time.

1. Open the address of each suggested launcher, as
   [launchers](../specs/launchers.md#suggested-launchers) asks.
2. Open a pull request from `develop` into `main`, named `Release Site: <what changes>`.
3. Look at the preview, `deploy-preview-<number>--elomc.netlify.app`: both languages, `robots.txt`,
   `sitemap.xml`, and the banner. The telemetry is off there.
4. When the checks pass, merge with `gh pr merge <number> --merge`.
5. Open the production address in both languages. On 2026-12-27, Netlify answered `500` to two files in
   the first minute, while it changed the version, and never again. Repeat before saying that something
   is broken.

### Addresses that are written in the site

`canonical`, `og:url` and the social image URLs are absolute and pinned to the
production host, and so are `hreflang`, the JSON-LD, `robots.txt`, `sitemap.xml`, and
`PRODUCTION` in `analytics.js`. A custom domain means changing the host in all of them, which
`grep -rn elomc.netlify.app site` lists, and writing the translations again.

## Images of the brand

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

The ASCII wordmark in `index.html` is the byte-exact content of
`assets/branding/elo.asc`. Replace it mechanically; leading and trailing spaces
are structural. `scripts/inject-ascii.py` rewrites every `data-ascii-logo` slot
from that source, so run it after a brand change instead of hand-editing the
copies:

```bash
python3 scripts/inject-ascii.py
```

## Link preview banner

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
[addresses that are written in the site](#addresses-that-are-written-in-the-site) for the full list of
places the host appears.

`twitter:site` and `twitter:creator` both carry `@3nderXP`, the account that
maintains the project. They are the only Twitter-specific tags besides the card
type, the text and the image; keep the handle in sync with the account and do not
invent a handle for a platform the project does not use.

## Version

Two slots show the CLI version: the navbar chip and the title of the first window in the
hero terminal. They are one number, written by `scripts/inject-version.py`, which
takes the highest stable version tag in the repo (`git tag --list 'v*' --sort=-v:refname`)
and refuses anything that is not a version tag. Run it on every release instead
of typing a version into the HTML:

```bash
python3 scripts/inject-version.py            # from the tags
python3 scripts/inject-version.py v1.2.3     # explicit
```

Then write the translations again, as in [Languages](../specs/website.md#languages).

At runtime `initVersion` asks GitHub for the latest release and rewrites every
`[data-repo-version]` slot from that single response, so the navbar and the hero
can never show two different numbers. When the request fails, the version in the HTML stays.

## Maintaining content

- Section order and copy follow the repository `README.md`. Keep both in sync
  when commands, flags, or supported systems change.
- The authoritative command reference is [the CLI contract](../specs/cli-contract.md) and
  `elo help`. The site deliberately shows only a few commands, since a full
  table belongs in the README.
- The version strings are written by `scripts/inject-version.py` and refreshed
  at runtime from the GitHub API; see [Version](#version).
- Social image URLs are absolute and pinned to the production host. See
  [addresses that are written in the site](#addresses-that-are-written-in-the-site) for the places that a
  custom domain would change.
- All tracked text is English, per [localization](../specs/localization.md). The only
  exceptions are the catalog `assets/i18n/pt-BR.js` and the page written from it,
  `pt-br/index.html`. `index.html` itself stays English.
