# Interactive interface

The interface looks like the website: a Minecraft landscape with the windows of a
small operating system over it.

```text
internal/tui           the application: windows, forms, questions, and input
internal/tui/theme     colors, by purpose
internal/tui/widget    window, button, list, table, dialog, form, toast, progress
internal/tui/scene     the landscape
internal/tui/desktop   position, focus, and controls of the windows
internal/tui/gallery   every widget with sample content, for developers
```

See every widget and theme with `go run ./cmd/elo-gallery`. It is not part of the
installed program.

`elo` without arguments opens the application in a terminal. It has a menu, the
instances (create, activate, deactivate, remove), and the status of the links. The
first run asks for the Minecraft directory.

## Application

- `operations.go` is the only file that calls the core. Each operation is a Bubble
  Tea command, so it runs outside the main loop, and answers with a message:
  `asked` waits for the user, `finished` and `failed` tell the result.
- During an operation the interface ignores every key except `ctrl+c` and shows that
  it is working. Interrupting is safe because the core continues or undoes what
  was started.
- A `panel` is the content of a window. An `overlay` is a question or form that takes
  all the input. Both answer input with a `response`, and only `App` acts on it.
- A destructive question starts with the focus on cancel.
- A form stays open, with what was typed, until its operation succeeds.
- The lists are read again when the terminal gets the focus, because files change
  outside of Elo.
- Windows overlap in small terminals and are side by side from 104 by 29 on.
- Tests press keys and click on the real application over the real core, in
  temporary directories. They look for text on the screen and for files on disk.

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
