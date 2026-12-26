package theme

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
)

// All lists the themes in the order they are offered. The first is the default.
func All() []Theme {
	return []Theme{
		Overworld, Nether, End, CherryGrove, LushCaves, DeepDark, OceanMonument,
		Aether, TwilightForest, Betweenlands, Undergarden,
	}
}

// Named ignores letter case, and returns the default for an unknown name.
func Named(name string) Theme {
	themes := All()
	at := slices.IndexFunc(themes, func(offered Theme) bool { return strings.EqualFold(offered.Name, name) })
	return themes[max(0, at)]
}

// After returns the theme that follows another, to try all of them.
func After(name string) Theme {
	themes, current := All(), Named(name).Name
	at := slices.IndexFunc(themes, func(offered Theme) bool { return offered.Name == current })
	return themes[(at+1)%len(themes)]
}

// People recognize the window controls by color, so every theme shares them.
var trafficLights = Controls{
	Minimize: lipgloss.Color("#F5BD2E"),
	Maximize: lipgloss.Color("#3FC14A"),
	Close:    lipgloss.Color("#FF6157"),
}

var basic = Palette{
	Text:      lipgloss.BrightWhite,
	Muted:     lipgloss.White,
	Accent:    lipgloss.BrightGreen,
	Structure: lipgloss.BrightCyan,
	Selection: lipgloss.BrightYellow,
	Alert:     lipgloss.BrightYellow,
	Ink:       lipgloss.Black,
	Panel:     lipgloss.Black,
	Stone:     lipgloss.BrightBlack,
	StoneLit:  lipgloss.White,
	StoneDark: lipgloss.Black,
	Wood:      lipgloss.Yellow,
	WoodLit:   lipgloss.BrightYellow,
	WoodDark:  lipgloss.Black,
	Controls: Controls{
		Minimize: lipgloss.BrightYellow,
		Maximize: lipgloss.BrightGreen,
		Close:    lipgloss.BrightRed,
	},
}
