# Interactive interface

The interface looks like the website: a Minecraft landscape with the windows of a
small operating system over it.

```text
internal/tui           the application: windows, forms, questions, and input
internal/tui/theme     colors, by purpose, and what each landscape has
internal/tui/widget    window, button, tabs, list, table, cards, grid, options, dialog, form
internal/tui/scene     draws the landscape
internal/tui/terrain   shapes of the ground
internal/tui/desktop   position, size, focus, and controls of the windows
internal/tui/motion    animation of areas of the screen
internal/tui/gallery   every widget with sample content, for developers
internal/tui/concept   sketch of the next interface, until the program has it
```

See every widget and theme with `go run ./cmd/elo-gallery`, and the sketch of
[#216](https://github.com/3nderXP/elo/issues/216) with `go run ./cmd/elo-concept`. They are not part of the
installed program. The sketch is where the design is decided: this file only describes what the program has.

`elo` without arguments opens the application in a terminal. The first run opens the setup
guide.

## Frames

`internal/tui/widget/frame.go` draws every frame. Its material tells what a window is for:

- `Banner`, for the menu and the window, follows `assets/branding/banner-frame.png`: thin
  stone with a dark outline, held by corners of wood. The corners are larger than the stone
  and carved, with light from above and from the left, which gives depth.
- `Wood` is a board, for dialogs.
- `Stone`, for notices, is thin and has no title bar, because a heavy frame hides a short
  text.

Windows with fewer than 32 rows have thinner stone below, with a lower corner that is still
whole. Very narrow ones have no corners. Each theme has its own wood.

## Any terminal

- Everything works with the keyboard alone. The focus has a symbol besides its color, for
  terminals without colors.
- Below 48×16 the interface asks for a larger terminal, and ignores every key except
  `ctrl+c`, because the user would not see what they do.
- The terminal goes back to normal after `ctrl+c`, a signal, a closed connection, or a
  defect. A defect prints its details and asks the user to report it.
- Over SSH and inside tmux, colors follow what the terminal announces.

## Experience

The goal is to feel like a native program, and to guide the future GUI.

- **Home** is the title screen: the main menu, alone, and which instance the game is
  using, with its icon. A line below the menu says what is inside the focused item. It is the first item of the menu, and opens the
  instance in the window, which grows from there while the menu stays behind. It is part of the background and has no window controls.
- **Instances** is the library: what adds instances is above, the instances are tiles,
  and the selected one is beside them with what can be done to it. `enter` opens it.
  An instance can also start as a copy of the current Minecraft, which shows what it found, or
  of another instance, from its page. The page also exports the instance, and first asks who the
  file is for, because that decides what goes in it.
  The page of an instance also updates its addons and its modpack, looks for problems, recognizes
  files added by hand, and undoes the last change. Only what has something to work with shows.
- **Lists of results**, such as updates and problems, are dialogs with a table, the details of
  the selected row below it, and the buttons that work for that row. In a list where several rows
  can be chosen, `space` or a click marks one, and the button counts them.
- **Addons** has a tab for each kind, the search, and the instance that receives them.
- **Setup guide** is a window with one question at a time. A choice shows at once, such as
  a theme, but leaving the guide undoes it. It offers the launchers and the folders that Elo
  found, then another one, and then none; see [launchers.md](launchers.md). Who chooses another
  one reads what to look for in that system. Elo only suggests a launcher when there is just one,
  because any other suggestion is a guess. It asks about the
  [title bar of the terminal](runtime.md#the-title-bar) only when the chosen terminal can hide it.
- **Settings** has everything that applies to all of Elo: appearance, which versions of addons
  are offered, what each instance has for itself, the Minecraft directory with the state of its links,
  how Elo works on this computer, and what Elo is. A choice applies at once. The one about the title bar
  of the terminal is in the appearance, for who has a shortcut to change. Only a new window can follow it,
  so it comes with [an offer to open Elo again](runtime.md#the-title-bar).
- **System**, in the settings, has what Elo does after Play and the terminal of the shortcut, and the
  buttons that update Elo, open the setup guide, and uninstall. Who has no installation to change sees
  only the first choice and the guide. A terminal that Elo does not know, there or in the guide, is
  [tested](runtime.md#terminals-that-elo-does-not-know): a progress window while it opens, and a question
  about what the user saw. When the terminal is no longer installed, a notice says it every time that Elo
  opens. **About** only tells what Elo is, and changes nothing.
- **Secret code** is the small button with a `✦` at the end of the menu, like the ones with only an
  icon in the title screen of the game. It has no label, because few people have a code: the
  symbol has the color of the selection and twinkles now and then, and the line below the menu says
  what it is. What it opens is a surprise, so no page of the settings mentions it. See
  [gifts.md](gifts.md).
- **A new version** of Elo is looked for every time that the interface opens, in the background.
  While one waits, the menu has its name in the alert color above the button that installs it,
  and in the title. It stays until the update, at every size and also without internet. A notice
  shows only over an open window, which hides the menu. A search that fails says nothing.
  The future GUI ([#62](https://github.com/3nderXP/elo/issues/62)) follows this rule.
- **The window** is one, and everything opens inside it. The sidebar goes to a section,
  and has only symbols below 100 columns. The title tells the way, such as
  `Instances › fabric`. `esc` returns one page, and closes the window at the first one.
  It has minimize, maximize, and close, moves by the title bar, resizes by any edge, and
  maximizes with a double click. When the terminal changes, a window that the user moved or resized
  follows it, and has its own size again when the terminal does.
- **Dialogs** open over the window only for what interrupts: a question, a form, progress,
  or a problem. They have only close. Never open another window for a page. A short message is
  centered, and one with paragraphs or a list is aligned to the left.
- The window grows from the button that opened it and returns to it when closed, so it
  is clear where it came from. What leaves disappears as soon as it arrives: the end of a spring is
  smaller than a cell, and a window that waits for it looks frozen. The clouds move slowly, and rest while the terminal does
  not have the focus or a window hides them. The settings turn every animation off, and
  `ELO_MOTION=off` does it for one run.
- The window covers almost the whole screen, and all of it below 100 columns. Pages are
  divided into areas with titles. The area with the focus has another color and `▸`. A
  page below 70 columns shows one area at a time.
- **The details of an addon** have a tree with icons that starts at the addon: what it needs,
  with what those need below them, and who uses it. Each needed addon appears once, as near the
  top as possible, because most mods need the same libraries. `enter` or a click goes to that
  addon in the list. The tree takes the focus as an area of its own, only while it is visible.
  Where a picture does not fit it has only names, and where not even three names fit, the
  users are a line of text.
- The relations come from the provider and from the files of the mods, so they also work without
  internet and for files added by hand. Many mods carry parts of a library in their own file:
  `lineup.MainNeeds` shows the library that the others ask for by name, and not every carrier.
  Reading the files takes longer than the list, so the tree arrives later, and only again when
  a file changed.
- A double click on a row opens it.
- **Every long list can be sorted**: instances, addons of an instance, and results. The order is
  a button on the right of the title of the area, always visible, and the `s` key. It opens one
  menu with every criterion in both directions, and each option says in words what comes first,
  because an arrow alone does not tell which end of a date or a size is up. Equal items follow
  the name. A new order goes to the top of the list, and is remembered.
- The results have one direction only, because the provider sorts them and offers no other. Sorting
  only what already arrived would lie about the rest.
- The search has a filter for the provider only where more than one has what the tab shows, which
  today are the modpacks.
- The search shows what is popular before anything is typed, and loads more results
  while the user scrolls.
- The search marks what the chosen instance already has. Installing it again downloads
  nothing, and the notice says so.
- Long downloads show their progress and can be cancelled, which changes nothing.
- The taskbar has the window and the keys that work at that moment.
- A window shows a list and what the selected item has. Its buttons are only the
  actions that make sense for that item, such as Activate or Deactivate.
- **Play** is the first action of an instance. One window says what an activation asks, which launcher
  opens, and who starts the game: the launcher [by itself](launchers.md#starting-the-game), or the user, with
  the version, loader, and profile to choose there. An instance that is already active
  shows the same, without the activation. After the answer nothing else opens, not even a notice: the
  launcher is in front of Elo by then, and only a problem has something to say. Elo stays open behind it,
  or closes, as the user chose in **Settings, System**. It never minimizes, because the window belongs to
  the terminal, and most of them ignore the request. When the launcher is not
  known yet, Elo asks which one before, and with none it asks for the program. **Settings, Minecraft**
  changes the answer. A launcher that does not see the instances needs
  [a permission](launchers.md#launchers-from-flatpak) first. One that lacks the loader of the instance
  [receives it](launchers.md#loaders) with the same answer, and the window says it and the name to choose.
- Only what is not clear by its name has a tip: the `i` key, the `i` in the title bar, or
  the `i` in a row. The `i` and its hint in the taskbar appear only while the focus is on
  something with a tip. Explain a consequence or a term that the name does not tell, such
  as Activate or Remove unused addons. Never explain an obvious menu, such as Appearance
  or Search. Forms show the tip of the field below it.
- A form with a path has a button that opens the file window of the system, where there is
  one: `zenity` or `kdialog` on Linux, and what comes with macOS and Windows. A path can
  also be typed, or dropped on the terminal, which writes it with quotes or escapes.
- Buttons have half a row of their face above and below the label, so it stays centered,
  and the shadow after it. They are lower only where space is short.
- Addons and instances have icons, drawn with block characters by `picture`. The list
  appears at once with default icons, and the real ones replace them as they arrive.
  Without colors, with the icons off (in the settings or by `ELO_ICONS=off`), or where
  few would fit, it is a list of names.
- The icon of an instance is the image that the user chose, then the one of its modpack,
  and then a block that differs between instances.
- An icon has the largest size of `iconSizes` that fits: the subject of a window has a
  large one, and an item of a list a smaller one. Icons MUST be recognizable, so a list
  shows fewer rows instead of tiny icons.
- Buttons and actions have a symbol from `symbols.go` before the label. Where the labels
  do not fit, only the symbols stay. The same action has the same symbol everywhere, and
  a symbol takes one column, so emojis are not allowed.
- What is under the mouse is brighter. The wheel scrolls what is under the mouse without
  changing the selection, and the scroll bar can be dragged.
- A problem and the button that solves it are in the same place.
- After an action, a notice tells the result and what to do next.

| Keys | Action |
| --- | --- |
| `↑` `↓` `←` `→` `enter` | choose and confirm |
| `tab` `shift+tab` | next and previous area or field, and the sidebar |
| `i` | explain what has the focus, when it has a tip |
| `page up` `page down` | ten rows |
| `esc` | go back or cancel |
| `-` `+` `x` | minimize, maximize, close |
| `shift` + arrows, `ctrl` + arrows | move and resize the window |
| `p` `n` `o` `a` `delete` | play, new, open, activate or deactivate, and remove, in the lists |
| `s` | sort the list |
| `space` | mark a row, in the lists where several can be chosen |
| `t` `?` `q` | theme, help, quit |

## Application

- `App.furnish` makes every panel in the current language. When the language changes, it
  makes them again and the open page stays.
- `operations.savePreferences` writes in order, so an older choice never replaces a newer
  one.
- The program draws only when something changed. Mouse movements over the same target are
  ignored.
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
- `pages.go` has the navigation: `trail` is the pages that the user went through.
- A `panel` is the content of a page. An `overlay` is a question or form that takes
  all the input. Both answer input with a `response`, and only `App` acts on it.
- A destructive question starts with the focus on cancel.
- A form stays open, with what was typed, until its operation succeeds. A list of results
  comes back when the question after it is cancelled.
- When a change of addons was interrupted, Elo offers to undo it as soon as it opens.
- The lists are read again when the terminal gets the focus, because files change
  outside of Elo.
- Animations use the springs of Harmonica in `motion`. There are frames only while
  something moves, and they follow the clock, so a slow terminal skips frames.
- A frame must take less than 16 ms. Check with
  `go test ./internal/tui -run XXX -bench Draw`.
- Tests press keys and click on the real application over the real core, in
  temporary directories. They look for text on the screen and for files on disk.

## Themes

- `Overworld` is the default and uses the colors of `site/assets/css/style.css`, and `End`
  the ones of `end.css`. A test fails when they differ.
- A new theme is one file with its definition and its art, added to `All`. Text must have a contrast
  of at least 4.5 to 1, also with 256 colors, which a test verifies.
- The proportions are the ones of the header of the website. Everything is measured in blocks, and
  about twelve of them fit in the height of any terminal: a tree has four or more, with a trunk
  that shows, and a creature has its size in the game. A pixel of the art is a quarter of a block,
  and becomes more pixels in a bigger terminal.
- Shapes are made of blocks: the top of a tree goes in steps of half a block, and is not round.
  `scene` gives each color a few shades, as the texture of a block has, so the art does not.
- Each theme has a ground with its own shape, and a test fails when two are the same. The shapes are
  in `internal/tui/terrain`: hills, dunes, plateaus, domes, spikes, and islands. Land may also have a
  liquid, a ceiling, and hills behind it.
- Things stand where the ground is level, never on a liquid or partly out of an island, and trunks
  keep some distance. What is nearer comes later in the list, so a creature is not behind a tree.
  Things with a `Room` never overlap, for a landscape where they have similar colors, as the End.
  What is in the sky, behind the hills, takes no place from what is on the ground.
- A creature with `Smaller` art teleports, as the endermen do: it is on the ground, on a land far
  away, or nowhere. Where it is depends only on the breeze, its places never change, and nothing
  else moves when it leaves. Without animations it stays on the ground.
- Each distance makes a creature half as big, but its shape stays whole: it is the same art with
  smaller pixels. Where they would be smaller than the ones of the terminal it has finer art, with
  pixels half as wide, drawn with the blocks of `picture`. What is far is also paler.
- The art is text, one letter for each pixel. It is made for Elo: a mod gives only the idea and the
  colors, never a file, a texture, or a logo.
- Themes that a code opened come from files, are checked when they are read, and stay after the ones
  of the program, in the menu, in the guide, and for `t`.
- The menu of themes shows each one while the user goes through them. The windows hide, so
  the whole landscape is visible, and `esc` goes back to the theme of before.
- Widgets use colors by purpose, such as `Accent` or `Alert`, never a fixed color.
- Terminals with 16 colors use a palette of their own, and the landscape is hidden
  below 256 colors.

## Widgets

- A widget receives its size, colors, and text. It has no text of its own, because
  text comes from `internal/i18n`.
- Focus and selection are also shown with symbols, so `NO_COLOR` hides nothing.
- Everything that can be clicked can also be done with the keyboard.
- Window controls are on the right of the title bar and always work. One row is hard to click, so they
  take half of the frame above them, and its light goes around them.
- What answers to the mouse is exactly what is drawn: neither the area of a target nor its brightness
  goes over what is around it.
- A widget that reacts to the mouse returns its targets with its text. Containers
  move the targets together with the content.
- Measure text with `lipgloss.Width`, never `len`.

Before a pull request that changes the look, check the gallery in every theme, in
an 80 by 24 terminal, and with `NO_COLOR=1`.
