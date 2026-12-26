package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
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
		Sky: []Thing{
			{
				Art: cloud, Position: Floating, Spacing: 47,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#FFFAFC"),
					's': lipgloss.Color("#F2DAE5"),
				},
			},
			{
				Art: smallCloud, Position: Floating, Spacing: 33,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#FBEFF5"),
					's': lipgloss.Color("#F0D3E0"),
				},
			},
		},
		Hills: []Land{
			{
				Shape:   terrain.Hills(4, terrain.Wave{Height: 1.8, Length: 23, Start: 0.6}, terrain.Wave{Height: 0.9, Length: 7, Start: 0.1}),
				Surface: lipgloss.Color("#FBF3F7"),
				Soil:    lipgloss.Color("#A9A6C4"),
				Cover:   1.2,
			},
			{
				Shape:   terrain.Hills(1.8, terrain.Wave{Height: 1, Length: 15, Start: 0.2}, terrain.Wave{Height: 0.4, Length: 6}),
				Surface: lipgloss.Color("#E3A3BF"),
				Soil:    lipgloss.Color("#C98AA8"),
				Cover:   0.6,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#F7BCD3"), Drift: image.Pt(-1, 1)},
		Things: []Thing{
			{
				Art: cherryTree, Position: Standing, Spacing: 45, Stem: Stem{Rows: 1, Above: 1, Most: 5},
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#F2A9C6"),
					'l': lipgloss.Color("#FAD0E0"),
					'd': lipgloss.Color("#D987A9"),
					't': lipgloss.Color("#5A3540"),
					'b': lipgloss.Color("#432630"),
				},
			},
			{
				Art: youngCherry, Position: Standing, Spacing: 37, Stem: Stem{Rows: 1, Most: 3},
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#F2A9C6"),
					'l': lipgloss.Color("#FAD0E0"),
					'd': lipgloss.Color("#D987A9"),
					't': lipgloss.Color("#5A3540"),
					'b': lipgloss.Color("#432630"),
				},
			},
			{
				Art: rabbit, Position: Standing, Spacing: 71,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#B58C68"),
					'd': lipgloss.Color("#94704F"),
					'e': lipgloss.Color("#3A2630"),
					'p': lipgloss.Color("#E9A9B4"),
				},
			},
			{
				Art: grass, Position: Standing, Spacing: 11,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#93C766"),
				},
			},
			{
				Art: petals, Position: Standing, Spacing: 12,
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#F7C6D9"),
					'g': lipgloss.Color("#6F9E48"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Hills(0.5, terrain.Wave{Height: 2.2, Length: 31, Start: 0.15}, terrain.Wave{Height: 0.3, Length: 9}),
			Surface: lipgloss.Color("#86B95A"),
			Soil:    lipgloss.Color("#8A6243"),
			Cover:   0.3,
		},
	},
}

const cherryTree = `
.......llllllll.........
.......llpppppp.........
...llllpppppppppppll....
...llpppppplppppppll....
.llppppppppppppppppppll.
.lppplppppppppppplppppp.
ppppppppppplpppppppppppd
pplpppppppppppppppplpppd
ppppppdppppppppdpppppppd
dpppdddppppppdddpppppddd
dddd.dddppppdddd.dddd.dd
.dd...dtt..ttd....dd..d.
..d....tt..tb.....d.....
.......ttt.tb...........
........ttttb...........
.........ttb............
.........ttb............
.........ttb............
.........ttb............
........tttbb...........`

const youngCherry = `
...llllll...
...lppppp...
.llppppplll.
.lppplppppp.
ppppppppppld
pplppppppppd
pppppppplpdd
dpdpppppdddd
.dddttddd.d.
.d...tb...d.
.....tb.....
....ttb.....
....tb......
....tb......`

const rabbit = `
.....ww.
.....ww.
....wwww
.wwwwwew
wwwwwwwp
wwwwwww.
ddwwwdd.`

const petals = `
.p....p..
ppp..ppp.
.g.p..g.p`
