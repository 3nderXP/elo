package theme

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

// The place comes from a mod. Only the idea and the colors do: the art is made for Elo.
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
		Hills: []Land{
			{
				Shape:   terrain.Hills(6.5, terrain.Wave{Height: 1, Length: 7, Start: 0.2}, terrain.Wave{Height: 0.9, Length: 3}),
				Surface: lipgloss.Color("#40336F"),
				Soil:    lipgloss.Color("#3A2F66"),
				Cover:   0.3,
			},
			{
				Shape:   terrain.Hills(1.5, terrain.Wave{Height: 0.7, Length: 9}, terrain.Wave{Height: 0.5, Length: 4, Start: 0.4}),
				Surface: lipgloss.Color("#2E3A55"),
				Soil:    lipgloss.Color("#29304C"),
				Cover:   0.4,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#D8F07A"), Drift: image.Pt(-1, 0)},
		Things: []Thing{
			{
				Art: farTrunk, Position: Standing, Spacing: 23,
				Colors: map[rune]color.Color{
					't': lipgloss.Color("#2C2450"),
					'b': lipgloss.Color("#352C5E"),
				},
			},
			{
				Art: tower, Position: Standing, Spacing: 127,
				Colors: map[rune]color.Color{
					's': lipgloss.Color("#5A5670"),
					'd': lipgloss.Color("#403C56"),
					'w': lipgloss.Color("#F0DC82"),
				},
			},
			{
				Art: giantTree, Position: Standing, Spacing: 53, Stem: Stem{Rows: 1, Above: 4, Most: 8},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#2C5B38"),
					'l': lipgloss.Color("#3F7A48"),
					'd': lipgloss.Color("#1F4429"),
					't': lipgloss.Color("#4A3830"),
					'b': lipgloss.Color("#33261F"),
					'v': lipgloss.Color("#58743A"),
				},
			},
			{
				Art: giantMushroom, Position: Standing, Spacing: 61, Stem: Stem{Rows: 1, Most: 4},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#B8403F"),
					'l': lipgloss.Color("#F3E3D3"),
					'd': lipgloss.Color("#8A2C30"),
					's': lipgloss.Color("#D9C9B4"),
					't': lipgloss.Color("#B5A48E"),
				},
			},
			{
				Art: mushroom, Position: Standing, Spacing: 27,
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#C24A4A"),
					'l': lipgloss.Color("#F3E3D3"),
					's': lipgloss.Color("#D9C9B4"),
				},
			},
			{
				Art: fern, Position: Standing, Spacing: 13,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#3F7A48"),
					'd': lipgloss.Color("#2C5B38"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Sum(terrain.Domes(19, 13, 3), terrain.Hills(-0.5, terrain.Wave{Height: 0.4, Length: 15})),
			Surface: lipgloss.Color("#356B3C"),
			Soil:    lipgloss.Color("#4A3A2C"),
			Cover:   0.3,
		},
	},
}

// It goes above the top of the screen, as the trees of an old forest.
var farTrunk = strings.Repeat("tttb\ntttb\nttbb\ntttb\n", 14)

const tower = `
...ss..ss..ss...
...ssssssssss...
...ssssssssss...
...dddddddddd...
....ssssssss....
....ssdwwdss....
....ssdwwdss....
....ssssssss....
....ssssssdd....
....sssdssdd....
....ssssssdd....
....ssdwsssd....
....ssdwssdd....
....ssssssdd....
....ssssssdd....
....sssdssdd....
....ssssssdd....
....ssdwsssd....
....ssdwssdd....
....ssssssdd....
....ssssssdd....
....sssdssdd....
....ssssssdd....
....ssdwsssd....
....ssdwssdd....
....ssssssdd....
....ssssssdd....
....sssdssdd....
....ssssssdd....
....ssdwsssd....
....ssdwssdd....
....ssssssdd....
....ssssssdd....
....sssdssdd....
....ssssssdd....
....ssdwsssd....
...ssssssssdd...
..ssssssssssdd..`

const giantTree = `
......llllllllll..........
......llgggggggg..........
..llllgggggggggggglll.....
..llggggglgggggggggggg....
.lgggggggggggggglggggggll.
.ggggggggggggggggggggggggg
gggglggggggggggggggggglggg
gggggggggggglgggggggggggdd
ggggggdggggggggggdggggggdd
dgggddddggggggggdddgggdddd
dddd..dddggttttbddddddd.dd
.dd....dd.tttttbb.dd.dd..d
..d....d..tttttbb..d.v....
..........ttttbbb....v....
..........ttttbbb....v....
..........tttttbb.........
..........ttttbbb.........
..........tttttbb.........
..........tttttbb.........
..........ttttbbb.........
.........tttttbbbb........
........ttttttbbbbb.......
.......ttt.tttbb.bbb......
......tt...ttbb....bb.....`

const giantMushroom = `
....cccccc....
....cclccc....
..cccccccclc..
..clcccccccc..
cccccclccccccc
cclccccccclccc
ccccccccccccdd
dddddddddddddd
dd.dd.st.dd.dd
......st......
......st......
......st......
......st......
......st......`

const mushroom = `
..cccc..
.ccclcc.
clcccccl
cccclccc
...ss...
...ss...
...ss...`

const fern = `
.g..g..g
gg.gg.g.
.gggg.gg
g.gggggd
dggdggd.`
