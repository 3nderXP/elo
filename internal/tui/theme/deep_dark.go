package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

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
		Hills: []Land{
			{
				Shape:   terrain.Plateaus(terrain.Piece{Width: 3, Height: 5}, terrain.Piece{Width: 1, Height: 4}, terrain.Piece{Width: 1, Height: 5}, terrain.Piece{Width: 1, Height: 4}, terrain.Piece{Width: 3, Height: 5}, terrain.Piece{Width: 4, Height: 2.5}, terrain.Piece{Width: 1, Height: 3}, terrain.Piece{Width: 1, Height: 2.5}, terrain.Piece{Width: 1, Height: 3}, terrain.Piece{Width: 5, Height: 1.5}),
				Surface: lipgloss.Color("#1D323C"),
				Soil:    lipgloss.Color("#15262E"),
				Cover:   0.3,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#2E8F98"), Drift: image.Pt(0, -1)},
		Things: []Thing{
			{
				Art: cityFrame, Position: Standing, Spacing: 97,
				Colors: map[rune]color.Color{
					'd': lipgloss.Color("#22262F"),
					'l': lipgloss.Color("#343A46"),
					'c': lipgloss.Color("#56E0E6"),
				},
			},
			{
				Art: pillar, Position: Standing, Spacing: 53, Stem: Stem{Rows: 1, Above: 4, Most: 9},
				Colors: map[rune]color.Color{
					'd': lipgloss.Color("#1C2028"),
					'l': lipgloss.Color("#303644"),
					'c': lipgloss.Color("#56E0E6"),
				},
			},
			{
				Art: soulLantern, Position: Hanging, Spacing: 31, Stem: Stem{Rows: 2, Above: 6, Most: 7},
				Colors: map[rune]color.Color{
					'k': lipgloss.Color("#3B414C"),
					'c': lipgloss.Color("#6BE6EC"),
					'w': lipgloss.Color("#D6FBFC"),
				},
			},
			{
				Art: warden, Position: Standing, Spacing: 113,
				Colors: map[rune]color.Color{
					'b': lipgloss.Color("#12404A"),
					'd': lipgloss.Color("#0B2A32"),
					'h': lipgloss.Color("#2F8F96"),
					'c': lipgloss.Color("#3FD9DC"),
					'w': lipgloss.Color("#E4DDBC"),
					'k': lipgloss.Color("#05161B"),
				},
			},
			{
				Art: shrieker, Position: Standing, Spacing: 43,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#D9D2B0"),
					's': lipgloss.Color("#0F4A56"),
					'c': lipgloss.Color("#2BC9CF"),
				},
			},
			{
				Art: sensor, Position: Standing, Spacing: 29,
				Colors: map[rune]color.Color{
					'b': lipgloss.Color("#2BC9CF"),
					's': lipgloss.Color("#0F4A56"),
					'd': lipgloss.Color("#0B3640"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Plateaus(terrain.Piece{Width: 7, Height: 0}, terrain.Piece{Width: 1, Height: 0.5}, terrain.Piece{Width: 1, Height: 1}, terrain.Piece{Width: 1, Height: 1.5}, terrain.Piece{Width: 6, Height: 2}, terrain.Piece{Width: 1, Height: 1.5}, terrain.Piece{Width: 1, Height: 1}, terrain.Piece{Width: 1, Height: 0.5}, terrain.Piece{Width: 3, Height: 0}, terrain.Piece{Width: 3, Height: -1.5}),
			Surface: lipgloss.Color("#0E4550"),
			Soil:    lipgloss.Color("#2B2F38"),
			Cover:   0.4,
			Glow:    lipgloss.Color("#2BC9CF"),
		},
		Ceiling: Land{
			Shape:   terrain.Plateaus(terrain.Piece{Width: 6, Height: 0}, terrain.Piece{Width: 4, Height: 1}, terrain.Piece{Width: 3, Height: 0}, terrain.Piece{Width: 2, Height: 1.5}, terrain.Piece{Width: 5, Height: 0.5}),
			Surface: lipgloss.Color("#30343E"),
			Soil:    lipgloss.Color("#2A2D35"),
			Cover:   0.2,
			Glow:    lipgloss.Color("#1C7F88"),
		},
	},
}

const cityFrame = `
llllllllllllllllllllllllllllllll
dllddllddllddllddllddllddllddlld
dddddddddddddddddddddddddddddddd
dddddddddddddddddddddddddddddddd
ddccdddddddddddddddddddddddccddd
.dddddd..................dddddd.
.dllddd..................dllddd.
.dldddd..................dldddd.
.dldddd..................dldddd.
.dddddd..................dddddd.
.dllddd..................dllddd.
.dldddd..................dldddd.
.dldddd..................dldddd.
.dddddd..................dddddd.
.dllddd..................dllddd.
.dldddd..................dldddd.
.dldddd..................dldddd.
.dddddd..................dddddd.
.dllddd..................dllddd.
.dldddd..................dldddd.
.dldddd..................dldddd.
.dddddd..................dddddd.
.dllddd..................dllddd.
.dldddd..................dldddd.
.dldddd..................dldddd.
.dddddd..................dddddd.
dddddddd................dddddddd
llllllll................llllllll`

const pillar = `
llllllllllllll
dddddddddddddd
dddddccccddddd
.dddddddddddd.
..dddddddddd..
...dllddddd...
...dldddddd...
...dldddddd...
...dldddddd...
...dllddddd...
...dldddddd...
...dldddddd...
...dldddddd...
...dllddddd...
...dldddddd...
..dlldddddddd.
.ddddddddddddd
llllllllllllll`

const soulLantern = `
...k..
..k...
...k..
..k...
..kk..
kkkkkk
kcccck
kcwwck
kcccck
kkkkkk`

const warden = `
hh..........hh
hhh........hhh
.hhbbbbbbbbhh.
..hbbbbbbbbh..
...bbbbbbbb...
...bkkkkkkb...
...bbkkkkbb...
.bbbbbbbbbbbb.
bbbbbbbbbbbbbb
bbbwcwccwcwbbb
bbbwcwccwcwbbb
bb.bwcccccb.bb
bb.bwcwwcwb.bb
bb.bbbbbbbb.bb
bb.bbbbbbbb.bb
bd.dbbbbbbd.db
dd..bbb.bbb.dd
dd..bb...bb.dd
....bb...bb...
....bb...bb...
....dd...dd...`

const shrieker = `
w........w
ww..cc..ww
.w.cccc.w.
.wwccccww.
ssssssssss
ssssssssss`

const sensor = `
.b..b...
.bb.b.b.
dbbdbbbd
ssssssss`
