package platform

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

const warpAddress = "warp://launch/Elo%20CLI"

// knownTerminals starts with the ones that most systems bring.
var knownTerminals = []update.Terminal{
	{ID: "warp-terminal", Label: "Warp", Command: "warp-terminal", Mode: update.WarpFile},
	{ID: "kitty", Label: "Kitty", Command: "kitty", Mode: update.Direct},
	{ID: "gnome-terminal", Label: "GNOME Terminal", Command: "gnome-terminal", Mode: update.AfterDashes},
	{ID: "ptyxis", Label: "Ptyxis", Command: "ptyxis", Mode: update.AfterDashes},
	{ID: "kgx", Label: "GNOME Console", Command: "kgx", Mode: update.AfterDashes},
	{ID: "konsole", Label: "Konsole", Command: "konsole", Mode: update.AfterE},
	{ID: "xfce4-terminal", Label: "Xfce Terminal", Command: "xfce4-terminal", Mode: update.XfceCommand},
	{ID: "mate-terminal", Label: "MATE Terminal", Command: "mate-terminal", Mode: update.AfterDashes},
	{ID: "tilix", Label: "Tilix", Command: "tilix", Mode: update.AfterE},
	{ID: "terminator", Label: "Terminator", Command: "terminator", Mode: update.AfterX},
	{ID: "ghostty", Label: "Ghostty", Command: "ghostty", Mode: update.AfterE},
	{ID: "wezterm", Label: "WezTerm", Command: "wezterm", Mode: update.WezTermStart},
	{ID: "alacritty", Label: "Alacritty", Command: "alacritty", Mode: update.AfterE},
	{ID: "rio", Label: "Rio", Command: "rio", Mode: update.AfterE},
	{ID: "cosmic-term", Label: "COSMIC Terminal", Command: "cosmic-term", Mode: update.AfterE},
	{ID: "deepin-terminal", Label: "Deepin Terminal", Command: "deepin-terminal", Mode: update.AfterX},
	{ID: "elementary-terminal", Label: "elementary Terminal", Command: "io.elementary.terminal", Mode: update.AfterX},
	{ID: "foot", Label: "foot", Command: "foot", Mode: update.Direct},
	{ID: "footclient", Label: "foot client", Command: "footclient", Mode: update.Direct},
	{ID: "qterminal", Label: "QTerminal", Command: "qterminal", Mode: update.AfterE},
	{ID: "lxterminal", Label: "LXTerminal", Command: "lxterminal", Mode: update.AfterE},
	{ID: plainTerminal, Label: "XTerm", Command: "xterm", Mode: update.AfterE},
	{ID: plainTerminal, Label: "UXTerm", Command: "uxterm", Mode: update.AfterE},
}

// plainTerminal opens small, with an old font and few colors, so it is the last suggestion.
const plainTerminal = "xterm"

var appleTerminal = update.Terminal{ID: "apple-terminal", Label: "Apple Terminal", Command: "open", Mode: update.AppleTerminal}

func (d Desktop) known() []update.Terminal {
	if d.system == "darwin" {
		return append([]update.Terminal{appleTerminal}, knownTerminals...)
	}
	return knownTerminals
}

// FindTerminal also accepts the name that the menu of the system shows. It assumes that a
// terminal it does not know accepts -e, as most do.
func (d Desktop) FindTerminal(command string) (found update.Terminal, exists bool) {
	path, exists := d.locate(command)
	if !exists {
		return d.findByLabel(command)
	}
	if known, isKnown := d.knownAs(filepath.Base(command)); isKnown {
		known.Command = path
		return known, true
	}
	declared := d.declaredTerminals()
	index := slices.IndexFunc(declared, func(terminal update.Terminal) bool { return terminal.Command == path })
	if index >= 0 {
		return declared[index], true
	}
	return update.Terminal{ID: update.CustomTerminal, Label: filepath.Base(command), Command: path, Mode: update.AfterE}, true
}

func (d Desktop) locate(command string) (path string, exists bool) {
	path, err := d.lookPath(command)
	if err != nil {
		return "", false
	}
	path, err = filepath.Abs(path)
	return path, err == nil
}

func (d Desktop) knownAs(name string) (known update.Terminal, isKnown bool) {
	terminals := d.known()
	index := slices.IndexFunc(terminals, func(terminal update.Terminal) bool { return terminal.Command == name })
	if index < 0 {
		return update.Terminal{}, false
	}
	return terminals[index], true
}

func (d Desktop) findByLabel(label string) (found update.Terminal, exists bool) {
	terminals := d.Terminals()
	index := slices.IndexFunc(terminals, func(terminal update.Terminal) bool { return strings.EqualFold(terminal.Label, label) })
	if index < 0 {
		return update.Terminal{}, false
	}
	return terminals[index], true
}

// Terminals returns the ones that are installed, starting with the one in use.
func (d Desktop) Terminals() []update.Terminal {
	var installed []update.Terminal
	for _, terminal := range d.known() {
		if path, exists := d.locate(terminal.Command); exists {
			terminal.Command = path
			installed = append(installed, terminal)
		}
	}
	installed = append(installed, d.declaredTerminals()...)
	inUse := d.terminalInUse()
	slices.SortStableFunc(installed, func(first, second update.Terminal) int {
		return rank(first, inUse) - rank(second, inUse)
	})
	return installed
}

func rank(terminal update.Terminal, inUse string) int {
	switch terminal.ID {
	case inUse:
		return 0
	case plainTerminal:
		return 2
	}
	return 1
}

// marksOfTerminals are variables that only one terminal sets. TERM does not help: most say
// that they are XTerm.
var marksOfTerminals = []struct{ variable, value, terminal string }{
	{"TERM_PROGRAM", "WarpTerminal", "warp-terminal"},
	{"TERM_PROGRAM", "kitty", "kitty"},
	{"TERM_PROGRAM", "WezTerm", "wezterm"},
	{"TERM_PROGRAM", "ghostty", "ghostty"},
	{"TERM_PROGRAM", "rio", "rio"},
	{"PTYXIS_VERSION", "", "ptyxis"},
	{"GNOME_TERMINAL_SCREEN", "", "gnome-terminal"},
	{"KONSOLE_VERSION", "", "konsole"},
	{"TILIX_ID", "", "tilix"},
	{"TERMINATOR_UUID", "", "terminator"},
	{"KITTY_WINDOW_ID", "", "kitty"},
	{"ALACRITTY_WINDOW_ID", "", "alacritty"},
	{"XTERM_VERSION", "", plainTerminal},
}

func (d Desktop) terminalInUse() string {
	for _, mark := range marksOfTerminals {
		found := d.getenv(mark.variable)
		if found != "" && (mark.value == "" || found == mark.value) {
			return mark.terminal
		}
	}
	return ""
}

// argumentsToRun returns what makes a terminal open a program.
func argumentsToRun(terminal update.Terminal, program string) []string {
	if terminal.ID == plainTerminal {
		return readablePlainTerminal(program)
	}
	switch terminal.Mode {
	case update.AppleTerminal:
		return []string{"-a", "Terminal", program}
	case update.WarpFile:
		return []string{warpAddress}
	case update.AfterDashes:
		return []string{"--", program}
	case update.AfterE:
		return []string{"-e", program}
	case update.AfterX:
		return []string{"-x", program}
	case update.XfceCommand:
		return []string{"--command=" + program}
	case update.WezTermStart:
		return []string{"start", "--", program}
	}
	return []string{program}
}

// readablePlainTerminal asks for all colors, a scalable font, and space for the windows of
// Elo. XTerm has all of it, but turned off.
func readablePlainTerminal(program string) []string {
	return []string{
		"-tn", "xterm-256color", "-fa", "Monospace", "-fs", "11", "-geometry", "120x36",
		"-e", "env", "COLORTERM=truecolor", program,
	}
}

// OpenIn puts a terminal in the place of this process.
func OpenIn(terminal update.Terminal, program string) error {
	return Become(terminal.Command, argumentsToRun(terminal, program)...)
}
