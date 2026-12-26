package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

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
		Hills: []Land{
			{
				Shape:   terrain.Hills(3, terrain.Wave{Height: 1.6, Length: 21, Start: 0.3}, terrain.Wave{Height: 0.5, Length: 7}),
				Surface: lipgloss.Color("#1F5F8C"),
				Soil:    lipgloss.Color("#174F7A"),
				Cover:   0.3,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#A9DCEC"), Drift: image.Pt(0, -1)},
		Things: []Thing{
			{
				Art: monument, Position: Standing, Spacing: 131,
				Colors: map[rune]color.Color{
					'a': lipgloss.Color("#2F6E70"),
					'b': lipgloss.Color("#3F8A84"),
					'c': lipgloss.Color("#D9F2E6"),
					'd': lipgloss.Color("#225558"),
				},
			},
			{
				Art: guardian, Position: Floating, Spacing: 89,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#5E8F86"),
					'd': lipgloss.Color("#47716B"),
					's': lipgloss.Color("#E08A4A"),
					'w': lipgloss.Color("#F4EFE4"),
					'e': lipgloss.Color("#C2453E"),
				},
			},
			{
				Art: fish, Position: Floating, Spacing: 47,
				Colors: map[rune]color.Color{
					'o': lipgloss.Color("#F08A3C"),
					'w': lipgloss.Color("#FBE3C8"),
					'e': lipgloss.Color("#2B1A12"),
				},
			},
			{
				Art: tallKelp, Position: Standing, Spacing: 31, Stem: Stem{Rows: 5, Above: 3, Most: 3},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#3F7834"),
					'l': lipgloss.Color("#6BA548"),
				},
			},
			{
				Art: kelp, Position: Standing, Spacing: 13, Stem: Stem{Rows: 4, Above: 2, Most: 2},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#4E8A3C"),
					'l': lipgloss.Color("#76B04E"),
				},
			},
			{
				Art: brainCoral, Position: Standing, Spacing: 59,
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#D95C94"),
					'l': lipgloss.Color("#F08DB8"),
					'd': lipgloss.Color("#A83D70"),
				},
			},
			{
				Art: tubeCoral, Position: Standing, Spacing: 37,
				Colors: map[rune]color.Color{
					'b': lipgloss.Color("#4C78E0"),
					'l': lipgloss.Color("#7FA3F5"),
					'y': lipgloss.Color("#EFC94C"),
					'd': lipgloss.Color("#C99A2E"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Dunes(2, 9),
			Surface: lipgloss.Color("#DCCF9A"),
			Soil:    lipgloss.Color("#B8AB7E"),
			Cover:   0.5,
		},
	},
}

const monument = `
...........................cccc...........................
...........................aaaa...........................
.........................aaaaaaaa.........................
.........................abbaabba.........................
.........................abccccba.........................
.........................abbaabba.........................
.......................aaaaaaaaaaaa.......................
.......................abbbbbbbbbba.......................
.......................abdbdbbdbdba.......................
.......................abbbbbbbbbba.......................
......cc...............aabccbbccbaa...............cc......
......aa.............aaaaaaaaaaaaaaaa.............aa......
....aaaaaa...........abbbbbbbbbbbbbba...........aaaaaa....
....abccba...........abdbdbdbbdbdbdba...........abccba....
....abbbba.........aaabbbbbbbbbbbbbbaaa.........abbbba....
..aaaaaaaaaa.......abbbbbccbbbbccbbbbba.......aaaaaaaaaa..
..abbdbbdbbaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaabbdbbdbba..
..abbdbbdbbabbbbbbbbbbbddddddddddddbbbbbbbbbbbabbdbbdbba..
..abbbbbbbbabccbbccbbbbddddddddddddbbbbccbbccbabbbbbbbba..
aaaaaaaaaaaaaaaaaaaaaaaddddddddddddaaaaaaaaaaaaaaaaaaaaaaa
abbbbbbbbbbbbbbbbbbbbbbddddddddddddbbbbbbbbbbbbbbbbbbbbbba
abbccbbbbbbccbbbbbbccbbddddddddddddbbccbbbbbbccbbbbbbccbba
abbbbbbbbbbbbbbbbbbbbbbddddddddddddbbbbbbbbbbbbbbbbbbbbbba
aabbaabbaabbaabbaabbaabddddddddddddbaabbaabbaabbaabbaabbaa`

const guardian = `
.....s.s......
..s.gggggg.s..
...gggggggg...
s.ggwwwgggggs.
.ggwweewggggg.
.ggwweewgggggd
.ggwwwwwggggdd
s.gggggggggs..
...ddddddd....
..s..s..s.....`

const fish = `
...oo...o
.wooowo.o
oeooowooo
.wooowo.o
...oo...o`

const kelp = `
.g.
.lg
.g.
gl.
.g.
.lg
.g.
gl.`

const tallKelp = `
..g..
.lg..
..gl.
..gl.
.lg..
.lg..
..gl.
.lg..
..gl.
..g..`

const brainCoral = `
...llpp...
.llppdppp.
lppdpppdpp
ppdpplpppd
pdpppppdpd
.ppdpppdd.`

const tubeCoral = `
.ll....yy.
.bb.ll.yy.
.bb.bbyydy
lbb.bb.yd.
bbbbbb.yd.
..bbb.yydd`
