package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

// End uses the colors of the dark theme of the website, defined in site/assets/css/end.css.
var End = Theme{
	Name: "End",
	Palette: Palette{
		Text:      lipgloss.Color("#F2EEFA"),
		Muted:     lipgloss.Color("#AFA2C4"),
		Accent:    lipgloss.Color("#D3A0EE"),
		Structure: lipgloss.Color("#93D6C6"),
		Selection: lipgloss.Color("#E6E2A6"),
		Alert:     lipgloss.Color("#F0D35B"),
		Ink:       lipgloss.Color("#0D0814"),
		Panel:     lipgloss.Color("#211A2E"),
		Stone:     lipgloss.Color("#4C4160"),
		StoneLit:  lipgloss.Color("#9486AE"),
		StoneDark: lipgloss.Color("#140F1D"),
		Wood:      lipgloss.Color("#8C6A94"),
		WoodLit:   lipgloss.Color("#C3A0C6"),
		WoodDark:  lipgloss.Color("#43304C"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#0B0711"),
		SkyBottom: lipgloss.Color("#2B1D42"),
		Hills: []Land{
			{
				Shape:   smallIslands.Top,
				Below:   smallIslands.Bottom,
				Surface: lipgloss.Color("#5B4A7C"),
				Soil:    lipgloss.Color("#453761"),
				Cover:   0.3,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#B48CE0"), Drift: image.Pt(0, -1)},
		Things: []Thing{
			{
				Art: obsidianTower, Position: Standing, Spacing: 41, Stem: Stem{Rows: 1, Above: 3, Most: 11},
				Colors: map[rune]color.Color{
					'k': lipgloss.Color("#2F2446"),
					'o': lipgloss.Color("#46386A"),
					'p': lipgloss.Color("#F0A8E8"),
					'h': lipgloss.Color("#FFFFFF"),
					'f': lipgloss.Color("#F2913A"),
					's': lipgloss.Color("#8F8A94"),
				},
			},
			{
				Art: endCity, Position: Standing, Spacing: 103,
				Colors: map[rune]color.Color{
					'p': lipgloss.Color("#A97BA9"),
					'q': lipgloss.Color("#7D5A86"),
					'w': lipgloss.Color("#F0E0A0"),
					'b': lipgloss.Color("#D65FD0"),
					'e': lipgloss.Color("#D3CF96"),
				},
			},
			{
				Art: chorus, Position: Standing, Spacing: 31, Stem: Stem{Rows: 1, Most: 5},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#8D6896"),
					'd': lipgloss.Color("#6D4C76"),
					'f': lipgloss.Color("#E3C6E8"),
				},
			},
			{
				Art: chorusBush, Position: Standing, Spacing: 47, Stem: Stem{Rows: 1, Most: 3},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#8D6896"),
					'd': lipgloss.Color("#6D4C76"),
					'f': lipgloss.Color("#E3C6E8"),
				},
			},
			{
				Art: enderman, Position: Standing, Spacing: 53,
				Colors: map[rune]color.Color{
					'k': lipgloss.Color("#17131C"),
					'p': lipgloss.Color("#D77FF0"),
					'v': lipgloss.Color("#F3C9FF"),
				},
			},
		},
		Ground: Land{
			Shape:   mainIslands.Top,
			Below:   mainIslands.Bottom,
			Surface: lipgloss.Color("#E6E3AC"),
			Soil:    lipgloss.Color("#D3CF96"),
			Cover:   0.2,
		},
	},
}

var (
	mainIslands  = terrain.Islands{Every: 23, Width: 20, Lowest: 0, Highest: 0.5, Depth: 3.5}
	smallIslands = terrain.Islands{Every: 9, Width: 5, Lowest: 3, Highest: 6.5, Depth: 1}
)

const endCity = `
............b.................
............bbb...............
............bb................
............p.................
......pppppppppppp............
......pqpqpqpqpqpq............
......qppppppppppq............
.......ppwwppwwpp.............
.......ppwwppwwpp.............
.......pppppppppp.........b...
.......qqqqqqqqqq.........bb..
.........pppppp...........p...
.........pppppp.......pppppppp
.........ppwwpp.......pqpqpqpp
.........ppwwpp.......qppppppq
.........pppppp........pwwpwp.
.........pppppp........pwwpwp.
.........qqqqqq........pppppp.
.........pppppp........qqqqqq.
.........ppwwpppppppppppppp...
.........ppwwppqpqpqpqppppp...
.........ppppppqqqqqqqqpwwp...
.........pppppp........pwwp...
.........qqqqqq........pppp...
.........pppppp........pppp...
.........ppwwpp........qqqq...
.........ppwwpp........pppp...
.........pppppp........pppp...
.........pppppp........pwwp...
.......pppppppppp.....pppppp..
.......qqqqqqqqqq.....qqqqqq..`

const obsidianTower = `
...pppp...
...phhp...
...phhp...
...pppp...
...ffff...
...ssss...
.kkkkkkkk.
.kokkkkkk.
.kokkokkk.
.kokkkkkk.
.kkkkkkok.
.kokkkkkk.
.kokkkokk.
.kokkkkkk.
.kkkkkkkk.
.kokkkkkk.
.kokkokkk.
.kokkkkkk.
.kokkkkkk.
.kkkkkokk.
.kokkkkkk.`

const chorus = `
.ff..........ff.
.ff..........ff.
.cc....ff....cc.
.cc....ff....cd.
.cd....cc....cc.
.cccccccc....cc.
.cccdcccc.ff.cc.
.......cc.ff.cd.
.......cc.cc.cc.
.......cccccccc.
.......cdcccccd.
.......cc.......
.......cd.......
.......cc.......
.......dc.......
.......cc.......`

const chorusBush = `
.....ff.
.....ff.
ff...cc.
ff...cd.
cc...cc.
cccccc..
dccccd..
..cc....
..cd....
..cc....`

const enderman = `
.kkkk.
.kkkk.
.vppv.
.kkkk.
..kk..
kkkkkk
kkkkkk
k.kk.k
k.kk.k
k.kk.k
k.kk.k
k.k..k
k.k.kk
..k.k.
..k.k.
..k.k.
..k.k.`
