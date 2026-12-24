//go:build unix

package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/update"
)

func newTestDesktop(t *testing.T, system string, variables map[string]string, commands ...string) Desktop {
	t.Helper()
	home := t.TempDir()
	return Desktop{
		system: system,
		getenv: func(name string) string {
			if name == "HOME" {
				return home
			}
			return variables[name]
		},
		lookPath: func(command string) (string, error) {
			if slices.Contains(commands, command) {
				return "/usr/bin/" + command, nil
			}
			return "", exec.ErrNotFound
		},
	}
}

// testInstallation has a program that writes how it was called.
func testInstallation(t *testing.T) update.Installation {
	t.Helper()
	root := filepath.Join(t.TempDir(), "it's 100% \"mine\"")
	release := filepath.Join(root, "releases", "20260101000000-1")
	program := filepath.Join(release, update.ProgramName)
	icon := filepath.Join(release, "assets", "branding", "shortcut-icon.png")
	if err := errors.Join(
		os.MkdirAll(filepath.Dir(icon), 0o755),
		os.WriteFile(program, []byte("#!/bin/sh\necho opened \"$@\"\n"), 0o755),
		os.WriteFile(icon, []byte("icon"), 0o600),
		os.WriteFile(filepath.Join(root, "install.conf"), nil, 0o600),
		os.Symlink(release, filepath.Join(root, "current")),
	); err != nil {
		t.Fatal(err)
	}
	found, err := update.Locate(program)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func create(t *testing.T, desktop Desktop, command string) update.Shortcut {
	t.Helper()
	terminal, exists := desktop.FindTerminal(command)
	if !exists {
		t.Fatalf("%s was not found", command)
	}
	shortcut, err := desktop.Place(terminal)
	if err != nil {
		t.Fatal(err)
	}
	if err := desktop.Create(shortcut, testInstallation(t), "/bin/it's elo"); err != nil {
		t.Fatal(err)
	}
	return shortcut
}

func TestTerminalInUseComesFirst(t *testing.T) {
	desktop := newTestDesktop(t, "linux", map[string]string{"KONSOLE_VERSION": "1"}, "xterm", "kitty", "konsole")
	var found []string
	for _, terminal := range desktop.Terminals() {
		found = append(found, terminal.ID)
	}
	if strings.Join(found, " ") != "konsole kitty xterm" {
		t.Errorf("got %v", found)
	}
}

func TestUnknownTerminal(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "mine")
	if found, exists := desktop.FindTerminal("mine"); !exists || found.ID != update.CustomTerminal || found.Command != "/usr/bin/mine" {
		t.Errorf("got %+v, %t", found, exists)
	}
	if _, exists := desktop.FindTerminal("kitty"); exists {
		t.Error("kitty is not installed")
	}
}

func TestDesktopEntry(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "kitty")
	shortcut := create(t, desktop, "kitty")
	content, err := os.ReadFile(shortcut.Path)
	if err != nil {
		t.Fatal(err)
	}
	if expected := `it's 100%% \"mine\"/current/elo" launch`; !strings.Contains(string(content), expected) {
		t.Errorf("%s does not have %s", content, expected)
	}
	if err := desktop.Remove(shortcut); err != nil || pathExists(shortcut.Path) {
		t.Errorf("not removed: %v", err)
	}
}

func TestWarpFile(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "warp-terminal")
	shortcut := create(t, desktop, "warp-terminal")
	content, err := os.ReadFile(shortcut.WarpFile)
	if err != nil || !strings.Contains(string(content), "- exec: '/bin/it''s elo'") {
		t.Errorf("got %s, %v", content, err)
	}
	if err := desktop.Remove(shortcut); err != nil || pathExists(shortcut.WarpFile) {
		t.Errorf("not removed: %v", err)
	}
}

func TestApplicationBundle(t *testing.T) {
	desktop := newTestDesktop(t, "darwin", nil, "open")
	shortcut := create(t, desktop, "open")
	output, err := exec.Command(filepath.Join(shortcut.Path, "Contents", "MacOS", "Elo")).Output()
	if err != nil || string(output) != "opened launch\n" {
		t.Errorf("got %q, %v", output, err)
	}
	if _, err := desktop.Place(shortcut.Terminal); err != nil {
		t.Errorf("Elo does not recognize its own bundle: %v", err)
	}
	if err := desktop.Remove(shortcut); err != nil || pathExists(shortcut.Path) {
		t.Errorf("not removed: %v", err)
	}
}

func TestForeignShortcutIsKept(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "kitty")
	path := desktop.shortcutPath()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte("mine"), 0o600)); err != nil {
		t.Fatal(err)
	}
	_, err := desktop.Place(update.Terminal{Command: "kitty"})
	if _, isOccupied := errors.AsType[update.OccupiedPathError](err); !isOccupied {
		t.Errorf("got %v", err)
	}
	if err := desktop.Remove(update.Shortcut{Path: path}); err != nil || !pathExists(path) {
		t.Errorf("a foreign file was removed: %v", err)
	}
}

func pathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
