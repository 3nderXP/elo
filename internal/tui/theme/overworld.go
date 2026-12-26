package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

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
		Sky: []Thing{
			{
				Art: cloud, Position: Floating, Spacing: 47,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#F7FAFD"),
					's': lipgloss.Color("#D3DFEE"),
				},
			},
			{
				Art: smallCloud, Position: Floating, Spacing: 33,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#EDF3FA"),
					's': lipgloss.Color("#CBD9EB"),
				},
			},
		},
		Hills: []Land{
			{
				Shape:   terrain.Hills(4.5, terrain.Wave{Height: 1.4, Length: 20, Start: 0.1}, terrain.Wave{Height: 0.9, Length: 8, Start: 0.3}),
				Surface: lipgloss.Color("#E9F0F8"),
				Soil:    lipgloss.Color("#8791AB"),
				Cover:   0.7,
			},
			{
				Shape:   terrain.Hills(2, terrain.Wave{Height: 0.8, Length: 13, Start: 0.35}, terrain.Wave{Height: 0.5, Length: 5.7}),
				Surface: lipgloss.Color("#6B9474"),
				Soil:    lipgloss.Color("#5F8568"),
				Cover:   0.3,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#F7F9E4"), Drift: image.Pt(-1, 0)},
		Things: []Thing{
			{
				Art: bigOak, Position: Standing, Spacing: 67, Stem: Stem{Rows: 1, Above: 3, Most: 4},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#4A842D"),
					'l': lipgloss.Color("#5F9F3B"),
					'd': lipgloss.Color("#34631F"),
					't': lipgloss.Color("#5B4329"),
					'b': lipgloss.Color("#41301D"),
				},
			},
			{
				Art: oak, Position: Standing, Spacing: 33, Stem: Stem{Rows: 1, Most: 5},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#4A842D"),
					'l': lipgloss.Color("#5F9F3B"),
					'd': lipgloss.Color("#34631F"),
					't': lipgloss.Color("#69502F"),
					'b': lipgloss.Color("#4D3822"),
				},
			},
			{
				Art: birch, Position: Standing, Spacing: 45, Stem: Stem{Rows: 1, Most: 5},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#7FAE4E"),
					'l': lipgloss.Color("#9CC76A"),
					'd': lipgloss.Color("#5F8A3A"),
					'w': lipgloss.Color("#E8E6DE"),
					'b': lipgloss.Color("#4A4642"),
				},
			},
			{
				Art: sheep, Position: Standing, Spacing: 67,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#F2F0EA"),
					'd': lipgloss.Color("#D3CEC2"),
					'f': lipgloss.Color("#C9A58A"),
					'e': lipgloss.Color("#2B2320"),
				},
			},
			{
				Art: grass, Position: Standing, Spacing: 9,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#6DAB45"),
				},
			},
			{
				Art: flowers, Position: Standing, Spacing: 26,
				Colors: map[rune]color.Color{
					'r': lipgloss.Color("#D8413A"),
					'y': lipgloss.Color("#F4D03F"),
					'b': lipgloss.Color("#6E8BE0"),
					's': lipgloss.Color("#47782D"),
				},
			},
			{
				Art: bee, Position: Floating, Spacing: 61,
				Colors: map[rune]color.Color{
					'y': lipgloss.Color("#F2B632"),
					'k': lipgloss.Color("#4A3020"),
					'w': lipgloss.Color("#E8F4FB"),
					'e': lipgloss.Color("#1F1612"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Hills(0, terrain.Wave{Height: 0.8, Length: 19, Start: 0.55}, terrain.Wave{Height: 0.6, Length: 7.5, Start: 0.2}),
			Surface: lipgloss.Color("#6DAB45"),
			Soil:    lipgloss.Color("#8A6243"),
			Cover:   0.3,
		},
	},
}

const bigOak = `
......llllll......
......llgggg......
..llllgggggggg....
..llggggggggggll..
..gggggggggggggg..
llggggggggggggggll
llggggllggggggggld
ggggggllggggggggdd
ggggggggggggllggdd
ddggggddggggggggdd
ddddggddddggggdddd
..dddd.tddddtddd..
.......tt..tt.....
........tttt......
........ttb.......
........ttb.......
........ttb.......
........ttb.......
........ttb.......
.......tttbb......`

const oak = `
...llllll...
...llgggg...
...gggggg...
...gggggd...
.llggggggll.
.lggggggggg.
.ggggllgggd.
.ggggggggdd.
.gdggggddgd.
.dddddddddd.
.....tb.....
.....tb.....
.....tb.....
.....tb.....
.....tb.....
.....tb.....`

const birch = `
..llll..
..llgg..
..gggg..
..gggd..
llggggll
lggggggg
gglggggd
gggggggd
ggggggdd
gdgggddd
dddddddd
...wb...
...ww...
...ww...
...bw...
...ww...
...wb...
...ww...
...ww...
...bw...`

const sheep = `
........wwww
.wwwwwwwwfef
wwwwwwwwwfff
wwwwwwwwwwff
wwwwwwwwwd..
dwwwwwwwdd..
.f.f...f.f..
.f.f...f.f..`

const grass = `
g...g.
g.g.gg
gg.ggg`

const flowers = `
.r.........
rrr..y...b.
.s..yyy.bbb
.s...s...s.`

const bee = `
..ww..
..www.
.ykyk.
eykykk
yykyk.
..k.k.`
