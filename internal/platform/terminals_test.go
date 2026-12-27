//go:build unix

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/update"
)

func commandLine(terminal update.Terminal) string {
	command, arguments := commandToRun(terminal, "/bin/it's elo")
	return strings.Join(append([]string{command}, arguments...), "|")
}

// The names come from the files of installations, so they must keep their meaning.
func TestSavedChoicesOpenAsBefore(t *testing.T) {
	for mode, want := range map[string]string{
		"direct":       "/bin/it's elo",
		"double-dash":  "--|/bin/it's elo",
		"dash-e":       "-e|/bin/it's elo",
		"dash-x":       "-x|/bin/it's elo",
		"xfce":         "--command=/bin/it's elo",
		"wezterm":      "start|--|/bin/it's elo",
		"warp":         "warp://launch/Elo%20CLI",
		"mac-terminal": "-a|Terminal|/bin/it's elo",
		"":             "/bin/it's elo",
	} {
		saved := update.Terminal{Command: "/usr/bin/term", Mode: update.LaunchMode(mode)}
		if got := commandLine(saved); got != "/usr/bin/term|"+want {
			t.Errorf("%q: got %s", mode, got)
		}
	}
}

// addApplication puts one where macOS has the applications of every user.
func addApplication(t *testing.T, desktop Desktop, program string) string {
	t.Helper()
	path := filepath.Join(desktop.applications, program)
	put(t, path, "", 0o700)
	return path
}

func TestApplicationsOfMacOS(t *testing.T) {
	desktop := newTestDesktop(t, "darwin", map[string]string{"TERM_PROGRAM": "iTerm.app"}, "open", "kitty")
	for _, program := range []string{
		"iTerm.app/Contents/Info.plist", "Ghostty.app/Contents/Info.plist", "Warp.app/Contents/Info.plist",
		"kitty.app/Contents/MacOS/kitty", "WezTerm.app/Contents/MacOS/wezterm", "Alacritty.app/Contents/MacOS/alacritty",
	} {
		addApplication(t, desktop, program)
	}
	if got := labels(desktop.Terminals()); got != "iTerm2, Apple Terminal, Ghostty, Kitty, WezTerm, Alacritty, Warp" {
		t.Errorf("got %s", got)
	}
	folder := desktop.applications
	for name, want := range map[string]string{
		"open":                  "/usr/bin/open|-a|Terminal|/bin/it's elo",
		"iterm2":                "/usr/bin/open|-a|" + folder + "/iTerm.app|/bin/it's elo",
		"iTerm":                 "/usr/bin/open|-a|" + folder + "/iTerm.app|/bin/it's elo",
		"Ghostty":               "/usr/bin/open|-n|-a|" + folder + "/Ghostty.app|--args|-e|/bin/it's elo",
		"kitty":                 folder + "/kitty.app/Contents/MacOS/kitty|/bin/it's elo",
		"wezterm":               folder + "/WezTerm.app/Contents/MacOS/wezterm|start|--|/bin/it's elo",
		"Alacritty":             folder + "/Alacritty.app/Contents/MacOS/alacritty|-e|/bin/it's elo",
		"warp-terminal":         "/usr/bin/open|-a|" + folder + "/Warp.app|warp://launch/Elo%20CLI",
		folder + "/WezTerm.app": folder + "/WezTerm.app/Contents/MacOS/wezterm|start|--|/bin/it's elo",
	} {
		found, exists := desktop.FindTerminal(name)
		if !exists || !desktop.Has(found) || found.IsGuess {
			t.Errorf("%s: got %+v, %t", name, found, exists)
		}
		if got := commandLine(found); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
}

func TestUnknownApplicationOfMacOS(t *testing.T) {
	desktop := newTestDesktop(t, "darwin", nil, "open")
	addApplication(t, desktop, "Hyper.app/Contents/Info.plist")
	path := filepath.Join(desktop.applications, "Hyper.app")
	found, exists := desktop.FindTerminal(path)
	if !exists || !found.IsGuess || found.Name() != "Hyper" {
		t.Fatalf("got %+v, %t", found, exists)
	}
	if got := commandLine(found.In(update.AfterE)); got != "/usr/bin/open|-n|-a|"+path+"|--args|-e|/bin/it's elo" {
		t.Errorf("got %s", got)
	}
	if got := commandLine(found.In(update.ByHand)); got != "/usr/bin/open|-a|"+path {
		t.Errorf("by hand: got %s", got)
	}
	if err := os.RemoveAll(path); err != nil || desktop.Has(found) {
		t.Errorf("it is still there: %v", err)
	}
}

func TestWarpOfMacOSReadsItsOwnFolder(t *testing.T) {
	desktop := newTestDesktop(t, "darwin", nil, "open")
	addApplication(t, desktop, "Warp.app/Contents/Info.plist")
	shortcut := create(t, desktop, "warp-terminal")
	if want := filepath.Join(desktop.home(), ".warp", "launch_configurations", "elo-cli.yaml"); shortcut.LaunchFile != want || !pathExists(want) {
		t.Errorf("got %s, want %s", shortcut.LaunchFile, want)
	}
	if err := desktop.Remove(shortcut); err != nil || pathExists(shortcut.LaunchFile) {
		t.Errorf("not removed: %v", err)
	}
}

func TestForeignLaunchFileIsKept(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "warp-terminal")
	put(t, desktop.warpFile(), "name: Mine\n", 0o600)
	terminal, _ := desktop.FindTerminal("warp-terminal")
	if _, err := desktop.Place(terminal); err == nil {
		t.Error("it would replace a file of the user")
	}
	if err := desktop.Remove(update.Shortcut{LaunchFile: desktop.warpFile()}); err != nil || !pathExists(desktop.warpFile()) {
		t.Errorf("a file of the user was removed: %v", err)
	}
}

func TestTerminalsOfSnap(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	desktop.lookPath = func(command string) (string, error) {
		if command == "/snap/bin/alacritty" || command == "/snap/bin/waveterm" {
			return command, nil
		}
		return "", exec.ErrNotFound
	}
	declare(t, desktop, "alacritty_alacritty", "Name=Alacritty", "Exec=/snap/bin/alacritty", "Categories=TerminalEmulator;")
	declare(t, desktop, "waveterm_waveterm", "Name=Wave",
		"Exec=env BAMF_DESKTOP_FILE_HINT=/var/lib/snapd/desktop/applications/waveterm_waveterm.desktop /snap/bin/waveterm %U", "Categories=TerminalEmulator;")
	if got := labels(desktop.Terminals()); got != "Alacritty, Wave" {
		t.Errorf("got %s", got)
	}
	if found, exists := desktop.FindTerminal("alacritty"); !exists || found.Command != "/snap/bin/alacritty" || found.Mode != update.AfterE {
		t.Errorf("got %+v, %t", found, exists)
	}
}

func TestOnlyUnknownTerminalsAreGuesses(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "kitty", "blue", "green", "mine")
	declare(t, desktop, "blue", "Name=Blue", "Exec=blue", "Categories=TerminalEmulator;", "X-TerminalArgExec=--")
	declare(t, desktop, "green", "Name=Green", "Exec=green", "Categories=TerminalEmulator;")
	for name, want := range map[string]bool{"kitty": false, "blue": false, "green": true, "mine": true, "mine --run {cmd}": true} {
		if found, exists := desktop.FindTerminal(name); !exists || found.IsGuess != want {
			t.Errorf("%s: got %+v, %t", name, found, exists)
		}
	}
}

func TestWrittenCommands(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "myterm", "my term")
	for line, want := range map[string]string{
		"myterm --run {cmd}":                 "/usr/bin/myterm|--run|/bin/it's elo",
		"  myterm --command={cmd}  ":         "/usr/bin/myterm|--command=/bin/it's elo",
		`"my term" --title "It's Elo" {cmd}`: "/usr/bin/my term|--title|It's Elo|/bin/it's elo",
		`myterm --title 'a "b" $HOME' {cmd}`: `/usr/bin/myterm|--title|a "b" $HOME|/bin/it's elo`,
		`myterm --title '' a\ b {cmd}`:       "/usr/bin/myterm|--title||a b|/bin/it's elo",
	} {
		written, exists := desktop.FindTerminal(line)
		if !exists || commandLine(written) != want {
			t.Errorf("%s: got %s, %t", line, commandLine(written), exists)
		}
		if strings.HasPrefix(written.Arguments, `"`) {
			t.Errorf("%s: the file of settings would lose the quotes of %s", line, written.Arguments)
		}
	}
	for _, line := range []string{"{cmd}", "{cmd} myterm", "missing {cmd}", `myterm "--run {cmd}`} {
		if written, exists := desktop.FindTerminal(line); exists {
			t.Errorf("%s: got %+v", line, written)
		}
	}
}

func TestWaysToOpenATerminal(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	modes := func(mode update.LaunchMode) string {
		var names []string
		for _, way := range desktop.WaysToOpen(update.Terminal{ID: update.CustomTerminal, Mode: mode}) {
			names = append(names, string(way.Mode))
		}
		return strings.Join(names, " ")
	}
	for mode, want := range map[update.LaunchMode]string{
		update.AfterE:   "dash-e double-dash direct dash-x xfce wezterm",
		update.AfterX:   "dash-x dash-e double-dash direct xfce wezterm",
		update.ByHand:   "dash-e double-dash direct dash-x xfce wezterm",
		update.WarpFile: "warp",
		update.Written:  "written",
	} {
		if got := modes(mode); got != want {
			t.Errorf("%s: got %s", mode, got)
		}
	}
}

func TestTerminalsWithoutTheirTitleBar(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "kitty", "alacritty", "wezterm", "ghostty", "gnome-terminal", "xfce4-terminal")
	const wezterm = `--config|window_decorations="RESIZE"|--config|hide_tab_bar_if_only_one_tab=true`
	for name, want := range map[string]string{
		"kitty":          "/usr/bin/kitty|-o|hide_window_decorations=yes|/bin/it's elo",
		"alacritty":      `/usr/bin/alacritty|-o|window.decorations="None"|-e|/bin/it's elo`,
		"wezterm":        "/usr/bin/wezterm|" + wezterm + "|start|--|/bin/it's elo",
		"ghostty":        "/usr/bin/ghostty|--window-decoration=false|-e|/bin/it's elo",
		"xfce4-terminal": "/usr/bin/xfce4-terminal|--hide-borders|--hide-menubar|--command=/bin/it's elo",
		"gnome-terminal": "/usr/bin/gnome-terminal|--|/bin/it's elo",
	} {
		found, _ := desktop.FindTerminal(name)
		found.HidesTitleBar = true
		if got := commandLine(found); got != want {
			t.Errorf("%s: got %s", name, got)
		}
		if got := desktop.CanHideTitleBar(found); got != (name != "gnome-terminal") {
			t.Errorf("%s: can hide it: %t", name, got)
		}
	}
	flatpak := update.Terminal{ID: update.CustomTerminal, Command: "/exports/bin/org.wezfurlong.wezterm", Mode: update.AfterE, HidesTitleBar: true}
	if got := commandLine(flatpak); got != flatpak.Command+"|"+wezterm+"|-e|/bin/it's elo" {
		t.Errorf("got %s", got)
	}
}

func TestTitleBarStaysWhereItCannotBeHidden(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "kitty")
	kitty, _ := desktop.FindTerminal("kitty")
	written, _ := desktop.FindTerminal("kitty --hold {cmd}")
	written.ID = kitty.ID
	application := update.Terminal{ID: "ghostty", Command: "/Applications/Ghostty.app"}
	for name, terminal := range map[string]update.Terminal{
		"a written command": written, "a terminal to type in": kitty.In(update.ByHand), "a file of macOS": application.In(update.Direct),
	} {
		if desktop.CanHideTitleBar(terminal) {
			t.Errorf("%s: it would hide the title bar", name)
		}
	}
	if !desktop.CanHideTitleBar(application.In(update.AfterE)) {
		t.Error("Ghostty of macOS cannot hide it")
	}
}

func TestOpenTellsWhenACommandFails(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	ended, err := desktop.Open(update.Terminal{Command: "/bin/sh", Mode: update.AfterE}, "/missing")
	if err != nil {
		t.Fatal(err)
	}
	if err := <-ended; err == nil {
		t.Error("the failure was not told")
	}
	if _, err := desktop.Open(update.Terminal{Command: "/missing"}, "elo"); err == nil {
		t.Error("a missing terminal opened")
	}
}
