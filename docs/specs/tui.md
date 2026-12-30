# Interactive interface

The interface looks like the website: a Minecraft landscape, one window over it, and the hotbar of the
game to go everywhere.

```text
internal/tui           the application: pages, dialogs, focus, and input
internal/tui/theme     colors, by purpose, and what each landscape has
internal/tui/widget    window, frames, scroll bar, tree, notice, and the screen made of blocks
internal/tui/scene     draws the landscape
internal/tui/terrain   shapes of the ground
internal/tui/picture   draws images with block characters
internal/tui/desktop   position, size, and controls of the window
internal/tui/motion    animation of areas of the screen
internal/tui/gallery   the interface over sample instances, for developers
```

See every page and theme with `go run ./cmd/elo-gallery`, which touches no data of the user. It is not
part of the installed program.

`elo` without arguments opens the application in a terminal. The first run opens the setup
guide.

## Who it is for

Somebody who plays, and may never have used a terminal. The goal is to feel like a native program, and to
guide the future GUI ([#62](https://github.com/3nderXP/elo/issues/62)).

- One page has one subject and one main action.
- Everything is reached with the arrows and `enter` alone, or with the mouse alone. No key has to be
  known: the line at the bottom of the window says the ones that work there.
- What is not clear by its name is explained where it is.

## Look

### Colors

`brush.go` is the only place that decides them. A color always means the same. The names below are the ones
of `Overworld`, and each theme has its own:

| Color | Meaning |
| --- | --- |
| green, `Accent` | the main action, only one on each screen, and what is active or done |
| gold, `Selection` | where the user is, and the subject of a page |
| blue, `Structure` | titles of areas |
| orange, `Alert` | what removes, and problems |
| muted text | details that may be skipped |

The focus and the selection also have a symbol, such as `▸`, and the switches have words, so `NO_COLOR`
hides nothing.

### Areas

- A **well** is a dark area that holds what belongs together. A **card** inside of it holds one subject.
  Never divide a page only with a background: what is inside has a margin around it and a padding of its own.
- The distances are constants of `brush.go`. A row is as tall as two columns are wide, so one row and two
  columns are the same distance.
- The main action of a well is at its bottom, always in the same place, and the others are beside or
  below it, smaller.
- The weight of a text comes in this order: the subject, the title of an area, normal text, muted text.

### Buttons and fields

- A button has three rows: half a row of its face above and below the label, and a shadow. One row is hard
  to click. Only the smallest terminals have lower ones.
- What answers to the mouse is exactly what is drawn: neither the area of a target nor its brightness
  goes over what is around it.
- Where the labels of a row do not fit, the least important ones lose theirs first and keep the symbol.
  `symbols.go` has the symbols. The same action has the same one everywhere, and it takes one column, so
  emojis are not allowed.
- **Two opposite options are a switch**, that `enter` and the arrows at the sides change. **Any other choice
  opens a menu** below its field, with every option, as in a website. The arrows never go through options
  that the user cannot see.

### Frames

`internal/tui/widget/frame.go` draws every frame. Its material tells what a window is for:

- `Banner`, for the pages, follows `assets/branding/banner-frame.png`: thin
  stone with a dark outline, held by corners of wood. The corners are larger than the stone
  and carved, with light from above and from the left. The four are equal.
- `Wood` is a board, for dialogs.
- `Stone`, for notices and menus, is thin and has no title bar, because a heavy frame hides a short
  text.

The tabs of a page are part of the title bar, and the open one is part of the page. The logo is drawn by
hand in `signs.go`, after the banner, in several sizes. It never touches the window.

## Any terminal

- Below 48×16 the interface asks for a larger terminal, and ignores every key except
  `ctrl+c`, because the user would not see what they do.
- Below 48 rows the interface is compact, because a common screen of 768 pixels has about 40: smaller logo,
  icons, and cards, with the same content. The window has all the width below 100 columns.
- A page has three columns of areas from 108 columns on, two from 66, and one below. What lost its place,
  such as the details, opens in a dialog with `enter`.
- The terminal goes back to normal after `ctrl+c`, a signal, a closed connection, or a
  defect. A defect prints its details and asks the user to report it.
- Over SSH and inside tmux, colors follow what the terminal announces.
- Where the terminal shows real images, as Kitty and Ghostty do, icons and pictures are images. Elsewhere
  they are drawn with block characters. An image also looks like the game: an icon is reduced to a texture of
  about 16 pixels with hard edges, a photo of somebody to about 32, and a picture of the gallery to squares of
  two pixels or more with fewer colors. The last is for speed too, because Bubble Tea compresses every pixel
  before it draws anything else.

## Pages

- **The hotbar** has the five sections: Home, Instances, Addons, Settings, and Help, with the keys `1` to `5`.
  A window makes it sink to one row with the names, and it rises when the mouse or the focus goes there. The
  progress of a download fills it. `h`, or **Settings, Appearance**, hides the names.
- **Home** is the title screen: the logo, and a window without controls with the instance that the game is
  using, or the last one played, and Play. A new version of Elo has a button there. Who has no instance sees
  the ways to start, each with what it does.
- **Instances** is the library: what adds instances is above, the instances are cards,
  and the selected one is beside them with what can be done to it. `enter` opens it.
- **The page of an instance** has the instance, its addons, and the details of the selected one. What is done
  now and then is in **More**, a dialog with three groups: update, repair, and organize. It says what
  the option with the focus does.
- **Addons** has a tab for each kind, the search, and the instance that receives them.
- **Settings** has a tab for each part: appearance, addons, files, Minecraft, system, and about. A choice
  applies at once. Beside the options is what the one with the focus does, and for the appearance a small
  landscape.
- **Help** has the steps, the keys, the mouse, and the button of the setup guide.
- **About** has what every open project tells: version, license, code, website, news, how to report a
  problem, who makes it, and what it is made with. The addresses open in the browser, or are shown where
  there is none. Who makes it is written in the program, and is [the same as on the
  site](website.md#wall-of-contributors). Who is in the podium there has the place
  here. Everyone has a face while they are at most twelve and fit; otherwise only who created Elo and the podium do, and
  the others are names. The photos come from GitHub when somebody opens the page, and
  characters drawn for Elo are in their place until then, or without internet.

### How it behaves

- **The window** is one, and everything opens inside it. The title tells the way, such as
  `Instances › fabric`. `esc` returns one page, and closes the window at the first one.
  It has minimize, maximize, and close, moves by the title bar, resizes by any edge, and
  maximizes with a double click. When the terminal changes, a window that the user moved or resized
  follows it, and has its own size again when the terminal does.
- **Dialogs** open over the window only for what interrupts: a question, a form, progress,
  or a problem. They have only close. Never open another window for a page.
- The window grows from the button that opened it and returns to it when closed, so it
  is clear where it came from. What leaves disappears as soon as it arrives: the end of a spring is
  smaller than a cell, and a window that waits for it looks frozen. The clouds move slowly, and rest while
  the terminal does not have the focus or a window hides them. The settings turn every animation off, and
  `ELO_MOTION=off` does it for one run.
- **Lists of results**, such as updates and problems, are dialogs with the rows, the details of
  the selected one, and the buttons that work for it. In a list where several rows
  can be chosen, `space` or a click marks one, and the button counts them.
- **The window of problems** has every [way out](addons.md#solving-a-problem) of the row, the best first. Each
  button names the addon or the file that it acts on, because a problem may be about two. Turning off is the main
  one when nothing can be installed. With something marked, the buttons act on it together, with one question, and
  the first row marks everything. The window comes back after an answer or a failure, with what is left after a
  change, and closes when nothing is.
- **Setup guide** is a dialog with one question at a time. A choice shows at once, such as
  a theme, but leaving the guide undoes it. It offers the launchers and the folders that Elo
  found, then another one, and then none; see [launchers.md](launchers.md). Who chooses another
  one reads what to look for in that system. Elo only suggests a launcher when there is just one,
  because any other suggestion is a guess. It asks about the
  [title bar of the terminal](runtime.md#the-title-bar) only when the chosen terminal can hide it.
- **The menu of themes** in the settings shows each one only in the small landscape beside it, and Elo changes
  when the user chooses. In the guide each one shows in the whole screen, and `esc` goes back.
- **System**, in the settings, has what Elo does after Play, the terminal of the shortcut, and if Elo offers
  its [test versions](cli-contract.md) too, which it looks for as soon as they are turned on. Below are the
  buttons that update Elo, open the setup guide, and uninstall. Who has no installation to change sees
  only the first choice and the guide. A terminal that Elo does not know, there or in the guide, is
  [tested](runtime.md#terminals-that-elo-does-not-know): a progress window while it opens, and a question
  about what the user saw. When the terminal is no longer installed, a notice says it every time that Elo
  opens. A choice that only a new window can follow comes with
  [an offer to open Elo again](runtime.md#the-title-bar).
- **Secret code** is the small button with a `✦` in Home. It has no label, because few people have a code:
  it twinkles now and then, and `i` says what it is. What it opens is a surprise, so no page of the settings
  mentions it. See [gifts.md](gifts.md).
- **A new version** of Elo is looked for every time that the interface opens, in the background.
  While one waits, Home has the button that installs it. It stays until the update, at every size and also
  without internet. A notice shows only over an open window, which hides Home. A search that fails says
  nothing.
- **Play** is the first action of an instance. One dialog says what an activation asks, which launcher
  opens, and who starts the game: the launcher [by itself](launchers.md#starting-the-game), or the user, with
  the version, loader, and profile to choose there. An instance that is already active
  shows the same, without the activation. After the answer nothing else opens, not even a notice: the
  launcher is in front of Elo by then, and only a problem has something to say. Elo stays open behind it,
  or closes, as the user chose in **Settings, System**. It never minimizes, because the window belongs to
  the terminal, and most of them ignore the request. When the launcher is not
  known yet, Elo asks which one before, and with none it asks for the program. **Settings, Minecraft**
  changes the answer. A launcher that does not see the instances needs
  [a permission](launchers.md#launchers-from-flatpak) first. One that lacks the loader of the instance
  [receives it](launchers.md#loaders) with the same answer, and the dialog says it and the name to choose.
- An instance can also start as a copy of the current Minecraft, which shows what it found, or
  of another instance, from **More**. That dialog also exports the instance, and first asks who the
  file is for, because that decides what goes in it.
- **What is off** stays in the list of the instance, in muted text and with `○`, and its details say why: the user
  turned it off, or it does not work in that version of the game. The button that turned it off turns it on.
- **The details of an addon** have a tree with icons: what it needs,
  with what those need below them, and who uses it. Each needed addon appears once, as near the
  top as possible, because most mods need the same libraries. `enter` or a click goes to that
  addon in the list. Where a picture does not fit the tree has only names, and where not even three names
  fit, the users are a line of text.
- The relations come from the provider and from the files of the mods, so they also work without
  internet and for files added by hand. Many mods carry parts of a library in their own file:
  `lineup.MainNeeds` shows the library that the others ask for by name, and not every carrier.
  Reading the files takes longer than the list, so the tree arrives later, and only again when
  a file changed.
- **A result of the search has the same tree** before anything is installed: what the addon needs, or what is
  inside a modpack, with a mark on what the instance already has. `enter` or a click searches for that addon.
  It comes from the provider when the user stays at a result, so it goes only three levels down, and a card
  says when there is nothing, when it is still looking, or why it failed. The plan of the installation is what
  decides.
- **The gallery of an addon** shows the pictures that its author put on its page, one at a time and as large as
  they can be, with the others below. Its button is only where there are pictures and the terminal can show
  them. A search already brings the addresses, and the ones of the installed addons are asked for once, in the
  background, so nothing waits for them. The next and the previous picture are downloaded with the one that is
  shown, and the terminal keeps the ones that were already there. See [providers.md](providers.md#pictures).
- **Every long list can be sorted**: instances, addons of an instance, and results. The order is
  a button that is always visible, and the `s` key. It opens one
  menu with every criterion in both directions, and each option says in words what comes first,
  because an arrow alone does not tell which end of a date or a size is up. Equal items follow
  the name. A new order goes to the top of the list, and is remembered.
- The results have one direction only, because the provider sorts them and offers no other. Sorting
  only what already arrived would lie about the rest.
- The search has a filter for the provider only where more than one has what the tab shows, which
  today are the modpacks.
- The search shows what is popular before anything is typed, and loads more results
  while the user goes down. A page that failed is asked for again in the same way.
- What [Elo recommends](addons.md#recommended-addons) comes first, with a ★ in the place of the downloads and a
  tip that says who chose it. It is only there while nothing is typed and the order is the default one, and it
  does not repeat below. If asking for it fails, the search goes on without it and says nothing.
- The search marks what the chosen instance already has. Installing it again downloads
  nothing, and the notice says so.
- Long downloads show their progress in a dialog and can be cancelled, which changes nothing.
- A page shows a list and what the selected item has. Its buttons are only the
  actions that make sense for that item, such as Activate or Deactivate.
- Only what is not clear by its name has a tip: the `i` key, or the `i` in the title bar. Both appear only
  while the focus is on something with a tip. Explain a consequence or a term that the name does not tell,
  such as Activate or Remove unused addons. Never explain what is obvious, such as Search. Forms show the
  tip of the field below it.
- A form with a path has a button that opens the file window of the system, where there is
  one: `zenity` or `kdialog` on Linux, and what comes with macOS and Windows. A path can
  also be typed, or dropped on the terminal, which writes it with quotes or escapes.
- Addons and instances have icons. The list appears at once with default ones, and the real ones replace
  them as they arrive. Without colors, or with the icons off (in the settings or by `ELO_ICONS=off`), it is a
  list of names. Icons MUST be recognizable, so a list shows fewer rows instead of tiny icons.
- The icon of an instance is the image that the user chose, then the one of its modpack,
  and then a block that differs between instances.
- What is under the mouse is brighter. The wheel scrolls what is under the mouse without
  changing the selection, and the scroll bar can be dragged. A double click on a row opens it.
- A problem and the button that solves it are in the same place.
- After an action, a notice tells the result and what to do next. Orbs of experience fly to the hotbar.

## Keys

The arrows go to what is on that side, whatever it is, so nobody has to know what an area is. A list is
one thing: its chosen row keeps the focus when it comes back. A text field uses the arrows at the sides, and
leaves at its ends.

| Keys | Action |
| --- | --- |
| `↑` `↓` `←` `→` `enter` | go everywhere, and choose |
| `tab` `shift+tab` | next and previous, in the order of reading |
| `1` to `5` | open a section |
| `esc` | go back or cancel |
| `i` | explain what has the focus, when it has a tip |
| `page up` `page down` | ten rows |
| `-` `+` `x` | minimize, maximize, close |
| `shift` + arrows, `ctrl` + arrows | move and resize the window |
| `p` `n` `o` `a` `delete` | play, new, open, activate or deactivate, and remove, where the page has that button |
| `s` | sort the list |
| `space` | mark a row, in the lists where several can be chosen |
| `h` `t` `?` `q` | names of the hotbar, theme, help, quit |

## Application

- `board` has what every page and dialog shares: the colors, the texts, the focus, the lists, and the
  pictures. The focus is one `spot`: a target and which of its rows.
- A `page` is the content of a section. An `overlay` is a question or form that takes
  all the input. Both draw blocks with targets, and answer `use` with a `response`, and only `App` acts on
  it. A smaller interface, such as `typist`, `chooser`, or `endless`, says what else one can do.
- Whoever draws a target gives it the focus and the mouse at once: `focus.go` finds the neighbor in what was
  drawn. Nothing keeps a list of what can be reached.
- `App.furnish` makes every page in the current language. When the language changes, it
  makes them again and the open page stays.
- `operations.savePreferences` writes in order, so an older choice never replaces a newer
  one.
- The program draws only when something changed. Mouse movements over the same target are
  ignored.
- Keys and the mouse never wait for frames in a line. `pace` draws at once after a pause, and otherwise
  leaves as much time for messages as the last frame took, in the program and in the terminal. Then a held
  key stops when the user lets it go, also on an old computer.
- A key arranges the screen only once: the focus uses the arrangement, and the next frame draws it. What
  changes the screen after that MUST call `disarrange`.
- `widget.Screen` keeps what each row was made of, and makes again only the rows that changed. The tests
  compare every frame with one made from nothing, so something old cannot stay on the screen.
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
- A destructive question starts with the focus on cancel.
- A form stays open, with what was typed, until its operation succeeds. A list of results
  comes back when the question after it is cancelled.
- When a change of addons was interrupted, Elo offers to undo it as soon as it opens.
- The lists are read again when the terminal gets the focus, because files change
  outside of Elo.
- Animations use the springs of Harmonica in `motion`. There are frames only while
  something gets to another cell, and they follow the clock, so a slow terminal skips frames.
- A whole screen must take less than 16 ms, and a held arrow less than 5 ms. Check with
  `go test ./internal/tui -run XXX -bench 'Draw|Arrow'`. While a window moves, its inside is not drawn
  again.
- Tests press keys and click on the real application over the real core, in
  temporary directories. They look for text on the screen and for files on disk. `screens_test.go` opens
  every screen in many terminals: a new page or dialog goes in its table.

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
- Pages use colors by purpose, such as `Accent` or `Alert`, never a fixed color.
- Terminals with 16 colors use a palette of their own, and the landscape is hidden
  below 256 colors.

## Drawing

- Text comes from `internal/i18n`, never from a widget or a page.
- Window controls are on the right of the title bar and always work. They take the row above the title
  too, and the light of the frame goes around them.
- Whatever reacts to the mouse returns its targets with its text. Containers
  move the targets together with the content.
- Measure text with `widget.WidthOf` or `lipgloss.Width`, never `len`.
- Color text with `widget.Ink`. A style of Lip Gloss also measures and wraps, which takes much longer, so it
  is only for who needs that.

Before a pull request that changes the look, check the gallery in every theme, in
an 80 by 24 terminal, and with `NO_COLOR=1`.
