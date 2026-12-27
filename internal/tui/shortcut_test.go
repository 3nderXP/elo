//go:build unix

package tui

import (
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
	u.openAbout()
	u.clickOn("Shortcut")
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
	u.app.toast = nil // it covers the button
	u.clickOn("Shortcut")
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
	u.press("shift+tab", "backspace", "backspace", "backspace", "backspace")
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
	u.app.toast = nil // it covers the button
	u.clickOn("Shortcut")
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
	u.openAbout()
	u.clickOn("Setup guide")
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
	u.requireSees("The terminal of the shortcut is not", "installed anymore: gone.")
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
	u.openSettings()
	u.requireSees("Terminal title bar", "From the next time that the shortcut opens Elo")
	u.press("down", "down", "down", "down", "enter")
	if !settings.PreferencesIn(u.core.Home).TitleBar {
		t.Error("the choice was not saved")
	}
	use(update.Terminal{Command: "/opt/mine", Mode: update.AfterE})
	u.requireSees("The shortcut cannot hide it in mine")
}

func TestShortcutFitsInASmallTerminal(t *testing.T) {
	u, _ := newShortcutUser(t)
	u.openAbout()
	u.send(tea.WindowSizeMsg{Width: smallest.X, Height: smallest.Y})
	u.clickOn("Shortcut")
	u.requireSees("Kitty", "No shortcut")
	u.clickOn("Another terminal…")
	u.requireSees("Continue", "Cancel")
}
