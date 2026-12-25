package platform

import (
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/update"
)

const warpAddress = "warp://launch/Elo%20CLI"

// knownTerminals starts with the ones that most systems bring.
var knownTerminals = []update.Terminal{
	{ID: "warp-terminal", Label: "Warp", Command: "warp-terminal", Mode: update.WarpFile},
	{ID: "kitty", Label: "Kitty", Command: "kitty", Mode: update.Direct},
	{ID: "gnome-terminal", Label: "GNOME Terminal", Command: "gnome-terminal", Mode: update.AfterDashes},
	{ID: "kgx", Label: "GNOME Console", Command: "kgx", Mode: update.AfterDashes},
	{ID: "konsole", Label: "Konsole", Command: "konsole", Mode: update.AfterE},
	{ID: "xfce4-terminal", Label: "Xfce Terminal", Command: "xfce4-terminal", Mode: update.XfceCommand},
	{ID: "mate-terminal", Label: "MATE Terminal", Command: "mate-terminal", Mode: update.AfterDashes},
	{ID: "tilix", Label: "Tilix", Command: "tilix", Mode: update.AfterE},
	{ID: "wezterm", Label: "WezTerm", Command: "wezterm", Mode: update.WezTermStart},
	{ID: "alacritty", Label: "Alacritty", Command: "alacritty", Mode: update.AfterE},
	{ID: "foot", Label: "foot", Command: "foot", Mode: update.Direct},
	{ID: "footclient", Label: "foot client", Command: "footclient", Mode: update.Direct},
	{ID: "qterminal", Label: "QTerminal", Command: "qterminal", Mode: update.AfterE},
	{ID: "lxterminal", Label: "LXTerminal", Command: "lxterminal", Mode: update.AfterE},
	{ID: "xterm", Label: "XTerm", Command: "xterm", Mode: update.AfterE},
}

var appleTerminal = update.Terminal{ID: "apple-terminal", Label: "Apple Terminal", Command: "open", Mode: update.AppleTerminal}

func (d Desktop) known() []update.Terminal {
	if d.system == "darwin" {
		return append([]update.Terminal{appleTerminal}, knownTerminals...)
	}
	return knownTerminals
}

// FindTerminal assumes that a terminal it does not know accepts -e, as most do.
func (d Desktop) FindTerminal(command string) (found update.Terminal, exists bool) {
	path, err := d.lookPath(command)
	if err != nil {
		return update.Terminal{}, false
	}
	if path, err = filepath.Abs(path); err != nil {
		return update.Terminal{}, false
	}
	name := filepath.Base(command)
	terminals := d.known()
	index := slices.IndexFunc(terminals, func(terminal update.Terminal) bool { return terminal.Command == name })
	if index < 0 {
		return update.Terminal{ID: update.CustomTerminal, Label: name, Command: path, Mode: update.AfterE}, true
	}
	found = terminals[index]
	found.Command = path
	return found, true
}

// Terminals returns the ones that are installed, starting with the one in use.
func (d Desktop) Terminals() []update.Terminal {
	var installed []update.Terminal
	for _, terminal := range d.known() {
		if found, exists := d.FindTerminal(terminal.Command); exists {
			installed = append(installed, found)
		}
	}
	inUse := d.terminalInUse()
	slices.SortStableFunc(installed, func(first, second update.Terminal) int {
		return rank(first, inUse) - rank(second, inUse)
	})
	return installed
}

func rank(terminal update.Terminal, inUse string) int {
	if terminal.ID == inUse {
		return 0
	}
	return 1
}

func (d Desktop) terminalInUse() string {
	switch d.getenv("TERM_PROGRAM") {
	case "WarpTerminal":
		return "warp-terminal"
	case "kitty":
		return "kitty"
	case "WezTerm":
		return "wezterm"
	}
	if d.getenv("GNOME_TERMINAL_SCREEN") != "" {
		return "gnome-terminal"
	}
	if d.getenv("KONSOLE_VERSION") != "" {
		return "konsole"
	}
	return ""
}

// argumentsToRun returns what makes a terminal open a program.
func argumentsToRun(mode update.LaunchMode, program string) []string {
	switch mode {
	case update.AppleTerminal:
		return []string{"-a", "Terminal", program}
	case update.WarpFile:
		return []string{warpAddress}
	case update.AfterDashes:
		return []string{"--", program}
	case update.AfterE:
		return []string{"-e", program}
	case update.XfceCommand:
		return []string{"--command=" + program}
	case update.WezTermStart:
		return []string{"start", "--", program}
	}
	return []string{program}
}

// OpenIn puts a terminal in the place of this process.
func OpenIn(terminal update.Terminal, program string) error {
	return Become(terminal.Command, argumentsToRun(terminal.Mode, program)...)
}
