package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

// The place comes from a mod. Only the idea and the colors do: the art is made for Elo.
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
		SkyTop:    lipgloss.Color("#6E9FE6"),
		SkyBottom: lipgloss.Color("#F7E9C6"),
		Sky: []Thing{
			{
				Art: cloud, Position: Floating, Spacing: 47,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#FFFFFF"),
					's': lipgloss.Color("#DDE6F5"),
				},
			},
			{
				Art: smallCloud, Position: Floating, Spacing: 33,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#FFF6DC"),
					's': lipgloss.Color("#EFDDB4"),
				},
			},
		},
		Hills: []Land{
			{
				Shape:   distantIslands.Top,
				Below:   distantIslands.Bottom,
				Surface: lipgloss.Color("#B7DCC6"),
				Soil:    lipgloss.Color("#B9C3DC"),
				Cover:   0.4,
			},
			{
				Shape:   terrain.Hills(-2, terrain.Wave{Height: 0.6, Length: 9, Start: 0.2}, terrain.Wave{Height: 0.5, Length: 4}),
				Surface: lipgloss.Color("#FFFFFF"),
				Soil:    lipgloss.Color("#E6EDF9"),
				Cover:   0.6,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#FFF4CF"), Drift: image.Pt(-1, 0)},
		Things: []Thing{
			{
				Art: temple, Position: Standing, Spacing: 113,
				Colors: map[rune]color.Color{
					'm': lipgloss.Color("#E4E0EC"),
					's': lipgloss.Color("#BDB8CC"),
					'g': lipgloss.Color("#E9C66A"),
				},
			},
			{
				Art: goldenOak, Position: Standing, Spacing: 34, Stem: Stem{Rows: 1, Above: 1, Most: 4},
				Colors: map[rune]color.Color{
					'y': lipgloss.Color("#F0C95A"),
					'l': lipgloss.Color("#FBE39A"),
					'd': lipgloss.Color("#D3A63C"),
					't': lipgloss.Color("#7D6B57"),
					'b': lipgloss.Color("#65543F"),
				},
			},
			{
				Art: skyroot, Position: Standing, Spacing: 61, Stem: Stem{Rows: 1, Most: 4},
				Colors: map[rune]color.Color{
					'y': lipgloss.Color("#8FCB9B"),
					'l': lipgloss.Color("#B4E3B8"),
					'd': lipgloss.Color("#6CAA7C"),
					't': lipgloss.Color("#7D6B57"),
					'b': lipgloss.Color("#65543F"),
				},
			},
			{
				Art: flyingPig, Position: Floating, Spacing: 83,
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#F2AEB4"),
					'd': lipgloss.Color("#D98C95"),
					'w': lipgloss.Color("#FFFFFF"),
					's': lipgloss.Color("#D9E2F2"),
					'e': lipgloss.Color("#3A2226"),
				},
			},
			{
				Art: grass, Position: Standing, Spacing: 9,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#A5D99B"),
				},
			},
		},
		Ground: Land{
			Shape:   skyIslands.Top,
			Below:   skyIslands.Bottom,
			Surface: lipgloss.Color("#93CC8E"),
			Soil:    lipgloss.Color("#C0C4D2"),
			Cover:   0.4,
		},
	},
}

var (
	skyIslands     = terrain.Islands{Every: 12, Width: 10.5, Lowest: -0.5, Highest: 2.5, Depth: 2.5}
	distantIslands = terrain.Islands{Every: 8, Width: 5, Lowest: 3.5, Highest: 6.5, Depth: 1}
)

const temple = `
..........gg..........
........mmmmmm........
......mmmmmmmmmm......
...mmmmmmmggmmmmmmm...
.mmmmmmmmmggmmmmmmmmm.
ssssssssssssssssssssss
.mmmmmmmmmmmmmmmmmmmm.
..mmms...mmms...mmms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
...mms....mms....mms..
..mmms...mmms...mmms..
.mmmmmmmmmmmmmmmmmmmm.
ssssssssssssssssssssss`

const goldenOak = `
.....llllll.....
.....llyyyy.....
...llyyyyyyll...
...lyyyylyyyy...
.lyyyyyyyyyyyyl.
.yyylyyyyyyyyyy.
yyyyyyyyyylyyyyd
yyyyyylyyyyyyydd
dyyyyyyyyyyyyddd
.ddyyddyyyddddd.
..dd..dttbdd.d..
.......ttb......
.......ttb......
.......ttb......
.......ttb......
......tttbb.....`

const skyroot = `
...llll...
...lyyy...
...yyyy...
.llyyyyll.
.lyyyyyyy.
.yyylyyyd.
lyyyyyyyyl
yyylyyyyyd
yyyyyyylyd
dyyydyyydd
dddddddddd
....tb....
....tb....
....tb....
....tb....
....tb....`

const flyingPig = `
......ww......
.....wwww..ww.
....wwwww.www.
pp..swwsswwws.
pppppsswwsspp.
eppppppsspppp.
ppppppppppppp.
dpppppppppppd.
..ddddddddddd.
..dp.dp.dp.dp.`
