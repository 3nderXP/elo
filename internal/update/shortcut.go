package update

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
)

// CustomTerminal is the ID of a terminal that Elo does not know.
const CustomTerminal = "custom"

type Terminal struct {
	ID      string
	Label   string
	Command string
	Mode    LaunchMode
}

// Shortcut opens Elo from the menu of the system.
type Shortcut struct {
	IsEnabled bool
	Terminal  Terminal
	Path      string
	// WarpFile is needed because Warp does not accept a program to run.
	WarpFile string
}

// Desktop is the graphical environment of the user.
type Desktop interface {
	// FindTerminal accepts the name of a command, a path, or the name in the menu.
	FindTerminal(command string) (found Terminal, exists bool)
	// Terminals returns the ones that are installed, starting with the one in use.
	Terminals() []Terminal
	// Place chooses where the shortcut goes. It fails when something else is there.
	Place(terminal Terminal) (Shortcut, error)
	Create(shortcut Shortcut, installed Installation, command string) error
	// Remove deletes only what Elo created.
	Remove(shortcut Shortcut) error
}
