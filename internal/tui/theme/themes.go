package theme

import (
	"image"
	"image/color"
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
		Things: []Thing{
			{Art: mountains, Position: Standing, Spacing: 83, Colors: map[rune]color.Color{
				'm': lipgloss.Color("#86AEDA"),
				's': lipgloss.Color("#7AA1CF"),
				'w': lipgloss.Color("#EAF3FB"),
			}},
			{Art: oak, Position: Standing, Spacing: 29, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#4F8A38"),
				'l': lipgloss.Color("#68A34B"),
				'd': lipgloss.Color("#3C6E2B"),
				't': lipgloss.Color("#6B4A2E"),
				'b': lipgloss.Color("#553A24"),
			}},
			{Art: birch, Position: Standing, Spacing: 43, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#8DB95C"),
				'l': lipgloss.Color("#A9CF78"),
				'd': lipgloss.Color("#6F9A45"),
				'w': lipgloss.Color("#E8E6DE"),
				'b': lipgloss.Color("#4A4642"),
			}},
			{Art: tuft, Position: Standing, Spacing: 9, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#5C8F3E"),
			}},
			{Art: flowers, Position: Standing, Spacing: 23, Colors: map[rune]color.Color{
				'r': lipgloss.Color("#D8413A"),
				'y': lipgloss.Color("#F4D03F"),
				'b': lipgloss.Color("#6E8BE0"),
				's': lipgloss.Color("#4F8A38"),
			}},
			{Art: sheep, Position: Standing, Spacing: 61, Colors: map[rune]color.Color{
				'w': lipgloss.Color("#F2F0EA"),
				'd': lipgloss.Color("#D6D2C8"),
				'f': lipgloss.Color("#C9A58A"),
				'e': lipgloss.Color("#2B2320"),
			}},
			{Art: bee, Position: Floating, Spacing: 67, Colors: map[rune]color.Color{
				'y': lipgloss.Color("#F2B632"),
				'k': lipgloss.Color("#4A3020"),
				'w': lipgloss.Color("#E8F4FB"),
				'e': lipgloss.Color("#1F1612"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#F7F9E4"), Drift: image.Pt(-1, 0)},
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
		Surface:   lipgloss.Color("#B0303A"),
		Soil:      lipgloss.Color("#5C2626"),
		Ceiling:   lipgloss.Color("#4A1A1C"),
		Glow:      lipgloss.Color("#F2913A"),
		Things: []Thing{
			{Art: fortress, Position: Standing, Spacing: 83, Colors: map[rune]color.Color{
				'b': lipgloss.Color("#38141A"),
				'd': lipgloss.Color("#22090D"),
			}},
			{Art: glowstone, Position: Hanging, Spacing: 37, Colors: map[rune]color.Color{
				'y': lipgloss.Color("#E9A94A"),
				'l': lipgloss.Color("#FBE09A"),
			}},
			{Art: weepingVine, Position: Hanging, Spacing: 11, Colors: map[rune]color.Color{
				'r': lipgloss.Color("#A3232C"),
				'o': lipgloss.Color("#F2913A"),
			}},
			{Art: ghast, Position: Floating, Spacing: 79, Colors: map[rune]color.Color{
				'w': lipgloss.Color("#EFEFF4"),
				's': lipgloss.Color("#C9C9D6"),
				'e': lipgloss.Color("#6A6A78"),
				't': lipgloss.Color("#A9A9BA"),
			}},
			{Art: warpedFungus, Position: Standing, Spacing: 47, Colors: map[rune]color.Color{
				'c': lipgloss.Color("#1C9E86"),
				'l': lipgloss.Color("#F7B45A"),
				'd': lipgloss.Color("#137062"),
				's': lipgloss.Color("#3A7F7C"),
				't': lipgloss.Color("#2A5F60"),
			}},
			{Art: crimsonFungus, Position: Standing, Spacing: 31, Colors: map[rune]color.Color{
				'r': lipgloss.Color("#96202A"),
				'l': lipgloss.Color("#F7B45A"),
				'd': lipgloss.Color("#741820"),
				's': lipgloss.Color("#7E3150"),
				't': lipgloss.Color("#5E2340"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#F0803C"), Drift: image.Pt(1, -1)},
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
		Surface:   lipgloss.Color("#E3E0A8"),
		Soil:      lipgloss.Color("#B9B57C"),
		Things: []Thing{
			{Art: endCity, Position: Standing, Spacing: 89, Colors: map[rune]color.Color{
				'p': lipgloss.Color("#8F6A93"),
				'q': lipgloss.Color("#6D4E73"),
				'w': lipgloss.Color("#D9B8E8"),
				'b': lipgloss.Color("#C75FD6"),
				'e': lipgloss.Color("#A6A272"),
			}},
			{Art: endIsland, Position: Floating, Spacing: 59, Colors: map[rune]color.Color{
				'e': lipgloss.Color("#D5D29A"),
				'l': lipgloss.Color("#EFECC0"),
				's': lipgloss.Color("#A19D6C"),
				'd': lipgloss.Color("#827E57"),
				'c': lipgloss.Color("#7D5A80"),
				'f': lipgloss.Color("#E2C2E8"),
			}},
			{Art: obsidianTower, Position: Standing, Spacing: 41, Colors: map[rune]color.Color{
				'k': lipgloss.Color("#2B1E45"),
				'o': lipgloss.Color("#523C7C"),
				'p': lipgloss.Color("#E27FE0"),
				'h': lipgloss.Color("#FFE3FD"),
				'f': lipgloss.Color("#F2C14E"),
			}},
			{Art: chorus, Position: Standing, Spacing: 27, Colors: map[rune]color.Color{
				'c': lipgloss.Color("#8A6590"),
				'd': lipgloss.Color("#674A6D"),
				'f': lipgloss.Color("#E2C2E8"),
			}},
			{Art: enderman, Position: Standing, Spacing: 53, Colors: map[rune]color.Color{
				'k': lipgloss.Color("#0B0810"),
				'v': lipgloss.Color("#F2B8FF"),
				'p': lipgloss.Color("#B24BE0"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#B48CE0"), Drift: image.Pt(0, -1)},
	},
}
