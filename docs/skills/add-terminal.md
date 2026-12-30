# Adding a terminal

Read before adding a terminal to the ones that the shortcut opens. What Elo already finds, and the modes
that exist, are in [runtime](../specs/runtime.md#terminals-of-the-shortcut).

First, check that it is needed. On Linux, a terminal with `TerminalEmulator` and `X-TerminalArgExec` in
its `.desktop` file already works, and declaring it there helps every program. An entry in Elo is for a
terminal that does not declare how it opens a program, or that is not on Linux.

1. Find in **its own documentation** how it opens a program: what goes before the program, and whether the
   rest of the line belongs to it. Put the address in the table of
   [references](../specs/references.md#terminals).
2. Add the entry:

   | Where it is | Entry |
   | --- | --- |
   | a command, on any system | `knownTerminals`, in `internal/platform/terminals.go` |
   | a program of Windows | `windowsTerminals`, in `internal/platform/windows_terminals.go`, and `windowsPlaces` when its folder is not in the `PATH`. It has to open a new window with the rights of who opened it, and not a tab of one that already exists |
   | an application of macOS | `macTerminals`, in `internal/platform/mac_terminals.go`. Prefer the program inside of the application, such as `WezTerm.app/Contents/MacOS/wezterm`, unless its documentation says to use `open` |

   The same terminal has the same `ID` in all of them.
3. Choose a mode that exists. For another one:
   - what only needs other arguments is one line in `argumentsOf`, in
     `internal/platform/open_terminal.go`, with `{cmd}` in the place of the program. Add it to
     `waysToTry` when other terminals may use it;
   - what needs a file is an entry in `launchFiles`, in `internal/platform/launch_files.go`. The file has
     `launchFileMark` in a line of its own, or Elo will not remove it.

   The name of a mode is saved in the installations, so it never changes.
4. Add the variable that only this terminal sets to `marksOfTerminals`, if there is one, so it is the
   first suggestion for who uses it.
5. If its documentation has an option that hides the title bar of one window, add it to
   `withoutTitleBar`, in `internal/platform/title_bars.go`. An option that changes the settings of the
   terminal does not serve.
6. Test the command in `internal/platform/terminals_test.go`, or in `windows_terminals_test.go`.
7. Try it with the real terminal: `elo shortcut set <terminal>`, then `elo shortcut test`, then the icon in
   the menu. Try it also with the terminal already open, because some of them ignore the arguments then.
   Say in the pull request in which system and version you tried it.

A terminal that only its author can try is welcome with the output of these steps in the pull request.
