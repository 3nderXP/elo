package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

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
		Hills: []Land{
			{
				Shape:   terrain.Hills(4, terrain.Wave{Height: 1.5, Length: 17, Start: 0.4}, terrain.Wave{Height: 0.8, Length: 6}),
				Surface: lipgloss.Color("#2B3D22"),
				Soil:    lipgloss.Color("#212C1E"),
				Cover:   0.4,
			},
			{
				Shape:   terrain.Hills(1.5, terrain.Wave{Height: 0.9, Length: 11, Start: 0.1}, terrain.Wave{Height: 0.5, Length: 5}),
				Surface: lipgloss.Color("#3A5429"),
				Soil:    lipgloss.Color("#2B3828"),
				Cover:   0.4,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#A7C46A"), Drift: image.Pt(0, 1)},
		Things: []Thing{
			{
				Art: caveVine, Position: Hanging, Spacing: 15, Stem: Stem{Rows: 3, Above: 4, Most: 5},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#5E8A35"),
					'o': lipgloss.Color("#F9B84E"),
				},
			},
			{
				Art: leafyVine, Position: Hanging, Spacing: 29, Stem: Stem{Rows: 3, Above: 3, Most: 6},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#4F7A2E"),
					'l': lipgloss.Color("#76A544"),
					'o': lipgloss.Color("#F9B84E"),
				},
			},
			{
				Art: sporeBlossom, Position: Hanging, Spacing: 49,
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#E98BC9"),
					'l': lipgloss.Color("#F7C3E6"),
					'g': lipgloss.Color("#5E8A35"),
					'y': lipgloss.Color("#F4D35E"),
				},
			},
			{
				Art: azaleaTree, Position: Standing, Spacing: 57, Stem: Stem{Rows: 1, Above: 2, Most: 4},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#6E9A3C"),
					'l': lipgloss.Color("#8CB850"),
					'd': lipgloss.Color("#4F7330"),
					'p': lipgloss.Color("#E07BC5"),
					't': lipgloss.Color("#6B4E33"),
					'b': lipgloss.Color("#523A26"),
				},
			},
			{
				Art: azalea, Position: Standing, Spacing: 41,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#7DA845"),
					'd': lipgloss.Color("#5C8233"),
					'p': lipgloss.Color("#E07BC5"),
					't': lipgloss.Color("#6B4E33"),
				},
			},
			{
				Art: dripleaf, Position: Standing, Spacing: 23, Stem: Stem{Rows: 1, Above: 1, Most: 7},
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#8CC152"),
					'l': lipgloss.Color("#A9D870"),
					'd': lipgloss.Color("#6B9A3C"),
					's': lipgloss.Color("#5E8A35"),
				},
			},
			{
				Art: axolotl, Position: Afloat, Spacing: 33,
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#F5B5D0"),
					'd': lipgloss.Color("#E07FAA"),
					'e': lipgloss.Color("#3A2030"),
				},
			},
			{
				Art: grass, Position: Standing, Spacing: 10,
				Colors: map[rune]color.Color{
					'g': lipgloss.Color("#8AB84A"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Sum(terrain.Domes(13, 9, -2.5), terrain.Hills(0.5, terrain.Wave{Height: 0.5, Length: 17, Start: 0.3})),
			Surface: lipgloss.Color("#6B9438"),
			Soil:    lipgloss.Color("#646A70"),
			Cover:   0.6,
			Liquid:  Liquid{Color: lipgloss.Color("#2F8F9C"), Level: -0.5},
		},
		Ceiling: Land{
			Shape:   terrain.Sum(terrain.Domes(10, 8, 2), terrain.Hills(0, terrain.Wave{Height: 0.5, Length: 13})),
			Surface: lipgloss.Color("#5B8034"),
			Soil:    lipgloss.Color("#50565B"),
			Cover:   0.6,
		},
	},
}

const caveVine = `
gg.
.gg
.g.
gg.
go.
.gg
.og
.g.`

const leafyVine = `
.ggl.
lggg.
.lgg.
.ggl.
lggo.
.gg..
..go.`

const sporeBlossom = `
....gggg....
...gggggg...
.lppppppppl.
lpppplppppp.
ppplpppplppp
pp..plpp..pp
p...pyyp...p
.....yy.....
.....y......`

const azaleaTree = `
.....llllll.....
.....lggggg.....
...llggpgggll...
...lgggggggpg...
.gpggggggggggg..
.gggggpgggggggd.
gggdgggggdggpggd
dgpgddgddgggpddd
.ddd.dttddtddd..
.....tt.ttb.....
......tttb......
.......ttb......
.......ttb......
.......ttb......
.......ttb......
.......ttb......
......gttbg.....`

const azalea = `
...gggpgg...
.ggpgggggg..
.gggggggpgg.
gpggdgggdggd
gggdggpggddd
.dd.gddgdd..
.....tt.....
.....tt.....`

const dripleaf = `
.llllllll.
lggggggggl
gggggggggg
dgggssgggd
.dd.ss.dd.
....s.....
....ss....
....s.....
....ss....`

const axolotl = `
.d......
dppp....
peppppp.
dppppppd
.p.p.p..`
