package platform

import (
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/update"
)

// withoutTitleBar has what makes a terminal open only with what is inside of it, by its ID. It
// changes one window, and never the settings of the terminal.
var withoutTitleBar = map[string][]string{
	"kitty":      {"-o", "hide_window_decorations=yes"},
	"alacritty":  {"-o", `window.decorations="None"`},
	"ghostty":    {"--window-decoration=false"},
	"foot":       {"-o", "csd.preferred=none"},
	"footclient": {"-o", "csd.preferred=none"},
	"terminator": {"--borderless"},
	"tilix":      {"--window-style=borderless"},
	// Its menu would be alone at the top of the window.
	"xfce4-terminal": {"--hide-borders", "--hide-menubar"},
	// The border stays, because without it the window has no way to change its size. The bar of
	// the tabs looks like another title bar.
	"wezterm":          {"--config", `window_decorations="RESIZE"`, "--config", "hide_tab_bar_if_only_one_tab=true"},
	"windows-terminal": {"--focus"},
}

func (Desktop) CanHideTitleBar(terminal update.Terminal) bool {
	return len(titleBarArguments(terminal)) > 0
}

// titleBarArguments has nothing for a command that the user wrote, which is complete, and where
// the user types the command of Elo, because the terminal stays open after it.
func titleBarArguments(terminal update.Terminal) []string {
	receivesArguments := !isApplication(terminal.Command) || !slices.Contains(opensAsFile, terminal.Mode)
	if terminal.Mode == update.Written || terminal.Mode == update.ByHand || !receivesArguments {
		return nil
	}
	if arguments, isKnown := withoutTitleBar[terminal.ID]; isKnown {
		return arguments
	}
	// Before v0.12.0, the ones of Flatpak were saved as terminals that Elo does not know.
	return withoutTitleBar[flatpakTerminals[filepath.Base(terminal.Command)]]
}
