package platform

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

const (
	programExtension = ".exe"

	// commandPrompt opens in the old console, with few symbols, so it is the last suggestion. Every
	// Windows has it.
	commandPrompt = "command-prompt"

	// consoleHost is the window of the programs that have none. Without it, Windows would open them in
	// the console of Elo, which is about to close.
	consoleHost = "conhost.exe"
)

// windowsTerminals are found by their command, or in the place where they install themselves. What
// each one accepts is in docs/specs/references.md.
var windowsTerminals = []update.Terminal{
	{ID: "windows-terminal", Label: "Windows Terminal", Command: "wt", Mode: update.WindowsTerminal},
	{ID: "wezterm", Label: "WezTerm", Command: "wezterm-gui", Mode: update.WezTermAlone},
	{ID: "alacritty", Label: "Alacritty", Command: "alacritty", Mode: update.AfterE},
	{ID: "warp-terminal", Label: "Warp", Command: "warp", Mode: update.WarpFile},
	{ID: "powershell", Label: "PowerShell", Command: "powershell", Mode: update.PowerShell},
	{ID: commandPrompt, Label: "Command Prompt", Command: "cmd", Mode: update.ConsoleWindow},
}

// windowsPlaces have a variable of the system and a path in its folder, by the ID of the terminal.
var windowsPlaces = map[string][][2]string{
	"wezterm":       {{"PROGRAMFILES", "WezTerm/wezterm-gui.exe"}},
	"alacritty":     {{"PROGRAMFILES", "Alacritty/alacritty.exe"}},
	"warp-terminal": {{"LOCALAPPDATA", "Programs/Warp/warp.exe"}, {"PROGRAMFILES", "Warp/warp.exe"}},
}

// place finds a known terminal.
func (d Desktop) place(known update.Terminal) (path string, exists bool) {
	if path, exists := d.locate(known.Command); exists || d.system != "windows" {
		return path, exists
	}
	for _, usual := range windowsPlaces[known.ID] {
		folder := d.getenv(usual[0])
		path := filepath.Join(folder, filepath.FromSlash(usual[1]))
		if description, err := os.Stat(path); folder != "" && err == nil && description.Mode().IsRegular() {
			return path, true
		}
	}
	return "", false
}

// commandName is how the lists call a program, whatever its extension is.
func commandName(path string) string {
	name := filepath.Base(path)
	if extension := filepath.Ext(name); strings.EqualFold(extension, programExtension) {
		return strings.TrimSuffix(name, extension)
	}
	return name
}

// isShell is true for a terminal of Windows that is only a program for a console.
func isShell(terminal update.Terminal) bool {
	return slices.Contains([]string{"powershell", commandPrompt}, terminal.ID)
}

// inConsole opens the program itself for Command Prompt, which would read an & of its path as the end
// of the command.
func inConsole(shell update.Terminal, arguments []string) (command string, all []string) {
	if shell.Mode == update.ConsoleWindow {
		return consoleHost, arguments
	}
	return consoleHost, append([]string{shell.Command}, arguments...)
}

func quoteForPowerShell(text string) string { return "'" + strings.ReplaceAll(text, "'", "''") + "'" }
