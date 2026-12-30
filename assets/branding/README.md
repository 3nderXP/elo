# Elo branding assets

- `banner-frame.png`: compact primary repository banner; preserves the framed
  logo, chest, and Tux without relying on a wide background crop.
- `banner.png`: full promotional hero for release posts and social previews.
- The website social card is not stored here: it is website-only artwork,
  rendered from `scripts/og-banner.html`.
- `video.jpg`: picture of the video of Elo, for the README, which links it to YouTube.
- `logo.png`: standalone wordmark for compact placements, avatars, and future
  graphical surfaces where the full frame would be too dense.
- `elo.asc`: terminal wordmark, embedded in the program and shown in the main menu
  when the terminal has enough space.
- `shortcut-icon.png`: application-menu icon installed with Linux desktop and
  macOS application shortcuts.
- `shortcut-icon.ico`: the same icon for the Start menu of Windows, in sizes from 16 to 256 pixels.
  Make it again when the other one changes:

  ```bash
  convert assets/branding/shortcut-icon.png -define icon:auto-resize=256,128,64,48,32,24,16 \
    assets/branding/shortcut-icon.ico
  ```

Keep runtime code independent of PNG rendering. Terminal presentation must use
the ASCII asset and the colors of `internal/tui/theme`.
Leading and trailing spaces in `elo.asc` are structural content. Editors,
formatters, and automated checks must preserve them exactly.
