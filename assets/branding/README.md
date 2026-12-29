# Elo branding assets

- `banner-frame.png`: compact primary repository banner; preserves the framed
  logo, chest, and Tux without relying on a wide background crop.
- `banner.png`: full promotional hero for release posts and social previews.
- The website social card is not stored here: it is website-only artwork,
  rendered from `scripts/og-banner.html`.
- `logo.png`: standalone wordmark for compact placements, avatars, and future
  graphical surfaces where the full frame would be too dense.
- `sign.png`: the sign of the banner in more pixels, a copy of the one that
  `scripts/gen-pixel-art.py` makes for the website. The sketch of the next interface
  (`internal/tui/concept`) shows it, and the program does not.
- `elo.asc`: terminal wordmark, embedded in the program and shown in the main menu
  when the terminal has enough space.
- `shortcut-icon.png`: application-menu icon installed with Linux desktop and
  macOS application shortcuts.

Keep the program independent of PNG rendering while the sketch is not approved.
Terminal presentation must use the ASCII asset and the colors of
`internal/tui/theme`.
Leading and trailing spaces in `elo.asc` are structural content. Editors,
formatters, and automated checks must preserve them exactly.
