# Interactive interface

The interface looks like the website: a Minecraft landscape with the windows of a
small operating system over it.

```text
internal/tui/theme     colors, by purpose
internal/tui/widget    window, button, list, table, dialog, toast, progress
internal/tui/scene     the landscape
internal/tui/desktop   position, focus, and controls of the windows
internal/tui/gallery   every widget with sample content, for developers
```

See every widget and theme with `go run ./cmd/elo-gallery`. It is not part of the
installed program.

## Themes

- `Overworld` is the default and uses the colors of `site/assets/css/style.css`. A
  test fails when they differ.
- A new theme is one definition in `themes.go`, added to `All`. Text must have a
  contrast of at least 4.5 to 1, which a test verifies.
- Widgets use colors by purpose, such as `Accent` or `Alert`, never a fixed color.
- Terminals with 16 colors use a palette of their own, and the landscape is hidden
  below 256 colors.

## Widgets

- A widget receives its size, colors, and text. It has no text of its own, because
  text comes from `internal/i18n`.
- Focus and selection are also shown with symbols, so `NO_COLOR` hides nothing.
- Everything that can be clicked can also be done with the keyboard.
- Windows have a title bar with minimize, maximize, and close on the right, and the
  controls always work. Dialogs and toasts have only close.
- A widget that reacts to the mouse returns its targets with its text. Containers
  move the targets together with the content.
- Measure text with `lipgloss.Width`, never `len`.

Before a pull request that changes the look, check the gallery in every theme, in
an 80 by 24 terminal, and with `NO_COLOR=1`.
