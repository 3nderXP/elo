package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"
)

var CherryGrove = Theme{
	Name: "Cherry Grove",
	Palette: Palette{
		Text:      lipgloss.Color("#FBEFF4"),
		Muted:     lipgloss.Color("#CDA9B8"),
		Accent:    lipgloss.Color("#F5A9C8"),
		Structure: lipgloss.Color("#B5D98E"),
		Selection: lipgloss.Color("#F7DDB5"),
		Alert:     lipgloss.Color("#F2C14E"),
		Ink:       lipgloss.Color("#1A0B12"),
		Panel:     lipgloss.Color("#3A2330"),
		Stone:     lipgloss.Color("#6B4C59"),
		StoneLit:  lipgloss.Color("#B58F9E"),
		StoneDark: lipgloss.Color("#2A1822"),
		Wood:      lipgloss.Color("#A85C74"),
		WoodLit:   lipgloss.Color("#E295AE"),
		WoodDark:  lipgloss.Color("#5A2D3C"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#7FB4EA"),
		SkyBottom: lipgloss.Color("#F9D3E3"),
		Cloud:     lipgloss.Color("#FDF3F7"),
		Surface:   lipgloss.Color("#86B95A"),
		Soil:      lipgloss.Color("#7A5537"),
		Glow:      lipgloss.Color("#F2A9C6"),
		Things: []Thing{
			{Art: cherryTree, Position: Standing, Spacing: 24, Colors: map[rune]color.Color{
				'p': lipgloss.Color("#F2A9C6"),
				'l': lipgloss.Color("#FAD0E0"),
				'd': lipgloss.Color("#D987A9"),
				't': lipgloss.Color("#4A2A34"),
			}},
			{Art: petals, Position: Standing, Spacing: 13, Colors: map[rune]color.Color{
				'p': lipgloss.Color("#F7C6D9"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#F7BCD3"), Drift: image.Pt(-1, 1)},
	},
}

var LushCaves = Theme{
	Name: "Lush Caves",
	Palette: Palette{
		Text:      lipgloss.Color("#F0F5E6"),
		Muted:     lipgloss.Color("#A8B598"),
		Accent:    lipgloss.Color("#9BD05A"),
		Structure: lipgloss.Color("#E79AD0"),
		Selection: lipgloss.Color("#F4B04E"),
		Alert:     lipgloss.Color("#FFD75E"),
		Ink:       lipgloss.Color("#0B1007"),
		Panel:     lipgloss.Color("#1F2A1A"),
		Stone:     lipgloss.Color("#4B5644"),
		StoneLit:  lipgloss.Color("#8F9C84"),
		StoneDark: lipgloss.Color("#141B10"),
		Wood:      lipgloss.Color("#6B5A3A"),
		WoodLit:   lipgloss.Color("#A99058"),
		WoodDark:  lipgloss.Color("#35301C"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#141C12"),
		SkyBottom: lipgloss.Color("#2C4026"),
		Ceiling:   lipgloss.Color("#4C6B2E"),
		Surface:   lipgloss.Color("#6B9438"),
		Soil:      lipgloss.Color("#575C62"),
		Things: []Thing{
			{Art: berryVine, Position: Hanging, Spacing: 9, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#5E8A35"),
				'o': lipgloss.Color("#F9B84E"),
			}},
			{Art: longVine, Position: Hanging, Spacing: 23, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#4F7A2E"),
				'o': lipgloss.Color("#F9B84E"),
			}},
			{Art: blossom, Position: Hanging, Spacing: 47, Colors: map[rune]color.Color{
				'p': lipgloss.Color("#E98BC9"),
				'l': lipgloss.Color("#F7C3E6"),
				'g': lipgloss.Color("#5E8A35"),
				'y': lipgloss.Color("#F4D35E"),
			}},
			{Art: azalea, Position: Standing, Spacing: 31, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#7DA845"),
				'd': lipgloss.Color("#5C8233"),
				'p': lipgloss.Color("#E07BC5"),
				't': lipgloss.Color("#6B4E33"),
			}},
			{Art: dripleaf, Position: Standing, Spacing: 19, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#8CC152"),
				's': lipgloss.Color("#5E8A35"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#A7C46A"), Drift: image.Pt(0, 1)},
	},
}

var DeepDark = Theme{
	Name: "Deep Dark",
	Palette: Palette{
		Text:      lipgloss.Color("#E3F1F2"),
		Muted:     lipgloss.Color("#8FA9AD"),
		Accent:    lipgloss.Color("#3FD0D4"),
		Structure: lipgloss.Color("#9DBCE8"),
		Selection: lipgloss.Color("#D9D2B0"),
		Alert:     lipgloss.Color("#F0C04A"),
		Ink:       lipgloss.Color("#04090B"),
		Panel:     lipgloss.Color("#0F1B20"),
		Stone:     lipgloss.Color("#33424A"),
		StoneLit:  lipgloss.Color("#74868E"),
		StoneDark: lipgloss.Color("#0A1114"),
		Wood:      lipgloss.Color("#1E5A66"),
		WoodLit:   lipgloss.Color("#3FA3AE"),
		WoodDark:  lipgloss.Color("#0C2A31"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#04070A"),
		SkyBottom: lipgloss.Color("#0E1E26"),
		Ceiling:   lipgloss.Color("#2A2D35"),
		Surface:   lipgloss.Color("#0C3A44"),
		Soil:      lipgloss.Color("#25282F"),
		Glow:      lipgloss.Color("#2BC9CF"),
		Things: []Thing{
			{Art: pillar, Position: Standing, Spacing: 52, Colors: map[rune]color.Color{
				'd': lipgloss.Color("#1C2028"),
				'l': lipgloss.Color("#2B303A"),
				'c': lipgloss.Color("#56E0E6"),
			}},
			{Art: lantern, Position: Hanging, Spacing: 33, Colors: map[rune]color.Color{
				'k': lipgloss.Color("#3B414C"),
				'c': lipgloss.Color("#6BE6EC"),
				'w': lipgloss.Color("#D6FBFC"),
			}},
			{Art: shrieker, Position: Standing, Spacing: 37, Colors: map[rune]color.Color{
				'w': lipgloss.Color("#D9D2B0"),
				's': lipgloss.Color("#0F4A56"),
				'c': lipgloss.Color("#2BC9CF"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#2E8F98"), Drift: image.Pt(0, -1)},
	},
}

var OceanMonument = Theme{
	Name: "Ocean Monument",
	Palette: Palette{
		Text:      lipgloss.Color("#E8F6F5"),
		Muted:     lipgloss.Color("#9CC0C3"),
		Accent:    lipgloss.Color("#6FD6B8"),
		Structure: lipgloss.Color("#8CC4F0"),
		Selection: lipgloss.Color("#F2D58A"),
		Alert:     lipgloss.Color("#FFC94D"),
		Ink:       lipgloss.Color("#04121A"),
		Panel:     lipgloss.Color("#122A33"),
		Stone:     lipgloss.Color("#2F5A62"),
		StoneLit:  lipgloss.Color("#7FB0B0"),
		StoneDark: lipgloss.Color("#0A1D24"),
		Wood:      lipgloss.Color("#3F8478"),
		WoodLit:   lipgloss.Color("#8AD0BC"),
		WoodDark:  lipgloss.Color("#1B4540"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#3A97C4"),
		SkyBottom: lipgloss.Color("#0C2F58"),
		Surface:   lipgloss.Color("#C9BB86"),
		Soil:      lipgloss.Color("#948A6C"),
		Things: []Thing{
			{Art: monument, Position: Standing, Spacing: 86, Colors: map[rune]color.Color{
				'a': lipgloss.Color("#2F6E70"),
				'b': lipgloss.Color("#3F8A84"),
				'c': lipgloss.Color("#D9F2E6"),
			}},
			{Art: kelp, Position: Standing, Spacing: 11, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#4E8A3C"),
				'l': lipgloss.Color("#76B04E"),
			}},
			{Art: tallKelp, Position: Standing, Spacing: 27, Colors: map[rune]color.Color{
				'g': lipgloss.Color("#3F7834"),
				'l': lipgloss.Color("#6BA548"),
			}},
			{Art: coral, Position: Standing, Spacing: 21, Colors: map[rune]color.Color{
				'p': lipgloss.Color("#E0689A"),
				'y': lipgloss.Color("#EFC94C"),
			}},
			{Art: fish, Position: Floating, Spacing: 41, Colors: map[rune]color.Color{
				'o': lipgloss.Color("#F08A3C"),
				'w': lipgloss.Color("#FBE3C8"),
			}},
		},
		Motes: Motes{Color: lipgloss.Color("#A9DCEC"), Drift: image.Pt(0, -1)},
	},
}
