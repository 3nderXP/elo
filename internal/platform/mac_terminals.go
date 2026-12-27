package platform

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

const (
	applicationExtension = ".app"
	// opener is the command of macOS that opens applications.
	opener = "/usr/bin/open"
)

// appleTerminal comes with the system, in a folder of its own.
var appleTerminal = update.Terminal{ID: "apple-terminal", Label: "Apple Terminal", Command: "open", Mode: update.AppleTerminal}

// macTerminals are found by their place in the folder of the applications. The command is the
// program inside of an application where its documentation says to use it, and the application
// itself where it does not.
var macTerminals = []update.Terminal{
	{ID: "iterm2", Label: "iTerm2", Command: "iTerm.app", Mode: update.Direct},
	{ID: "ghostty", Label: "Ghostty", Command: "Ghostty.app", Mode: update.AfterE},
	{ID: "kitty", Label: "Kitty", Command: "kitty.app/Contents/MacOS/kitty", Mode: update.Direct},
	{ID: "wezterm", Label: "WezTerm", Command: "WezTerm.app/Contents/MacOS/wezterm", Mode: update.WezTermStart},
	{ID: "alacritty", Label: "Alacritty", Command: "Alacritty.app/Contents/MacOS/alacritty", Mode: update.AfterE},
	{ID: "warp-terminal", Label: "Warp", Command: "Warp.app", Mode: update.WarpFile},
}

func isApplication(command string) bool { return filepath.Ext(command) == applicationExtension }

func (d Desktop) applicationFolders() []string {
	return []string{d.applications, filepath.Join(d.home(), "Applications")}
}

// applicationTerminals returns the ones of macOS, and nothing on other systems.
func (d Desktop) applicationTerminals() []update.Terminal {
	if d.system != "darwin" {
		return nil
	}
	var found []update.Terminal
	if path, exists := d.locate(appleTerminal.Command); exists {
		apple := appleTerminal
		apple.Command = path
		found = append(found, apple)
	}
	for _, terminal := range macTerminals {
		if path, exists := d.placeOf(terminal.Command); exists {
			terminal.Command = path
			found = append(found, terminal)
		}
	}
	return found
}

func (d Desktop) placeOf(command string) (path string, exists bool) {
	for _, folder := range d.applicationFolders() {
		path := filepath.Join(folder, command)
		if _, err := os.Stat(path); err == nil {
			return path, true
		}
	}
	return "", false
}

// findApplication accepts the ID, the path, or the name of an application, such as iTerm.
func (d Desktop) findApplication(text string) (found update.Terminal, exists bool) {
	if d.system != "darwin" || text == "" {
		return update.Terminal{}, false
	}
	terminals := d.applicationTerminals()
	index := slices.IndexFunc(terminals, func(terminal update.Terminal) bool {
		return strings.EqualFold(text, terminal.ID) || strings.EqualFold(text, nameOfApplication(terminal.Command)) ||
			filepath.Clean(text) == bundleOf(terminal.Command)
	})
	if index >= 0 {
		return terminals[index], true
	}
	path, err := filepath.Abs(text)
	if err != nil || !isApplication(path) || !isFolder(path) {
		return update.Terminal{}, false
	}
	return update.Terminal{ID: update.CustomTerminal, Label: nameOfApplication(path), Command: path, Mode: update.Direct, IsGuess: true}, true
}

// bundleOf returns the application that a command is part of, or the command itself.
func bundleOf(command string) string {
	before, _, isInside := strings.Cut(command, applicationExtension+"/")
	if !isInside {
		return command
	}
	return before + applicationExtension
}

func nameOfApplication(command string) string {
	return strings.TrimSuffix(filepath.Base(bundleOf(command)), applicationExtension)
}
