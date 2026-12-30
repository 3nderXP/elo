//go:build unix

package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/update"
)

// releases publishes v2.0.0, but its files cannot be downloaded.
type releases struct{ update.Releases }

func (releases) Latest(context.Context, string) (string, error) { return "v2.0.0", nil }

// offline has no internet.
type offline struct{ update.Releases }

func (offline) Latest(context.Context, string) (string, error) {
	return "", update.ReleasesError{Cause: errors.New("offline")}
}

func (offline) Recent(context.Context, string) ([]string, error) {
	return nil, update.ReleasesError{Cause: errors.New("offline")}
}

func (releases) Download(context.Context, string, update.Version, string, io.Writer) error {
	return update.ReleasesError{Cause: errors.New("offline")}
}

func newInstalledUser(t *testing.T) (u *user, root string) {
	t.Helper()
	root = t.TempDir()
	release := filepath.Join(root, "releases", "20260101000000-1")
	program, commands := filepath.Join(release, update.ProgramName), filepath.Join(root, "bin")
	manifest := "REPOSITORY=3nderXP/elo\nBIN_DIR=" + commands + "\nCURRENT_VERSION=v1.0.0\n"
	if err := errors.Join(
		os.MkdirAll(release, 0o755),
		os.MkdirAll(commands, 0o755),
		os.WriteFile(program, nil, 0o755),
		os.Symlink(update.ProgramName, filepath.Join(release, "elo.sh")),
		os.WriteFile(filepath.Join(root, "install.conf"), []byte(manifest), 0o600),
		os.Symlink(release, filepath.Join(root, "current")),
		os.Symlink(filepath.Join(root, "current", update.ProgramName), filepath.Join(commands, update.ProgramName)),
	); err != nil {
		t.Fatal(err)
	}
	installed, err := update.Locate(program)
	if err != nil {
		t.Fatal(err)
	}
	u = newUserWith(t, "first")
	u.app.options.Core.Program = Program{
		IsInstalled:  true,
		Installation: installed,
		Updater:      update.Updater{Installation: installed, Releases: releases{}},
		Desktop:      platform.NewDesktop(),
		Restart:      func() error { return nil },
	}
	u.app.run.core = u.app.options.Core
	u.app.furnish()
	u.do(u.app.Init())
	return u, root
}

func (u *user) reopen() {
	u.app.newer = ""
	u.app.furnish()
	u.do(u.app.Init())
}

func TestNewVersionIsAnnounced(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.requireSees("Update to v2.0.0")
	u.openGroup(systemGroup)
	u.requireSees("Update to v2.0.0", "Uninstall")
}

// The last answer was v1.0.0, a minute before v2.0.0 was published.
func TestNewVersionIsFoundEveryTimeEloOpens(t *testing.T) {
	u, root := newInstalledUser(t)
	answered := fmt.Sprintf("LATEST_VERSION=v1.0.0\nLAST_CHECK_TIME=%d\n", time.Now().Add(-time.Minute).Unix())
	if err := os.WriteFile(filepath.Join(root, "update_notice.conf"), []byte(answered), 0o600); err != nil {
		t.Fatal(err)
	}
	u.reopen()
	u.requireSees("Update to v2.0.0")
}

func TestNewVersionStaysInTheMenuWithoutInternet(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.app.run.core.Program.Updater.Releases = offline{}
	u.reopen()
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 40}, {Width: smallest.X, Height: smallest.Y}} {
		u.send(size)
		if !u.offers(updateButton) {
			t.Errorf("the news left the first screen:\n%s", u.screen())
		}
	}
	if u.app.toast != nil || strings.Contains(u.screen(), "offline") {
		t.Error("nobody asked for it, so it must not complain")
	}
}

func TestNewVersionIsAnnouncedOverAnOpenWindow(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.openGroup(systemGroup)
	u.send(newerFound{version: "v2.1.0"})
	u.requireSees("Elo v2.1.0 is out", "To install it")
}

func TestNewerVersionTakesThePlaceOfTheNews(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.send(newerFound{version: "v2.1.0"})
	u.requireSees("Update to v2.1.0")
	if strings.Contains(u.screen(), "v2.0.0") {
		t.Error("the older news is still there")
	}
}

func TestUpdateStartsInTheFirstScreen(t *testing.T) {
	u, _ := newInstalledUser(t)
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 40}, {Width: smallest.X, Height: smallest.Y}} {
		u.send(size)
		u.use(updateButton)
		u.requireReads("Update Elo from v1 to v2.0.0?")
		u.press("esc")
	}
}

// Who has no instances yet also sees the news.
func TestUpdateStartsWithoutInstances(t *testing.T) {
	u, _ := newInstalledUser(t)
	if err := u.core.Library.Remove("first"); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.requireSees("Start here")
	u.use(updateButton)
	u.requireReads("Update Elo from v1 to v2.0.0?")
}

// A key that was on its way must not choose the button that just appeared.
func TestUpdateButtonDoesNotTakeTheFocus(t *testing.T) {
	u, _ := newInstalledUser(t)
	if u.app.focus.id != playButton {
		t.Errorf("%v has the focus, want Play", u.app.focus)
	}
}

func TestFailedUpdateIsExplained(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.openGroup(systemGroup)
	u.use(lookForNewerButton)
	u.requireReads("Update Elo from v1 to v2.0.0?", "opens again")
	u.press("enter")
	u.requireReads("offline")
	if u.left {
		t.Error("the interface closed")
	}
}

func TestSystemIsUsedWithoutTheMouse(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.press("4", "right", "right", "right", "right", "down", "down", "down", "down", "enter")
	u.requireSees("Setup guide · 1/")
	u.press("esc", "up", "up", "up", "enter", "down", "enter")
	if !settings.PreferencesIn(u.core.Home).ClosesAfterPlay {
		t.Errorf("the arrows do not come back from the buttons to the first choice:\n%s", u.screen())
	}
	u.requireSees("When you play", "Close")
}

// testedReleases also has a newer version for tests.
type testedReleases struct{ releases }

func (testedReleases) Recent(context.Context, string) ([]string, error) {
	return []string{"v2.1.0-beta.1", "v2.0.0"}, nil
}

func (testedReleases) Download(context.Context, string, update.Version, string, io.Writer) error {
	return nil
}

func TestVersionsForTestsAreAChoice(t *testing.T) {
	const testVersions = 2
	u, _ := newInstalledUser(t)
	u.app.run.core.Program.Updater.Releases = testedReleases{}
	u.reopen()
	u.openGroup(systemGroup)
	u.requireSees("Update to v2.0.0")
	u.useAt(optionRow, testVersions)
	u.requireSees("Update to v2.1.0-beta.1", "Elo v2.1.0-beta.1 is out")
	u.use(lookForNewerButton)
	u.requireReads("Update Elo from v1 to v2.1.0-beta.1?")
	u.press("esc")
	u.useAt(optionRow, testVersions)
	u.requireSees("Update to v2.0.0")
	u.app.run.core.Program.Updater.Releases = offline{}
	u.useAt(optionRow, testVersions)
	u.requireSees("Update to v2.0.0")
}

func TestAboutTellsWhatEloIsAndOpensItsPages(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.openGroup(aboutGroup)
	u.requireSees("Elo is not a launcher")
	for _, id := range []string{uninstallButton, guideButton, lookForNewerButton} {
		if u.offers(id) {
			t.Errorf("%s belongs to System", id)
		}
	}
	u.use(codeButton)
	if opened := u.core.Browser.(*browser).opened; len(opened) != 1 || opened[0] != "https://"+repository {
		t.Errorf("opened %q", opened)
	}
	u.requireSees("Opened in your browser")
}

func TestGuideChangesTheShortcut(t *testing.T) {
	u, root := newShortcutUser(t)
	u.openGroup(systemGroup)
	u.use(guideButton)
	u.press("enter", "enter")
	u.requireSees("3/5", "How should the shortcut open Elo?", "Kitty", "Another terminal", "No shortcut")
	u.press("up", "up", "enter")
	u.requireSees("4/6", "Terminal title bar", "▸ Off")
	u.press("up", "enter", "enter", "enter")
	requireTerminal(t, root, "/usr/bin/kitty")
	if !settings.PreferencesIn(u.core.Home).TitleBar {
		t.Error("the choice about the title bar was not saved")
	}
}

func TestGuideAsksForAnotherTerminal(t *testing.T) {
	u, root := newShortcutUser(t)
	u.openGroup(systemGroup)
	u.use(guideButton)
	u.press("enter", "enter", "up", "enter")
	u.requireSees("4/6", "Which terminal is it?", "/opt/kitty/bin/kitty")
	u.press("enter")
	u.requireSees("4/6", "Type the command, or go back")
	u.write("mien")
	u.press("enter")
	u.requireSees("4/6", "Terminal not found: mien")
	u.press("backspace", "backspace", "backspace")
	u.write("ine")
	u.press("enter", "enter")
	u.requireSees("6/6", "Where is your Minecraft?")
	u.press("enter")
	requireTerminal(t, root, "/opt/mine")
}

func requireTerminal(t *testing.T, root, command string) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, "install.conf"))
	if err != nil || !strings.Contains(string(content), "TERMINAL_COMMAND="+command+"\n") {
		t.Errorf("saved %s, %v, want %s", content, err, command)
	}
}

// fakeDesktop opens windows only in the modes that work.
type fakeDesktop struct{ works []update.LaunchMode }

func (fakeDesktop) CanHideTitleBar(terminal update.Terminal) bool { return terminal.ID == "kitty" }

func (fakeDesktop) WaysToOpen(terminal update.Terminal) []update.Terminal {
	return []update.Terminal{terminal, terminal.In(update.AfterDashes)}
}

func (d fakeDesktop) Open(terminal update.Terminal, program string) (<-chan error, error) {
	ended := make(chan error, 1)
	if !slices.Contains(d.works, terminal.Mode) {
		ended <- errors.New("unknown option")
		return ended, nil
	}
	// The program leaves this file when somebody can see it.
	return ended, os.WriteFile(filepath.Join(filepath.Dir(program), "opened"), nil, 0o600)
}

func (fakeDesktop) Terminals() []update.Terminal {
	return []update.Terminal{{ID: "kitty", Label: "Kitty", Command: "/usr/bin/kitty", Mode: update.Direct}}
}
func (d fakeDesktop) FindTerminal(command string) (update.Terminal, bool) {
	switch command {
	case "/usr/bin/kitty":
		return update.Terminal{ID: "kitty", Label: "Kitty", Command: command, Mode: update.Direct}, true
	case "mine":
		return update.Terminal{ID: update.CustomTerminal, Label: command, Command: "/opt/mine", Mode: update.AfterE}, true
	case "guess", "guess --run {cmd}":
		return update.Terminal{ID: update.CustomTerminal, Label: "guess", Command: "/opt/guess", Mode: update.AfterE, IsGuess: true}, true
	}
	return update.Terminal{}, false
}

func (fakeDesktop) Has(terminal update.Terminal) bool { return terminal.Command != "/usr/bin/gone" }

func (fakeDesktop) Place(terminal update.Terminal) (update.Shortcut, error) {
	return update.Shortcut{IsEnabled: true, Terminal: terminal, Path: "menu"}, nil
}
func (fakeDesktop) Create(update.Shortcut, update.Installation, string) error { return nil }
func (fakeDesktop) Remove(update.Shortcut) error                              { return nil }
func (fakeDesktop) AddCommands(string) (bool, error)                          { return false, nil }
func (fakeDesktop) RemoveCommands(string) error                               { return nil }

func TestRestartsAfterTheUpdate(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.send(updated{})
	if !u.left || u.app.leave == nil {
		t.Errorf("left: %t", u.left)
	}
}

func TestUninstallGivesMinecraftBack(t *testing.T) {
	u, root := newInstalledUser(t)
	u.do(u.app.run.activate("first"))
	u.press("enter")
	if u.active() != "first" {
		t.Fatal("the instance is not active")
	}
	u.openGroup(systemGroup)
	u.use(uninstallButton)
	u.requireReads("Your instances stay in")
	u.use(acceptButton)
	if _, err := os.Lstat(filepath.Join(root, "current")); !errors.Is(err, os.ErrNotExist) || !u.left {
		t.Errorf("not removed: %v, left: %t", err, u.left)
	}
	if active := u.active(); active != "" {
		t.Errorf("%s is still active", active)
	}
}

func TestUninstallCanDeleteEverything(t *testing.T) {
	u, root := newInstalledUser(t)
	u.openGroup(systemGroup)
	u.use(uninstallButton)
	u.use(anotherButton)
	u.requireReads("worlds included?")
	u.press("enter")
	if u.left {
		t.Fatal("Cancel must have the focus")
	}
	u.use(uninstallButton)
	u.use(anotherButton)
	u.use(acceptButton)
	for _, path := range []string{filepath.Join(root, "current"), u.core.Home.InstancesDirectory()} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is still there: %v", path, err)
		}
	}
	if !u.left {
		t.Error("Elo is still open")
	}
}

func TestProgramOfADeveloperCannotChangeItself(t *testing.T) {
	u := newUserWith(t)
	u.openGroup(systemGroup)
	if u.offers(uninstallButton) {
		t.Error("it cannot uninstall itself")
	}
}
