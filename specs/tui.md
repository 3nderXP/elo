# Interactive interface

The interface looks like the website: a Minecraft landscape with the windows of a
small operating system over it.

```text
internal/tui           the application: windows, forms, questions, and input
internal/tui/theme     colors, by purpose
internal/tui/widget    window, button, list, table, dialog, form, toast, taskbar, progress
internal/tui/scene     the landscape
internal/tui/desktop   position, size, focus, and controls of the windows
internal/tui/motion    animation of areas of the screen
internal/tui/gallery   every widget with sample content, for developers
```

See every widget and theme with `go run ./cmd/elo-gallery`. It is not part of the
installed program.

`elo` without arguments opens the application in a terminal. The first run asks for
the Minecraft directory.

## Experience

The goal is to feel like a native program, and to guide the future GUI.

- **Home** is the title screen: the main menu, alone, and which instance the game is
  using. It is part of the background and has no window controls.
- **Windows** are popups that the menu opens. They have minimize, maximize, and close,
  move by the title bar, resize by any edge, and maximize with a double click.
  Dialogs and notices have only close.
- A window grows from the button that opened it and returns to it when closed, so it
  is clear where it came from. `ELO_MOTION=off` turns every animation off.
- Windows to work in, such as an instance or the search, cover almost the whole screen
  with a clear margin, and are divided into areas with titles. The area with the focus
  has another color and `▸`. A window below 70 columns shows one area at a time.
- A double click on a row opens it.
- The search shows what is popular before anything is typed, and loads more results
  while the user scrolls.
- Long downloads show their progress and can be cancelled, which changes nothing.
- The taskbar has the windows in use and the keys that work at that moment.
- A window shows a list and what the selected item has. Its buttons are only the
  actions that make sense for that item, such as Activate or Deactivate.
- What is not clear by its name alone has a tip: the `i` key, the `i` in the title bar,
  or the `i` in a row. Forms show the tip of the field below it. New actions need one.
- Buttons have a row above and below the label. They are lower only where space is short.
- Addons and instances have icons, drawn with block characters by `picture`. The list
  appears at once with default icons, and the real ones replace them as they arrive.
  Without colors, with `ELO_ICONS=off`, or where few would fit, it is a list of names.
- A problem and the button that solves it are in the same place.
- After an action, a notice tells the result and what to do next.

| Keys | Action |
| --- | --- |
| `↑` `↓` `←` `→` `enter` | choose and confirm |
| `tab` `shift+tab` | next and previous area, window, or field |
| `i` | explain what has the focus |
| `page up` `page down` | ten rows |
| `esc` | close or cancel |
| `-` `+` `x` | minimize, maximize, close |
| `shift` + arrows, `ctrl` + arrows | move and resize the window |
| `n` `o` `delete` | new, open, and remove, in the lists |
| `t` `?` `q` | theme, help, quit |

## Application

- Only the files that end with `operations.go` call the core. Each operation is a Bubble
  Tea command, so it runs outside the main loop, and answers with a message:
  `asked` waits for the user, `finished` and `failed` tell the result.
- `work` has the operation that is running. Its `watch` delivers the progress one
  message at a time. However the program ends, `work.end` cancels the operation, waits
  for it, and deletes unfinished files. Operations MUST use `work.context`.
- Only the answer of the last load and of the last search counts, because a slow one
  may arrive after a newer.
- During an operation the interface ignores every other key and shows that it is
  working. Interrupting is safe because the core continues or undoes what
  was started.
- `shift+tab` always undoes `tab`.
- A panel with several areas implements `divided`, and one with a text field implements
  `typist`, so letters are typed instead of being shortcuts.
- A `panel` is the content of a window. An `overlay` is a question or form that takes
  all the input. Both answer input with a `response`, and only `App` acts on it.
- A destructive question starts with the focus on cancel.
- A form stays open, with what was typed, until its operation succeeds.
- The lists are read again when the terminal gets the focus, because files change
  outside of Elo.
- Animations use the springs of Harmonica in `motion`. There are frames only while
  something moves, and they follow the clock, so a slow terminal skips frames.
- A frame must take less than 16 ms. Check with
  `go test ./internal/tui -run XXX -bench Draw`.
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
- Window controls are on the right of the title bar and always work.
- A widget that reacts to the mouse returns its targets with its text. Containers
  move the targets together with the content.
- Measure text with `lipgloss.Width`, never `len`.

Before a pull request that changes the look, check the gallery in every theme, in
an 80 by 24 terminal, and with `NO_COLOR=1`.
