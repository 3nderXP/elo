package update

import (
	"cmp"
	"path/filepath"
	"strings"
)

// LaunchMode is how a terminal receives the program that it must run. The names are
// stored, so they never change.
type LaunchMode string

const (
	Direct        LaunchMode = "direct"
	AfterDashes   LaunchMode = "double-dash"
	AfterE        LaunchMode = "dash-e"
	AfterX        LaunchMode = "dash-x"
	XfceCommand   LaunchMode = "xfce"
	WezTermStart  LaunchMode = "wezterm"
	WarpFile      LaunchMode = "warp"
	AppleTerminal LaunchMode = "mac-terminal"
	// The next ones are only for Windows.
	WezTermAlone    LaunchMode = "wezterm-alone"
	WindowsTerminal LaunchMode = "windows-terminal"
	PowerShell      LaunchMode = "powershell"
	ConsoleWindow   LaunchMode = "console"
	// Written has arguments that the user wrote.
	Written LaunchMode = "written"
	// ByHand opens only the terminal, and there the user types the command of Elo.
	ByHand LaunchMode = "by-hand"
)

// ProgramMark is the place of the program in a command that the user writes.
const ProgramMark = "{cmd}"

// CustomTerminal is the ID of a terminal that Elo does not know.
const CustomTerminal = "custom"

type Terminal struct {
	ID    string
	Label string
	// Command is a program, or an application of macOS.
	Command string
	Mode    LaunchMode
	// Arguments are the ones of Written, with a mark in the place of the program.
	Arguments string
	// IsGuess is true while nobody knows whether the terminal opens programs in this mode.
	IsGuess bool
	// HidesTitleBar comes from the preferences of each user, so it is not saved with the shortcut.
	HidesTitleBar bool
}

func (t Terminal) Name() string {
	return cmp.Or(t.Label, strings.TrimSuffix(filepath.Base(t.Command), ".app"))
}

// In returns the same terminal, opened in another way.
func (t Terminal) In(mode LaunchMode) Terminal {
	t.Mode, t.Arguments, t.IsGuess = mode, "", false
	return t
}

// OpensOnlyElo is true where the terminal only runs what is written in a file of its own.
func (t Terminal) OpensOnlyElo() bool { return t.Mode == WarpFile }

// Shortcut opens Elo from the menu of the system.
type Shortcut struct {
	IsEnabled bool
	Terminal  Terminal
	Path      string
	// LaunchFile is what the terminal reads, when it does not accept a program to run.
	LaunchFile string
}

// Desktop is where the user opens Elo: the menu of the system, its terminals, and the folders where they
// look for commands.
type Desktop interface {
	// FindTerminal accepts the name of a command, a path, the name in the menu, or a complete
	// command with the place of the program.
	FindTerminal(command string) (found Terminal, exists bool)
	// Terminals returns the ones that are installed, starting with the one in use.
	Terminals() []Terminal
	// Has tells whether a terminal is still installed.
	Has(terminal Terminal) bool
	// CanHideTitleBar tells whether a terminal can open without its title bar.
	CanHideTitleBar(terminal Terminal) bool
	// WaysToOpen returns the terminal in each mode that is worth a try, starting with its own.
	WaysToOpen(terminal Terminal) []Terminal
	// Open starts a terminal with a program. Many end at once, because another process of
	// theirs has the window, so only a problem in ended means something.
	Open(terminal Terminal, program string) (ended <-chan error, err error)
	// Place chooses where the shortcut goes. It fails when something else is there.
	Place(terminal Terminal) (Shortcut, error)
	Create(shortcut Shortcut, installed Installation, command string) error
	// Remove deletes only what Elo created.
	Remove(shortcut Shortcut) error
	// AddCommands makes the next terminals find the commands of a folder. isFound is false where only the
	// user can do it.
	AddCommands(folder string) (isFound bool, err error)
	RemoveCommands(folder string) error
}
