package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

// The place comes from a mod. Only the idea and the colors do: the art is made for Elo.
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
		Hills: []Land{
			{
				Shape:   terrain.Spikes(6, 9),
				Surface: lipgloss.Color("#22304A"),
				Soil:    lipgloss.Color("#1B273D"),
				Cover:   0.3,
			},
			{
				Shape:   terrain.Spikes(4, 5),
				Surface: lipgloss.Color("#2B3C5A"),
				Soil:    lipgloss.Color("#233149"),
				Cover:   0.3,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#7FB2E8"), Drift: image.Pt(0, -1)},
		Things: []Thing{
			{
				Art: droopvine, Position: Hanging, Spacing: 15, Stem: Stem{Rows: 5, Above: 1, Most: 4},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#3D8F8A"),
					'c': lipgloss.Color("#9FE8F5"),
				},
			},
			{
				Art: smogstem, Position: Standing, Spacing: 37, Stem: Stem{Rows: 1, Above: 3, Most: 5},
				Colors: map[rune]color.Color{
					'l': lipgloss.Color("#3F74A8"),
					'g': lipgloss.Color("#5A97CC"),
					'd': lipgloss.Color("#2C5580"),
					't': lipgloss.Color("#34416A"),
					'b': lipgloss.Color("#26304A"),
				},
			},
			{
				Art: indigoMushroom, Position: Standing, Spacing: 47, Stem: Stem{Rows: 1, Most: 4},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#5B4FC0"),
					'l': lipgloss.Color("#9C93F0"),
					'd': lipgloss.Color("#40368F"),
					's': lipgloss.Color("#B9B7D6"),
				},
			},
			{
				Art: gourd, Position: Standing, Spacing: 35,
				Colors: map[rune]color.Color{
					'o': lipgloss.Color("#E88A3A"),
					'd': lipgloss.Color("#B8622A"),
					'y': lipgloss.Color("#FFD98A"),
					'g': lipgloss.Color("#3D8F8A"),
				},
			},
			{
				Art: shimmerweed, Position: Standing, Spacing: 17,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#3D8F8A"),
					'c': lipgloss.Color("#C9F4FB"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Plateaus(terrain.Piece{Width: 4, Height: 0}, terrain.Piece{Width: 2, Height: 1}, terrain.Piece{Width: 1, Height: 2}, terrain.Piece{Width: 3, Height: 3}, terrain.Piece{Width: 1, Height: 2}, terrain.Piece{Width: 2, Height: 1}, terrain.Piece{Width: 4, Height: -0.5}, terrain.Piece{Width: 2, Height: -1.5}, terrain.Piece{Width: 2, Height: -0.5}),
			Surface: lipgloss.Color("#2F7F86"),
			Soil:    lipgloss.Color("#50556A"),
			Cover:   0.4,
			Glow:    lipgloss.Color("#6FA8F0"),
		},
		Ceiling: Land{
			Shape:   terrain.Spikes(5, 4),
			Surface: lipgloss.Color("#3F4558"),
			Soil:    lipgloss.Color("#3A3F4F"),
			Cover:   0.2,
			Glow:    lipgloss.Color("#6FA8F0"),
		},
	},
}

const droopvine = `
.gg.
gg..
.g..
.gg.
..gg
.gg.
.cc.`

const smogstem = `
....gggggg....
....gllllg....
..ggllllllgg..
..gllgllllll..
glllllllgllllg
lllglllllllldd
ddllllgllllddd
dd.dddttbddd.d
.d....ttb..d..
......ttb.....
......ttb.....
......ttb.....
..gg..ttb.....
..ll..ttb.....
...tttttb.gg..
......ttb.ll..
......ttbtt...
......ttb.....
......ttb.....
......ttb.....
.....tttbb....
....tt.tbbb...`

const indigoMushroom = `
...cccccc...
..clcccccc..
.cccccclccc.
.cclccccccc.
cccccccccccc
cclccccccclc
dddddddddddd
.d.d.ss.d.d.
.....ss.....
.....ss.....
.....ss.....
.....ss.....
.....ss.....`

const gourd = `
....gg....
...gg.....
..oooooo..
.oodoodoo.
oyyooooyyo
oydoodooyo
oooooooood
oyoyoyoyod
.oyoyoyod.`

const shimmerweed = `
.c...c
c.c.c.
.g..g.
gg.gg.
.ggg..`
