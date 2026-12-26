package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

// The place comes from a mod. Only the idea and the colors do: the art is made for Elo.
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
		SkyBottom: lipgloss.Color("#A3AE78"),
		Hills: []Land{
			{
				Shape:   terrain.Hills(3.2, terrain.Wave{Height: 1, Length: 18, Start: 0.3}, terrain.Wave{Height: 0.4, Length: 6}),
				Surface: lipgloss.Color("#7E8C62"),
				Soil:    lipgloss.Color("#76845D"),
				Cover:   0.3,
			},
			{
				Shape:   terrain.Hills(1, terrain.Wave{Height: 0.6, Length: 10}, terrain.Wave{Height: 0.4, Length: 4, Start: 0.2}),
				Surface: lipgloss.Color("#61714C"),
				Soil:    lipgloss.Color("#5A6A48"),
				Cover:   0.3,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#C6D67A"), Drift: image.Pt(-1, -1)},
		Things: []Thing{
			{
				Art: deadTrunk, Position: Standing, Spacing: 37,
				Colors: map[rune]color.Color{
					't': lipgloss.Color("#66734F"),
					'b': lipgloss.Color("#586545"),
				},
			},
			{
				Art: weedwood, Position: Standing, Spacing: 59, Stem: Stem{Rows: 1, Above: 7, Most: 5},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#55702F"),
					'l': lipgloss.Color("#6F8C3C"),
					'd': lipgloss.Color("#3F5524"),
					't': lipgloss.Color("#5A4830"),
					'b': lipgloss.Color("#3F3220"),
					'm': lipgloss.Color("#7F9A48"),
				},
			},
			{
				Art: bulbMushroom, Position: Standing, Spacing: 41, Stem: Stem{Rows: 1, Most: 3},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#5FC9B4"),
					'l': lipgloss.Color("#C6F5E6"),
					'd': lipgloss.Color("#3F9484"),
					's': lipgloss.Color("#C9BE9A"),
				},
			},
			{
				Art: cattails, Position: Standing, Spacing: 17,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#6C8038"),
					'b': lipgloss.Color("#6B4A2B"),
				},
			},
			{
				Art: lilyPad, Position: Afloat, Spacing: 15,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#7C9A3E"),
					'l': lipgloss.Color("#9CBB55"),
					'p': lipgloss.Color("#E7C6DC"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Plateaus(terrain.Piece{Width: 4, Height: 0.5}, terrain.Piece{Width: 2, Height: 1}, terrain.Piece{Width: 1, Height: 0.5}, terrain.Piece{Width: 5, Height: -1.5}, terrain.Piece{Width: 3, Height: 0.5}, terrain.Piece{Width: 2, Height: -1}, terrain.Piece{Width: 5, Height: 0.75}, terrain.Piece{Width: 1, Height: 0.5}, terrain.Piece{Width: 4, Height: -1.5}),
			Surface: lipgloss.Color("#566B3E"),
			Soil:    lipgloss.Color("#5A4930"),
			Cover:   0.4,
			Glow:    lipgloss.Color("#6E8A5C"),
			Liquid:  Liquid{Color: lipgloss.Color("#3B5B4C"), Level: 0},
		},
	},
}

const deadTrunk = `
tb....tb.
.tb...tb.
.tb..tb..
..tb.tb..
..ttttb..
...tttb..
...tttb..
...tttb..
...tttb..
...tttb..
...ttbb..
...tttb..
...tttb..
...tttb..
...tttb..
...ttbb..
...tttb..
...tttb..
...tttb..
...tttb..
..ttttbb.
..ttttbb.`

const weedwood = `
....llllll.......lllll....
....lggggg.......lgggg....
..llgggggggg...llggggggg..
..lggggggggggllggggggggg..
lgggggggggggggggggglgggggd
gggglggggggggggggggggggggd
ggggggggdddgggggggggggdddd
ddggddddd.tddgggddddddddd.
.ddddd.mtt.tddd.tddd.md.m.
.m..dm..tttttb.ttb...m..m.
.m...m...ttttbtttb...m....
.m.........tttttb.........
............tttbb.........
............tttbb.........
............ttbbb.........
............tttbb.........
............tttbb.........
...........ttttbbb........
.........ttttttbbbbb......
.......ttt.ttttbb.bbbb....
......tt..ttt.tbb...bbb...
.....tt...tt..tbb.....bb..
.....tt...tt...bb.....bb..`

const bulbMushroom = `
...llcc...
..lccccc..
.lccclccc.
.cclccccd.
cccccccccd
ddccccccdd
..d.ss.d..
....ss....
....ss....
....ss....`

const cattails = `
b.....b.
b..b..b.
g..b.gg.
g.gg.g.g
gggg.ggg
.gggggg.`

const lilyPad = `
...p....
..ppp...
llllgggg`
