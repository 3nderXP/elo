package theme

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
)

// Catalog has the themes in the order they are offered. The first is the default.
type Catalog []Theme

// All has the themes of the program, without the ones that a user unlocked.
func All() Catalog {
	return Catalog{
		Overworld, Nether, End, CherryGrove, LushCaves, DeepDark, OceanMonument,
		Aether, TwilightForest, Betweenlands, Undergarden,
	}
}

// With adds a theme at the end, or in the place of the one with the same name.
func (c Catalog) With(added Theme) Catalog {
	if at := c.position(added.Name); at >= 0 {
		return slices.Replace(slices.Clone(c), at, at+1, added)
	}
	return append(slices.Clip(c), added)
}

// position ignores letter case, and is negative for an unknown name.
func (c Catalog) position(name string) int {
	return slices.IndexFunc(c, func(offered Theme) bool { return strings.EqualFold(offered.Name, name) })
}

// Named returns the default for an unknown name.
func (c Catalog) Named(name string) Theme { return c[max(0, c.position(name))] }

// After returns the theme that follows another, to try all of them.
func (c Catalog) After(name string) Theme { return c[(max(0, c.position(name))+1)%len(c)] }

func (c Catalog) Names() []string {
	names := make([]string, len(c))
	for i, offered := range c {
		names[i] = offered.Name
	}
	return names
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
