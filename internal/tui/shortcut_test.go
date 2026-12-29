//go:build unix

package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/update"
)

func newShortcutUser(t *testing.T, works ...update.LaunchMode) (u *user, root string) {
	t.Helper()
	u, root = newInstalledUser(t)
	u.app.options.Core.Program.Desktop = fakeDesktop{works: works}
	u.app.run.core = u.app.options.Core
	u.app.furnish()
	return u, root
}

func (u *user) openShortcut() {
	u.Helper()
	u.openGroup(systemGroup)
	u.changeShortcut()
}

func (u *user) changeShortcut() {
	u.Helper()
	u.useAt(optionRow, 1)
}

func requireMode(t *testing.T, root string, mode update.LaunchMode) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, "install.conf"))
	if err != nil || !strings.Contains(string(content), "TERMINAL_MODE="+string(mode)+"\n") {
		t.Errorf("saved %s, %v, want %s", content, err, mode)
	}
	if left, _ := filepath.Glob(filepath.Join(root, ".trial-*")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}

func TestSettingsChangeTheTerminalOfTheShortcut(t *testing.T) {
	u, root := newShortcutUser(t)
	u.openShortcut()
	u.requireSees("There is no shortcut", "Kitty", "Another terminal…", "▸ No shortcut")
	if strings.Contains(u.screen(), "Test the current one") {
		t.Error("there is nothing to test")
	}
	u.press("up", "up", "enter")
	u.requireSees("The shortcut opens Elo in Kitty.")
	requireTerminal(t, root, "/usr/bin/kitty")
	u.requireSees("Kitty  ")
	u.changeShortcut()
	u.requireSees("▸ Kitty", "Test the current one")
	u.press("down", "down", "enter")
	u.requireSees("The shortcut was removed")
	requireTerminal(t, root, "")
}

func TestUnknownTerminalIsTestedInSettings(t *testing.T) {
	u, root := newShortcutUser(t, update.AfterE, update.AfterDashes)
	u.openShortcut()
	u.clickOn("Another terminal…")
	u.requireSees("Which terminal is it?", "myterm --run {cmd}")
	u.write("nope")
	u.press("enter", "enter")
	u.requireSees("Terminal not found: nope")
	u.press("up", "backspace", "backspace", "backspace", "backspace")
	u.write("guess --run {cmd}")
	u.press("enter", "enter")
	u.requireReads("Did a window of guess open and say that it worked?")
	u.clickOn("No ")
	u.requireReads("Did a window of guess open and say that it worked?")
	u.clickOn("Yes, it worked")
	u.requireSees("The shortcut opens Elo in guess.")
	requireTerminal(t, root, "/opt/guess")
	requireMode(t, root, update.AfterDashes)
}

func TestTerminalThatNeverWorksOpensByHand(t *testing.T) {
	u, root := newShortcutUser(t)
	u.openShortcut()
	u.clickOn("Another terminal…")
	u.write("guess")
	u.press("enter", "enter")
	u.requireReads("The shortcut will open only the terminal, and there you type elo.")
	requireMode(t, root, update.ByHand)
}

func TestCancelledTestKeepsTheShortcut(t *testing.T) {
	u, root := newShortcutUser(t, update.AfterE)
	u.openShortcut()
	u.press("up", "up", "enter")
	u.changeShortcut()
	u.clickOn("Another terminal…")
	u.write("guess")
	u.press("enter", "enter")
	u.requireReads("Did a window of guess open")
	u.press("esc")
	requireTerminal(t, root, "/usr/bin/kitty")
	requireMode(t, root, update.Direct)
}

func TestGuideTestsAnUnknownTerminal(t *testing.T) {
	u, root := newShortcutUser(t, update.AfterDashes)
	u.openGroup(systemGroup)
	u.use(guideButton)
	u.press("enter", "enter", "up", "enter")
	u.write("guess")
	u.press("enter", "enter", "enter")
	u.requireReads("Did a window of guess open and say that it worked?")
	u.press("enter")
	requireTerminal(t, root, "/opt/guess")
	requireMode(t, root, update.AfterDashes)
}

func TestLostTerminalIsTold(t *testing.T) {
	u, _ := newShortcutUser(t)
	program := u.app.run.core.Program
	gone := update.Terminal{Command: "/usr/bin/gone", Mode: update.Direct}
	if err := program.Installation.ChangeTerminal(program.Desktop, gone); err != nil {
		t.Fatal(err)
	}
	u.reopen()
	u.mustShow("The terminal of the shortcut is not installed anymore: gone.")
	u.openShortcut()
	u.requireSees("▸ gone", "Kitty")
	if strings.Contains(u.screen(), "Test the current one") {
		t.Error("it cannot test what is gone")
	}
}

func TestAppearanceHasTheTitleBarOfTheTerminal(t *testing.T) {
	u, _ := newShortcutUser(t)
	program := u.app.run.core.Program
	use := func(terminal update.Terminal) {
		if err := program.Installation.ChangeTerminal(program.Desktop, terminal); err != nil {
			t.Fatal(err)
		}
		u.reopen()
	}
	use(update.Terminal{ID: "kitty", Command: "/usr/bin/kitty", Mode: update.Direct})
	u.openGroup(appearanceGroup)
	u.press("down", "down", "down", "down", "down", "down")
	u.requireSees("Terminal title bar", "From the next time that the", "shortcut opens Elo")
	u.press("enter")
	if !settings.PreferencesIn(u.core.Home).TitleBar {
		t.Error("the choice was not saved")
	}
	u.press("esc")
	use(update.Terminal{Command: "/opt/mine", Mode: update.AfterE})
	u.requireSees("The shortcut cannot hide it in mine")
	u.openGroup(systemGroup)
	u.requireSees("mine  ")
}

// windows remembers what was opened, and answers as a terminal that ended.
type windows struct {
	fakeDesktop
	answer error
	opened *[]update.Terminal
}

func (w windows) Open(terminal update.Terminal, _ string) (<-chan error, error) {
	*w.opened = append(*w.opened, terminal)
	ended := make(chan error, 1)
	ended <- w.answer
	return ended, nil
}

func newTitleBarUser(t *testing.T, answer error) (u *user, opened *[]update.Terminal) {
	t.Helper()
	u, _ = newShortcutUser(t)
	opened = new([]update.Terminal)
	u.app.options.Core.Program.Desktop = windows{answer: answer, opened: opened}
	u.app.run.core = u.app.options.Core
	program := u.app.run.core.Program
	kitty := update.Terminal{ID: "kitty", Command: "/usr/bin/kitty", Mode: update.Direct}
	if err := program.Installation.ChangeTerminal(program.Desktop, kitty); err != nil {
		t.Fatal(err)
	}
	u.reopen()
	u.openGroup(appearanceGroup)
	u.press("down", "down", "down", "down", "down", "down")
	return u, opened
}

func TestTitleBarOffersToOpenEloAgain(t *testing.T) {
	u, opened := newTitleBarUser(t, nil)
	u.press("enter")
	u.requireReads("The title bar only changes when a window opens.")
	u.clickOn("Later")
	if u.left || len(*opened) > 0 || !settings.PreferencesIn(u.core.Home).TitleBar {
		t.Fatalf("left: %t, opened: %v", u.left, *opened)
	}
	u.press("enter")
	if u.app.overlay != nil {
		t.Error("this window already is as the user wants")
	}
	u.press("enter")
	u.clickOn("Open again")
	if !u.left || len(*opened) != 1 || (*opened)[0].HidesTitleBar {
		t.Errorf("left: %t, opened: %+v", u.left, *opened)
	}
}

func TestEloStaysWhenTheNewWindowDoesNotOpen(t *testing.T) {
	u, _ := newTitleBarUser(t, errors.New("no display"))
	u.press("enter")
	u.clickOn("Open again")
	u.requireReads("did not open, so this one stays.")
	if u.left {
		t.Error("Elo closed, and there is no other window")
	}
}

func TestShortcutFitsInASmallTerminal(t *testing.T) {
	u, _ := newShortcutUser(t)
	u.openGroup(systemGroup)
	u.send(tea.WindowSizeMsg{Width: smallest.X, Height: smallest.Y})
	u.press("down", "down")
	u.changeShortcut()
	u.requireSees("Another terminal…", "▸ No shortcut")
	u.press("up", "up")
	u.requireSees("▸ Kitty")
	u.clickOn("Another terminal…")
	u.requireSees("Continue", "Cancel")
}
