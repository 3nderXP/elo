//go:build unix

package platform

import (
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/update"
)

func TestTerminalsOfWindows(t *testing.T) {
	folder := t.TempDir()
	variables := map[string]string{"PROGRAMFILES": filepath.Join(folder, "Program Files"), "LOCALAPPDATA": filepath.Join(folder, "Local")}
	desktop := newTestDesktop(t, "windows", variables, "wt", "powershell", "cmd")
	wezterm := filepath.Join(variables["PROGRAMFILES"], "WezTerm", "wezterm-gui.exe")
	alacritty := filepath.Join(variables["PROGRAMFILES"], "Alacritty", "alacritty.exe")
	warp := filepath.Join(variables["LOCALAPPDATA"], "Programs", "Warp", "warp.exe")
	for _, path := range []string{wezterm, alacritty, warp} {
		put(t, path, "", 0o600)
	}
	if got := labels(desktop.Terminals()); got != "Windows Terminal, WezTerm, Alacritty, Warp, PowerShell, Command Prompt" {
		t.Errorf("got %s", got)
	}
	commands := map[string]string{
		"windows-terminal": "/usr/bin/wt|-w|new|/bin/it's elo",
		"wezterm":          wezterm + "|start|--always-new-process|--|/bin/it's elo",
		"alacritty":        alacritty + "|-e|/bin/it's elo",
		"warp-terminal":    warp + "|warp://launch/Elo%20CLI",
		"powershell":       "conhost.exe|/usr/bin/powershell|-NoLogo|-NoProfile|-Command|& '/bin/it''s elo'",
		commandPrompt:      "conhost.exe|/bin/it's elo",
	}
	for _, terminal := range desktop.Terminals() {
		if got := commandLine(terminal); got != commands[terminal.ID] || terminal.IsGuess {
			t.Errorf("%s: got %s", terminal.ID, got)
		}
	}
	windowsTerminal, _ := desktop.FindTerminal("wt")
	windowsTerminal.HidesTitleBar = true
	if got := commandLine(windowsTerminal); got != "/usr/bin/wt|--focus|-w|new|/bin/it's elo" {
		t.Errorf("without the title bar: got %s", got)
	}
}

func TestTerminalInUseOnWindows(t *testing.T) {
	for name, test := range map[string]struct {
		variables map[string]string
		first     string
	}{
		"Windows Terminal":           {map[string]string{"WT_SESSION": "id"}, "Windows Terminal"},
		"Alacritty":                  {map[string]string{"ALACRITTY_WINDOW_ID": "1"}, "Alacritty"},
		"Alacritty that it opened":   {map[string]string{"ALACRITTY_WINDOW_ID": "1", "WT_SESSION": "id"}, "Alacritty"},
		"one that does not say what": {nil, "Windows Terminal"},
	} {
		desktop := newTestDesktop(t, "windows", test.variables, "wt", "alacritty", "cmd")
		if got := desktop.Terminals(); got[0].Label != test.first || got[len(got)-1].ID != commandPrompt {
			t.Errorf("%s: got %s", name, labels(got))
		}
	}
}

func TestProgramsOfWindowsAreKnownByTheirFile(t *testing.T) {
	desktop := newTestDesktop(t, "windows", nil, "CMD.EXE", "cmd.exe", "WindowsTerminal.exe")
	if found, exists := desktop.FindTerminal("cmd.exe"); !exists || found.ID != commandPrompt {
		t.Errorf("got %+v, %t", found, exists)
	}
	if found, exists := desktop.FindTerminal("WindowsTerminal.exe"); !exists || !found.IsGuess {
		t.Errorf("got %+v, %t", found, exists)
	}
}

func TestPathsOfWindowsInWrittenCommands(t *testing.T) {
	desktop := newTestDesktop(t, "windows", nil, `C:\My Terminals\mine.exe`)
	written, exists := desktop.FindTerminal(`"C:\My Terminals\mine.exe" --icon C:\elo.ico {cmd}`)
	if want := `/usr/bin/C:\My Terminals\mine.exe|--icon|C:\elo.ico|/bin/it's elo`; !exists || commandLine(written) != want {
		t.Errorf("got %s, %t", commandLine(written), exists)
	}
}

func TestShellsOpenInOnlyOneWay(t *testing.T) {
	desktop := newTestDesktop(t, "windows", nil, "powershell", "cmd")
	for name, mode := range map[string]update.LaunchMode{"powershell": update.PowerShell, "cmd": update.ConsoleWindow} {
		shell, _ := desktop.FindTerminal(name)
		for _, saved := range []update.Terminal{shell, shell.In(update.ByHand)} {
			if ways := desktop.WaysToOpen(saved); len(ways) != 1 || ways[0].Mode != mode {
				t.Errorf("%s: got %+v", name, ways)
			}
		}
		if got, want := commandLine(shell.In(update.ByHand)), "conhost.exe|/usr/bin/"+name; got != want {
			t.Errorf("by hand: got %s, want %s", got, want)
		}
	}
}

func TestWarpOfWindowsUsesTheCommand(t *testing.T) {
	folder := t.TempDir()
	desktop := newTestDesktop(t, "windows", map[string]string{"APPDATA": folder}, "warp")
	want := filepath.Join(folder, "warp", "Warp", "data", "launch_configurations", "elo-cli.yaml")
	if got := desktop.warpFile(); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got := desktop.commandForWarp(filepath.Join("C:", "José", "elo.exe")); got != "elo" {
		t.Errorf("got %s", got)
	}
}
