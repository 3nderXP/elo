//go:build unix

package tui

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/update"
)

// releases publishes v2.0.0, but its files cannot be downloaded.
type releases struct{ update.Releases }

func (releases) Latest(context.Context, string) (string, error) { return "v2.0.0", nil }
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

func TestNewVersionIsAnnounced(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.requireSees("elo v1 → v2.0.0", "Elo v2.0.0 is out")
	u.openAbout()
	u.requireSees("Update to v2.0.0", "Uninstall")
}

func TestUpdateStartsInTheMenu(t *testing.T) {
	u, _ := newInstalledUser(t)
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 40}, {Width: smallest.X, Height: smallest.Y}} {
		u.send(size)
		u.app.toast = nil
		u.requireSees("Update to v2.0.0", "Instances", "Settings", "Quit")
		u.clickOn("Update to v2.0.0")
		u.requireSees("Update Elo from v1 to v2.0.0?")
		u.press("esc")
	}
}

// A key that was on its way must not choose the button that just appeared.
func TestUpdateButtonDoesNotTakeTheFocus(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.press("enter")
	if got := u.app.trail.current(); got != instancesPage {
		t.Errorf("opened %q, want the instances", got)
	}
}

func TestFailedUpdateIsExplained(t *testing.T) {
	u, _ := newInstalledUser(t)
	u.openAbout()
	u.clickOn("Update to v2.0.0")
	u.requireSees("Update Elo from v1 to v2.0.0?", "opens again")
	u.press("enter")
	u.requireSees("offline")
	if u.left {
		t.Error("the interface closed")
	}
}

func TestGuideChangesTheShortcut(t *testing.T) {
	u, root := newInstalledUser(t)
	u.app.options.Core.Program.Desktop = fakeDesktop{}
	u.app.run.core = u.app.options.Core
	u.app.furnish()
	u.openAbout()
	u.clickOn("Setup guide")
	u.press("enter", "enter")
	u.requireSees("3/4", "How should the shortcut open Elo?", "Kitty", "Another terminal", "No shortcut")
	u.press("up", "up", "enter", "enter")
	requireTerminal(t, root, "/usr/bin/kitty")
}

func TestGuideAsksForAnotherTerminal(t *testing.T) {
	u, root := newInstalledUser(t)
	u.app.options.Core.Program.Desktop = fakeDesktop{}
	u.app.run.core = u.app.options.Core
	u.app.furnish()
	u.openAbout()
	u.clickOn("Setup guide")
	u.press("enter", "enter", "up", "enter")
	u.requireSees("4/5", "Which terminal is it?", "/opt/kitty/bin/kitty")
	u.press("enter")
	u.requireSees("4/5", "Type the command, or go back")
	u.write("mien")
	u.press("enter")
	u.requireSees("4/5", "Terminal not found: mien")
	u.clickOn("Use suggestions")
	u.requireSees("4/5", "Terminal not found: mien")
	u.press("backspace", "backspace", "backspace")
	u.write("ine")
	u.press("enter")
	u.requireSees("5/5", "Where is your Minecraft?")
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

type fakeDesktop struct{ update.Desktop }

func (fakeDesktop) Terminals() []update.Terminal {
	return []update.Terminal{{ID: "kitty", Label: "Kitty", Command: "/usr/bin/kitty", Mode: update.Direct}}
}
func (d fakeDesktop) FindTerminal(command string) (update.Terminal, bool) {
	if command == "mine" {
		return update.Terminal{ID: update.CustomTerminal, Label: command, Command: "/opt/mine", Mode: update.AfterE}, true
	}
	return update.Terminal{}, false
}

func (fakeDesktop) Place(terminal update.Terminal) (update.Shortcut, error) {
	return update.Shortcut{IsEnabled: true, Terminal: terminal, Path: "menu"}, nil
}
func (fakeDesktop) Create(update.Shortcut, update.Installation, string) error { return nil }
func (fakeDesktop) Remove(update.Shortcut) error                              { return nil }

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
	u.openAbout()
	u.clickOn("Uninstall")
	u.requireSees("Your instances stay in")
	u.press("right", "enter")
	if _, err := os.Lstat(filepath.Join(root, "current")); !errors.Is(err, os.ErrNotExist) || !u.left {
		t.Errorf("not removed: %v, left: %t", err, u.left)
	}
	if active := u.active(); active != "" {
		t.Errorf("%s is still active", active)
	}
}

func TestUninstallCanDeleteEverything(t *testing.T) {
	u, root := newInstalledUser(t)
	u.openAbout()
	u.clickOn("Uninstall")
	u.clickOn("Delete everything")
	u.requireSees("worlds included?")
	u.press("enter")
	if u.left {
		t.Fatal("Cancel must have the focus")
	}
	u.clickOn("Uninstall")
	u.clickOn("Delete everything")
	u.clickOn("Delete everything")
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
	u.openAbout()
	if strings.Contains(u.screen(), "Uninstall") {
		t.Error("it cannot uninstall itself")
	}
}
