package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"
)

// These places come from mods. Only the idea and the colors do: the art is made for Elo.

var Aether = Theme{
	Name: "Aether",
	Palette: Palette{
		Text:      lipgloss.Color("#F4F7FF"),
		Muted:     lipgloss.Color("#B4BFDB"),
		Accent:    lipgloss.Color("#F2D06B"),
		Structure: lipgloss.Color("#9ED8F5"),
		Selection: lipgloss.Color("#C8E6A8"),
		Alert:     lipgloss.Color("#FFB86B"),
		Ink:       lipgloss.Color("#0B1020"),
		Panel:     lipgloss.Color("#2B3550"),
		Stone:     lipgloss.Color("#56628A"),
		StoneLit:  lipgloss.Color("#A9B6D8"),
		StoneDark: lipgloss.Color("#1B2238"),
		Wood:      lipgloss.Color("#B08D4A"),
		WoodLit:   lipgloss.Color("#F0D48A"),
		WoodDark:  lipgloss.Color("#5E4A24"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#7EA9E8"),
		SkyBottom: lipgloss.Color("#F7E9C6"),
		Cloud:     lipgloss.Color("#FFFFFF"),
		Surface:   lipgloss.Color("#A9D8B0"),
		Soil:      lipgloss.Color("#B4B8C6"),
		Things: []Thing{
			{Art: island, Position: Floating, Spacing: 57, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#A9D8B0"),
				'l': lipgloss.Color("#C9EBC9"),
				's': lipgloss.Color("#B4B8C6"),
				'd': lipgloss.Color("#979CB0"),
				'y': lipgloss.Color("#F0C95A"),
				't': lipgloss.Color("#8C7B66"),
			}},
			{Art: goldenTree, Position: Standing, Spacing: 27, Colors: map[rune]color.Color{
				'y': lipgloss.Color("#F0C95A"),
				'l': lipgloss.Color("#FBE39A"),
				'd': lipgloss.Color("#D3A63C"),
				't': lipgloss.Color("#8C7B66"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#FFF4CF"), Drift: image.Pt(-1, 0)},
	},
}

var TwilightForest = Theme{
	Name: "Twilight Forest",
	Palette: Palette{
		Text:      lipgloss.Color("#ECEAFB"),
		Muted:     lipgloss.Color("#A9A4D0"),
		Accent:    lipgloss.Color("#8FD07A"),
		Structure: lipgloss.Color("#B9A2F0"),
		Selection: lipgloss.Color("#F0DC82"),
		Alert:     lipgloss.Color("#F5B84A"),
		Ink:       lipgloss.Color("#080714"),
		Panel:     lipgloss.Color("#1D1B33"),
		Stone:     lipgloss.Color("#423E66"),
		StoneLit:  lipgloss.Color("#8A84B8"),
		StoneDark: lipgloss.Color("#100E1F"),
		Wood:      lipgloss.Color("#5B4636"),
		WoodLit:   lipgloss.Color("#9C7A58"),
		WoodDark:  lipgloss.Color("#2C2119"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#1B1740"),
		SkyBottom: lipgloss.Color("#6A4E9A"),
		Surface:   lipgloss.Color("#2F5A34"),
		Soil:      lipgloss.Color("#3F3226"),
		Things: []Thing{
			{Art: farTrunk, Position: Standing, Spacing: 17, Colors: map[rune]color.Color{
				't': lipgloss.Color("#352C5A"),
			}},
			{Art: giantTree, Position: Standing, Spacing: 29, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#2C5B38"),
				'l': lipgloss.Color("#3F7A48"),
				't': lipgloss.Color("#3E2E28"),
				'b': lipgloss.Color("#57423A"),
			}},
			{Art: mushroom, Position: Standing, Spacing: 23, Colors: map[rune]color.Color{
				'c': lipgloss.Color("#C24A4A"),
				'l': lipgloss.Color("#F3E3D3"),
				's': lipgloss.Color("#D9C9B4"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#D8F07A"), Drift: image.Pt(-1, 0)},
	},
}

var Betweenlands = Theme{
	Name: "Betweenlands",
	Palette: Palette{
		Text:      lipgloss.Color("#F0EEDC"),
		Muted:     lipgloss.Color("#B3AC8A"),
		Accent:    lipgloss.Color("#B4CC5A"),
		Structure: lipgloss.Color("#7FC8B0"),
		Selection: lipgloss.Color("#E0BE6A"),
		Alert:     lipgloss.Color("#F2A93B"),
		Ink:       lipgloss.Color("#0C0B06"),
		Panel:     lipgloss.Color("#2A2618"),
		Stone:     lipgloss.Color("#535038"),
		StoneLit:  lipgloss.Color("#9A9670"),
		StoneDark: lipgloss.Color("#19170E"),
		Wood:      lipgloss.Color("#5E6A3A"),
		WoodLit:   lipgloss.Color("#98A662"),
		WoodDark:  lipgloss.Color("#2C331B"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#3F4F3A"),
		SkyBottom: lipgloss.Color("#93A06A"),
		Surface:   lipgloss.Color("#4B5F45"),
		Soil:      lipgloss.Color("#4A3D28"),
		Glow:      lipgloss.Color("#6E8A5C"),
		Things: []Thing{
			{Art: farTrunk, Position: Standing, Spacing: 21, Colors: map[rune]color.Color{
				't': lipgloss.Color("#5C6B48"),
			}},
			{Art: swampTree, Position: Standing, Spacing: 30, Colors: map[rune]color.Color{
				'm': lipgloss.Color("#55702F"),
				'l': lipgloss.Color("#6F8C3C"),
				't': lipgloss.Color("#4A3B28"),
			}},
			{Art: glowcap, Position: Standing, Spacing: 18, Colors: map[rune]color.Color{
				'c': lipgloss.Color("#5FC9B4"),
				'l': lipgloss.Color("#C6F5E6"),
				's': lipgloss.Color("#C9BE9A"),
			}},
			{Art: reeds, Position: Standing, Spacing: 12, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#6C8038"),
				'b': lipgloss.Color("#6B4A2B"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#C6D67A"), Drift: image.Pt(-1, -1)},
	},
}

var Undergarden = Theme{
	Name: "Undergarden",
	Palette: Palette{
		Text:      lipgloss.Color("#E6EDF7"),
		Muted:     lipgloss.Color("#98A9C4"),
		Accent:    lipgloss.Color("#82B4FF"),
		Structure: lipgloss.Color("#F2A65A"),
		Selection: lipgloss.Color("#A9E0C8"),
		Alert:     lipgloss.Color("#F5C04F"),
		Ink:       lipgloss.Color("#070B14"),
		Panel:     lipgloss.Color("#1B2233"),
		Stone:     lipgloss.Color("#3F4A66"),
		StoneLit:  lipgloss.Color("#8492B4"),
		StoneDark: lipgloss.Color("#0F1420"),
		Wood:      lipgloss.Color("#6A4B3A"),
		WoodLit:   lipgloss.Color("#B88258"),
		WoodDark:  lipgloss.Color("#33241C"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#0C1220"),
		SkyBottom: lipgloss.Color("#223450"),
		Ceiling:   lipgloss.Color("#3A3F4F"),
		Surface:   lipgloss.Color("#2F7F86"),
		Soil:      lipgloss.Color("#464A59"),
		Glow:      lipgloss.Color("#6FA8F0"),
		Things: []Thing{
			{Art: droopvine, Position: Hanging, Spacing: 12, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#3D8F8A"),
				'c': lipgloss.Color("#9FE8F5"),
			}},
			{Art: smogstem, Position: Standing, Spacing: 26, Colors: map[rune]color.Color{
				't': lipgloss.Color("#26304A"),
				'b': lipgloss.Color("#36436A"),
				'l': lipgloss.Color("#3F74A8"),
				'g': lipgloss.Color("#5A97CC"),
			}},
			{Art: gourd, Position: Standing, Spacing: 22, Colors: map[rune]color.Color{
				'o': lipgloss.Color("#E88A3A"),
				'd': lipgloss.Color("#B8622A"),
				'y': lipgloss.Color("#FFD98A"),
				'g': lipgloss.Color("#3D8F8A"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#7FB2E8"), Drift: image.Pt(0, -1)},
	},
}
