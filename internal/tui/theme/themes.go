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

// Overworld uses the colors of the website, defined in site/assets/css/style.css.
var Overworld = Theme{
	Name: "Overworld",
	Palette: Palette{
		Text:      lipgloss.Color("#F1F3EE"),
		Muted:     lipgloss.Color("#BBAD99"),
		Accent:    lipgloss.Color("#A5CC84"),
		Structure: lipgloss.Color("#9CCBE4"),
		Selection: lipgloss.Color("#E0B074"),
		Alert:     lipgloss.Color("#E8B339"),
		Ink:       lipgloss.Color("#0D0A08"),
		Panel:     lipgloss.Color("#38281D"),
		Stone:     lipgloss.Color("#5E5855"),
		StoneLit:  lipgloss.Color("#A9A4A1"),
		StoneDark: lipgloss.Color("#2B2826"),
		Wood:      lipgloss.Color("#8F6239"),
		WoodLit:   lipgloss.Color("#C6925C"),
		WoodDark:  lipgloss.Color("#4A3020"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#5B8FD6"),
		SkyBottom: lipgloss.Color("#A9CDF2"),
		Cloud:     lipgloss.Color("#F4F7FB"),
		Surface:   lipgloss.Color("#6FA04C"),
		Soil:      lipgloss.Color("#7A5537"),
	},
}

var Nether = Theme{
	Name: "Nether",
	Palette: Palette{
		Text:      lipgloss.Color("#F7E9E1"),
		Muted:     lipgloss.Color("#C49A8C"),
		Accent:    lipgloss.Color("#F59A4A"),
		Structure: lipgloss.Color("#5CC8BA"),
		Selection: lipgloss.Color("#F2C14E"),
		Alert:     lipgloss.Color("#FFD75E"),
		Ink:       lipgloss.Color("#140607"),
		Panel:     lipgloss.Color("#2C1517"),
		Stone:     lipgloss.Color("#5A3A3C"),
		StoneLit:  lipgloss.Color("#A77672"),
		StoneDark: lipgloss.Color("#1C0D0E"),
		Wood:      lipgloss.Color("#7A3A4A"),
		WoodLit:   lipgloss.Color("#B5606E"),
		WoodDark:  lipgloss.Color("#3A161F"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#240809"),
		SkyBottom: lipgloss.Color("#6B1D18"),
		Cloud:     lipgloss.Color("#8C3226"),
		Surface:   lipgloss.Color("#B0303A"),
		Soil:      lipgloss.Color("#5C2626"),
	},
}

var End = Theme{
	Name: "End",
	Palette: Palette{
		Text:      lipgloss.Color("#F2EEFA"),
		Muted:     lipgloss.Color("#AFA2C4"),
		Accent:    lipgloss.Color("#D3A0EE"),
		Structure: lipgloss.Color("#93D6C6"),
		Selection: lipgloss.Color("#E6E2A6"),
		Alert:     lipgloss.Color("#F0D35B"),
		Ink:       lipgloss.Color("#0D0814"),
		Panel:     lipgloss.Color("#211A2E"),
		Stone:     lipgloss.Color("#4C4160"),
		StoneLit:  lipgloss.Color("#9486AE"),
		StoneDark: lipgloss.Color("#140F1D"),
		Wood:      lipgloss.Color("#8C6A94"),
		WoodLit:   lipgloss.Color("#C3A0C6"),
		WoodDark:  lipgloss.Color("#43304C"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#0B0711"),
		SkyBottom: lipgloss.Color("#2B1D42"),
		Cloud:     lipgloss.Color("#4B3A63"),
		Surface:   lipgloss.Color("#E3E0A8"),
		Soil:      lipgloss.Color("#B9B57C"),
	},
}
