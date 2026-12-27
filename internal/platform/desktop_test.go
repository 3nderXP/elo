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
			switch name {
			case "HOME":
				return home
			case "XDG_DATA_DIRS":
				return filepath.Join(home, "shared")
			}
			return variables[name]
		},
		lookPath: func(command string) (string, error) {
			if name := strings.TrimPrefix(command, "/usr/bin/"); slices.Contains(commands, name) {
				return "/usr/bin/" + name, nil
			}
			if strings.HasPrefix(command, home) && pathExists(command) {
				return command, nil
			}
			return "", exec.ErrNotFound
		},
		applications: filepath.Join(home, "every user"),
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

func TestPlainTerminalIsTheLastSuggestion(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "xterm", "mine")
	declare(t, desktop, "mine", "Name=Mine", "Exec=mine", "Categories=TerminalEmulator;")
	if got := labels(desktop.Terminals()); got != "Mine, XTerm" {
		t.Errorf("got %s", got)
	}
	desktop = newTestDesktop(t, "linux", map[string]string{"XTERM_VERSION": "XTerm(390)"}, "xterm", "kitty")
	if got := labels(desktop.Terminals()); got != "XTerm, Kitty" {
		t.Errorf("in XTerm, got %s", got)
	}
}

func TestTerminalsOfTheMenuAreFound(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "kitty", "blue", "red", "green", "guake", "settings")
	isTerminal := "Categories=System;TerminalEmulator;"
	declare(t, desktop, "kitty", "Name=The cat", "Exec=kitty", isTerminal)
	declare(t, desktop, "blue", "Name=Blue", "Exec=blue --new %U", isTerminal, "X-TerminalArgExec=--", "[Desktop Action new]", "Name=New", "Exec=other")
	declare(t, desktop, "red", "Name=Red", "Exec=red", isTerminal, "X-ExecArg=-x")
	declare(t, desktop, "green", "Name=Green", "Exec=green", isTerminal, "X-TerminalArgExec=run")
	declare(t, desktop, "guake", "Name=Guake", "Exec=guake", isTerminal)
	declare(t, desktop, "settings", "Name=Settings", "Exec=settings", isTerminal, "NoDisplay=true")
	declare(t, desktop, "removed", "Name=Removed", "Exec=removed", isTerminal)
	declare(t, desktop, "editor", "Name=Editor", "Exec=blue", "Categories=Utility;")
	if got := labels(desktop.Terminals()); got != "Kitty, Blue, Red" {
		t.Errorf("got %s", got)
	}
	for name, mode := range map[string]update.LaunchMode{"blue": update.AfterDashes, "/usr/bin/red": update.AfterX, "BLUE": update.AfterDashes} {
		if found, exists := desktop.FindTerminal(name); !exists || found.Mode != mode {
			t.Errorf("%s: got %+v, %t", name, found, exists)
		}
	}
}

func TestTerminalOfFlatpakHasItsOwnProgram(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	declare(t, desktop, "org.example.Term", "Name=Term", "Exec=/usr/bin/flatpak run --command=term org.example.Term", "Categories=TerminalEmulator;")
	program := filepath.Join(filepath.Dir(desktop.data()), "bin", "org.example.Term")
	desktop.lookPath = func(command string) (string, error) {
		if command == program {
			return program, nil
		}
		return "", exec.ErrNotFound
	}
	if found := desktop.Terminals(); len(found) != 1 || found[0].Command != program {
		t.Errorf("got %+v, want %s", found, program)
	}
}

func TestKnownTerminalOfFlatpak(t *testing.T) {
	desktop := newTestDesktop(t, "linux", map[string]string{"TERM_PROGRAM": "WezTerm"}, "konsole")
	declare(t, desktop, "org.wezfurlong.wezterm", "Name=WezTerm",
		"Exec=/usr/bin/flatpak run --command=wezterm org.wezfurlong.wezterm start --cwd .", "Categories=TerminalEmulator;")
	program := filepath.Join(filepath.Dir(desktop.data()), "bin", "org.wezfurlong.wezterm")
	usual := desktop.lookPath
	desktop.lookPath = func(command string) (string, error) {
		if command == program {
			return program, nil
		}
		return usual(command)
	}
	if got := labels(desktop.Terminals()); got != "WezTerm, Konsole" {
		t.Errorf("got %s, but the one in use comes first", got)
	}
	want := update.Terminal{ID: "wezterm", Label: "WezTerm", Command: program, Mode: update.WezTermStart}
	if found, exists := desktop.FindTerminal(program); !exists || found != want {
		t.Errorf("got %+v, %t", found, exists)
	}
}

func TestPlainTerminalOpensReadable(t *testing.T) {
	_, arguments := commandToRun(update.Terminal{ID: "xterm", Command: "xterm", Mode: update.AfterE}, "/bin/elo")
	got := strings.Join(arguments, " ")
	for _, wanted := range []string{"-tn xterm-256color", "-fa Monospace", "-geometry", "COLORTERM=truecolor /bin/elo"} {
		if !strings.Contains(got, wanted) {
			t.Errorf("%q does not have %q", got, wanted)
		}
	}
}

// declare puts an application in the menu of the user.
func declare(t *testing.T, desktop Desktop, name string, lines ...string) {
	t.Helper()
	path := filepath.Join(desktop.data(), "applications", name+".desktop")
	content := strings.Join(append([]string{"[Desktop Entry]"}, lines...), "\n")
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(content), 0o600)); err != nil {
		t.Fatal(err)
	}
}

func labels(terminals []update.Terminal) string {
	var names []string
	for _, terminal := range terminals {
		names = append(names, terminal.Label)
	}
	return strings.Join(names, ", ")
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
	content, err := os.ReadFile(shortcut.LaunchFile)
	if err != nil || !strings.Contains(string(content), "- exec: '/bin/it''s elo'") {
		t.Errorf("got %s, %v", content, err)
	}
	if err := desktop.Remove(shortcut); err != nil || pathExists(shortcut.LaunchFile) {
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
