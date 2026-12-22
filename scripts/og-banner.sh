#!/usr/bin/env bash
#
# Render the link preview banner (og:image / twitter:image) from
# scripts/og-banner.html. Title, splash, version, install command and host are
# read from site/index.html; headless Firefox takes the screenshot.
#
# The file name carries the version and a hash of the filled template, so
# Discord, WhatsApp and X fetch the new image instead of their cached one. The
# tags in index.html are pointed at the new file and the old one is removed.
#
# Usage: ./scripts/og-banner.sh [--force]
# Needs: ImageMagick (convert) and Firefox (native or flatpak).

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEMPLATE="$ROOT/scripts/og-banner.html"
INDEX="$ROOT/site/index.html"
IMG="$ROOT/site/assets/img"
WIDTH=1200
HEIGHT=630
SCALE=2

die() { printf 'og-banner: %s\n' "$1" >&2; exit 1; }

# slot <attribute>: text of the first element in index.html carrying it.
slot() {
  local value
  value="$(sed -nE "s/.*$1[^>]*>([^<]+)<.*/\1/p" "$INDEX" | head -n 1)"
  [[ -n "$value" ]] || die "no text found for $1 in site/index.html"
  printf '%s' "$value"
}

TITLE="$(slot 'data-i18n="hero.t1"')"
SPLASH="$(slot 'data-i18n="hero.splash"')"
VERSION="$(slot 'data-repo-version')"
INSTALL="$(slot 'class="block__cmd"')"
HOST="$(sed -nE 's#.*rel="canonical" href="https://([^/"]+).*#\1#p' "$INDEX")"
[[ -n "$HOST" ]] || die "no canonical host in site/index.html"
[[ "$VERSION" =~ ^v[0-9][0-9A-Za-z.-]*$ ]] || die "unexpected version: $VERSION"

HTML="$(<"$TEMPLATE")"
# Quoted replacements: an unquoted & would expand to the match in bash 5.2+.
HTML="${HTML//'{{title}}'/"$TITLE"}"
HTML="${HTML//'{{splash}}'/"$SPLASH"}"
HTML="${HTML//'{{version}}'/"$VERSION"}"
HTML="${HTML//'{{install}}'/"$INSTALL"}"
HTML="${HTML//'{{host}}'/"$HOST"}"
HTML="${HTML//'{{scale}}'/"$SCALE"}"

HASH="$(printf '%s' "$HTML" | git hash-object --stdin | cut -c1-7)"
NAME="og-banner-$VERSION-$HASH.jpg"

if [[ -s "$IMG/$NAME" && "${1:-}" != "--force" ]]; then
  echo "up to date: site/assets/img/$NAME"
  exit 0
fi

command -v convert >/dev/null 2>&1 || die "ImageMagick (convert) not found"
if command -v firefox >/dev/null 2>&1; then
  FIREFOX=(firefox)
elif flatpak info org.mozilla.firefox >/dev/null 2>&1; then
  FIREFOX=(flatpak run org.mozilla.firefox)
else
  die "Firefox not found"
fi

# Flatpak Firefox only sees a few home folders; Downloads is one of them.
BASE="${XDG_DOWNLOAD_DIR:-$HOME/Downloads}"
mkdir -p "$BASE"
WORK="$(mktemp -d "$BASE/.elo-og-banner.XXXXXX")"
trap 'rm -rf "$WORK"' EXIT

mkdir "$WORK/profile"
cp -r "$ROOT/site/assets" "$WORK/assets"
printf '%s\n' "$HTML" >"$WORK/banner.html"

timeout 90 "${FIREFOX[@]}" --headless --new-instance --profile "$WORK/profile" \
  --window-size="$((WIDTH * SCALE)),$((HEIGHT * SCALE))" \
  --screenshot "$WORK/banner.png" "file://$WORK/banner.html" >/dev/null 2>&1 || true
[[ -s "$WORK/banner.png" ]] || die "Firefox produced no screenshot"

convert "$WORK/banner.png" -resize "$((WIDTH * SCALE))x$((HEIGHT * SCALE))!" -strip \
  -quality 82 -sampling-factor 4:2:0 -interlace JPEG "$WORK/$NAME"

find "$IMG" -maxdepth 1 -name 'og-banner-*.jpg' -delete
mv "$WORK/$NAME" "$IMG/$NAME"
sed -i.bak -E "s#assets/img/og-banner-[^\"]*\.jpg#assets/img/$NAME#g" "$INDEX"
rm -f "$INDEX.bak"

echo "rendered: site/assets/img/$NAME"
