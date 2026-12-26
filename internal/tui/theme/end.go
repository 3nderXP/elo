package theme

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

// End uses the colors of the dark theme of the website, defined in site/assets/css/end.css, and
// the ground of its header.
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
		SkyBottom: lipgloss.Color("#4E3879"),
		Sky: []Thing{
			{
				Art: stars, Position: Distant, Spacing: 71,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#FFFFFF"),
					'l': lipgloss.Color("#C9B8E6"),
					'd': lipgloss.Color("#8D7FA6"),
				},
			},
			{
				Art: distantCity, Position: Distant, Spacing: 89, Room: 6, Distance: 2,
				Colors: map[rune]color.Color{
					's': lipgloss.Color("#554578"),
					'i': lipgloss.Color("#453761"),
					'p': lipgloss.Color("#6A5590"),
					'q': lipgloss.Color("#574577"),
					'w': lipgloss.Color("#D9B8F0"),
				},
			},
			{
				Art: distantIsland, Position: Distant, Spacing: 53, Room: 6, Distance: 1,
				Colors: map[rune]color.Color{
					's': lipgloss.Color("#554578"),
					'i': lipgloss.Color("#453761"),
				},
			},
		},
		Motes: Motes{Color: lipgloss.Color("#B48CE0"), Drift: image.Pt(0, -1)},
		Things: []Thing{
			{
				Art: obsidianPillar, Position: Standing, Spacing: 47, Room: 3, Stem: Stem{Rows: 4, Above: 2, Most: 3},
				Colors: map[rune]color.Color{
					'k': lipgloss.Color("#2B2140"),
					'o': lipgloss.Color("#3B2F56"),
					'l': lipgloss.Color("#5A4A86"),
					'p': lipgloss.Color("#F0A8E8"),
					'h': lipgloss.Color("#FFFFFF"),
					's': lipgloss.Color("#8F8A94"),
				},
			},
			{
				Art: enderman, Position: Standing, Spacing: 61, Room: 3,
				Smaller: []string{farEnderman, fartherEnderman},
				Colors: map[rune]color.Color{
					'k': lipgloss.Color("#0D0A12"),
					'r': lipgloss.Color("#1F1829"),
					'e': lipgloss.Color("#CC4DF2"),
					'v': lipgloss.Color("#F6C2FF"),
				},
			},
			{
				Art: tallChorus, Position: Standing, Spacing: 67, Room: 2, Stem: Stem{Rows: 1, Most: 4},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#8D6896"),
					'd': lipgloss.Color("#6D4C76"),
					'f': lipgloss.Color("#D9B8DE"),
					'w': lipgloss.Color("#FBF2FC"),
				},
			},
			{
				Art: chorus, Position: Standing, Spacing: 43, Room: 2, Stem: Stem{Rows: 1, Most: 3},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#8D6896"),
					'd': lipgloss.Color("#6D4C76"),
					'f': lipgloss.Color("#D9B8DE"),
					'w': lipgloss.Color("#FBF2FC"),
				},
			},
			{
				Art: youngChorus, Position: Standing, Spacing: 29, Room: 2, Stem: Stem{Rows: 1, Most: 2},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#8D6896"),
					'd': lipgloss.Color("#6D4C76"),
					'f': lipgloss.Color("#D9B8DE"),
					'w': lipgloss.Color("#FBF2FC"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Hills(0, terrain.Wave{Height: 0.5, Length: 40, Start: 0.66}, terrain.Wave{Height: 0.45, Length: 13.3, Start: 0.53}),
			Surface: lipgloss.Color("#E6E3AC"),
			Soil:    lipgloss.Color("#D3CF96"),
			Cover:   0.2,
		},
	},
}

const stars = `
...................................d...................................
.....................w.................................................
..................................................................d....
................................................d......................
........................l..........................l...................
.......................................................................
....l........................d...d.............d.................d.....
.....................d.................................................
.......................................................................
......................................................................w
..................d......d..................................d..........
..............................................d........................
................................................................d......
..........d..............................................l.............
.................................................d.....................
.....................d.......d.........................................
....d.................................................d................
.......................................................................
.d...................l............w....w.......................d......d
.......................................................d......l........
..........w...................................d........................
....l.................d................................................
..............................l...d........................l...........
......................................................................d
.....................................................d.................
................l.........................l...........d................`

const distantIsland = `
ssssssssssssssssssssssss
iiiiiiiiiiiiiiiiiiiiiiii
..iiiiiiiiiiiiiiiiiii...
....iiiiiiiiiiiiii......
......iiiiiiiiiii.......
........iiiiii..........
..........iii...........`

const distantCity = `
...........pppppp.............
...........pqpqpq.............
...........pwppwp.............
............pppp..............
............pqqp..............
.....pppppp.pppp..............
.....pqpqpq.pppp..............
.....pwppwp.pwpp..............
......pppp..pppp..............
......pqqppppqqp..............
......ppppqqpppp..............
......pppp..pppp..............
......pwpp..ppwp..............
......pppp..pppp..............
ssssssssssssssssssssssssssssss
iiiiiiiiiiiiiiiiiiiiiiiiiiiiii
..iiiiiiiiiiiiiiiiiiiiiiiii...
.....iiiiiiiiiiiiiiiiiiii.....
........iiiiiiiiiiiiiii.......
...........iiiiiiiii..........
.............iiii.............`

const obsidianPillar = `
..pppp..
..phhp..
..phhp..
..pppp..
........
.ssssss.
looooooo
lkkkkkkk
lkkokkkk
lkkkkkok
lkkkkkkk
lkokkkkk
lkkkkokk
lkkkkkkk
lkkkokkk
lkkkkkkk
lkkkkkok
lkokkkkk
lkkkkkkk
lkkkokkk`

const enderman = `
.rkkkk.
.rkkkk.
.evkve.
.kkkkk.
rkkkkkr
rkkkkkr
rkkkkkr
rkkkkkr
rkkkkkr
r.k.k.r
r.k.k.r
r.k.k.r
r.k.k.r
r.k.k.r
r.k.k.r
..k.k..
..k.k..
..k.k..
..k.k..
..k.k..
..k.k..
..k.k..
..k.k..`

const tallChorus = `
..........ffff........
..........fwwf........
..........fwwf....ffff
ffff......ffff....fwwf
fwwf.......cc.....fwwf
fwwf.......cd.....ffff
ffff.......cc......cc.
.cc........cccccccccc.
.cd........dccccccccd.
.cc............cc.....
.cc............cd.....
.cccccccc......cc.....
.dccccccd......cc.....
.......cc......cd.....
.......cccccccccc.....
.......dccccccccd.....
...........cc.........
...........cd.........
...........cc.........
...........cc.........
...........dc.........
...........cc.........`

const chorus = `
ffff..........
fwwf......ffff
fwwf......fwwf
ffff......fwwf
.cc.......ffff
.cd........cc.
.cccccc....cd.
.dccccd....cc.
.....cccccccc.
.....dccccccd.
.......cc.....
.......cd.....
.......cc.....
.......cc.....`

const youngChorus = `
ffff....
fwwf....
fwwf....
ffff....
.cc.....
.cccccc.
.dccccd.
.....cc.
.....cd.
.....cc.
.....cc.`

// Four pixels of the finer art share a cell, which has only two colors. That is why the head has
// whole cells, and there is a gap between arms and legs.
const farEnderman = `
..kkkkkk..
..eekkee..
..kkkkkk..
.rkkkkkkr.
.rkkkkkkr.
.rkkkkkkr.
.rkkkkkkr.
.r.k..k.r.
.r.k..k.r.
.r.k..k.r.
...k..k...
...k..k...
...k..k...
...k..k...`

const fartherEnderman = `
..kkkk..
..ekke..
.rkkkkr.
.rkkkkr.
.rkkkkr.
.rk..kr.
.rk..kr.
..k..k..
..k..k..
..k..k..`
