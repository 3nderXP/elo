package theme

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

var Nether = Theme{
	Name: "Nether",
	Palette: Palette{
		Text:      lipgloss.Color("#F7E9E1"),
		Muted:     lipgloss.Color("#C49A8C"),
		Accent:    lipgloss.Color("#F59A4A"),
		Structure: lipgloss.Color("#5CC8BA"),
		Selection: lipgloss.Color("#F2C14E"),
		Alert:     lipgloss.Color("#FFD75E"),
		Ink:       lipgloss.Color("#140607"),
		Panel:     lipgloss.Color("#2C1517"),
		Stone:     lipgloss.Color("#5A3A3C"),
		StoneLit:  lipgloss.Color("#A77672"),
		StoneDark: lipgloss.Color("#1C0D0E"),
		Wood:      lipgloss.Color("#7A3A4A"),
		WoodLit:   lipgloss.Color("#B5606E"),
		WoodDark:  lipgloss.Color("#3A161F"),
		Controls:  trafficLights,
	},
	Scene: Scene{
		SkyTop:    lipgloss.Color("#240809"),
		SkyBottom: lipgloss.Color("#6B1D18"),
		Hills: []Land{
			{
				Shape:   terrain.Plateaus(terrain.Piece{Width: 4, Height: 3.5}, terrain.Piece{Width: 3, Height: 5}, terrain.Piece{Width: 5, Height: 2.5}, terrain.Piece{Width: 2, Height: 4}, terrain.Piece{Width: 4, Height: 6}),
				Surface: lipgloss.Color("#551A19"),
				Soil:    lipgloss.Color("#4A1516"),
				Cover:   0.3,
			},
		},
		Motes: Motes{Color: lipgloss.Color("#F0803C"), Drift: image.Pt(1, -1)},
		Things: []Thing{
			{
				Art: lavaFall, Position: Hanging, Spacing: 71,
				Colors: map[rune]color.Color{
					'o': lipgloss.Color("#E2621B"),
					'y': lipgloss.Color("#F7A935"),
				},
			},
			{
				Art: fortress, Position: Standing, Spacing: 97,
				Colors: map[rune]color.Color{
					'b': lipgloss.Color("#43202A"),
					'd': lipgloss.Color("#2A0E16"),
				},
			},
			{
				Art: glowstone, Position: Hanging, Spacing: 41,
				Colors: map[rune]color.Color{
					'y': lipgloss.Color("#E9A94A"),
					'l': lipgloss.Color("#FBE09A"),
				},
			},
			{
				Art: weepingVine, Position: Hanging, Spacing: 13, Stem: Stem{Rows: 3, Above: 2, Most: 4},
				Colors: map[rune]color.Color{
					'r': lipgloss.Color("#A3232C"),
					'o': lipgloss.Color("#F2913A"),
				},
			},
			{
				Art: warpedFungus, Position: Standing, Spacing: 59, Stem: Stem{Rows: 1, Most: 6},
				Colors: map[rune]color.Color{
					'c': lipgloss.Color("#1C9E86"),
					'l': lipgloss.Color("#F7B45A"),
					'd': lipgloss.Color("#137062"),
					's': lipgloss.Color("#3A7F7C"),
					't': lipgloss.Color("#2A5F60"),
				},
			},
			{
				Art: crimsonFungus, Position: Standing, Spacing: 41, Stem: Stem{Rows: 1, Most: 6},
				Colors: map[rune]color.Color{
					'r': lipgloss.Color("#A8232E"),
					'l': lipgloss.Color("#F7B45A"),
					'd': lipgloss.Color("#741820"),
					's': lipgloss.Color("#7E3150"),
					't': lipgloss.Color("#5E2340"),
				},
			},
			{
				Art: ghast, Position: Floating, Spacing: 97,
				Colors: map[rune]color.Color{
					'w': lipgloss.Color("#EFEFF4"),
					's': lipgloss.Color("#C9C9D6"),
					'e': lipgloss.Color("#6A6A78"),
					't': lipgloss.Color("#A9A9BA"),
				},
			},
			{
				Art: strider, Position: Afloat, Spacing: 37,
				Colors: map[rune]color.Color{
					'r': lipgloss.Color("#9C3A3F"),
					'h': lipgloss.Color("#C98A78"),
					'e': lipgloss.Color("#F3E3D8"),
					'k': lipgloss.Color("#4C1A1E"),
					'p': lipgloss.Color("#7A2C31"),
				},
			},
			{
				Art: roots, Position: Standing, Spacing: 11,
				Colors: map[rune]color.Color{
					'r': lipgloss.Color("#C23A44"),
				},
			},
		},
		Ground: Land{
			Shape:   terrain.Plateaus(terrain.Piece{Width: 6, Height: 0.5}, terrain.Piece{Width: 2, Height: -0.5}, terrain.Piece{Width: 6, Height: -3}, terrain.Piece{Width: 1, Height: 0}, terrain.Piece{Width: 5, Height: 2}, terrain.Piece{Width: 3, Height: 0.5}, terrain.Piece{Width: 4, Height: -3}),
			Surface: lipgloss.Color("#B0303A"),
			Soil:    lipgloss.Color("#6B2A2A"),
			Cover:   0.3,
			Glow:    lipgloss.Color("#F2913A"),
			Liquid:  Liquid{Color: lipgloss.Color("#E8702A"), Level: -1.5},
		},
		Ceiling: Land{
			Shape:   terrain.Plateaus(terrain.Piece{Width: 5, Height: 0}, terrain.Piece{Width: 2, Height: 1}, terrain.Piece{Width: 3, Height: 1.5}, terrain.Piece{Width: 4, Height: 0}, terrain.Piece{Width: 1, Height: 0.5}),
			Surface: lipgloss.Color("#4A1A1C"),
			Soil:    lipgloss.Color("#4A1A1C"),
			Cover:   0,
			Glow:    lipgloss.Color("#F2913A"),
		},
	},
}

const fortress = `
.bb.bbb.bb......................................
.bbbbbbbbb......................................
.bbbbbbbbb......................................
.dbbbbbbbd......................................
..bbbbbbb.......................................
..bddbddb.......................................
..bddbddb.......................................
..bbbbbbb.......................................
..bbbbbbb...bb..bb..bb..bb..bb..bb..bb..bb..bb..
..bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
..bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
..bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
..bddbddbdbbbbbdddddddbbbbbdddddddbbbbbddddddddd
..bddbddb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bddbddb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bddbddb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bddbddb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bbbbbbb..bbb.........bbb.........bbb..........
..bddbddb..bbb.........bbb.........bbb..........`

const glowstone = `
yyylyyyyyy
yylyyyylyy
yyyyylyyyy
..yylyyy..
..lyyyyy..
....yyly..
....yy....
....yy....`

const weepingVine = `
.r.
.rr
rr.
.r.
.rr
rr.
.r.
.o.`

const ghast = `
.wwwwwwwwwwwwww.
wwwwwwwwwwwwwwww
wwwwwwwwwwwwwwww
wwwwwwwwwwwwwwww
wweeeewwwweeeeww
wwwteewwwweetwww
wwwtwwwwwwwwtwww
wwwtwwwwwwwwtwww
wwwwwweeeewwwwww
swwwwweeeewwwwws
sswwwwwwwwwwwwss
.ssssssssssssss.
.ww.ww..ww..ww..
.ww.ww..ww..ww..
.ws.ww..ws..ww..
.w..ws..w...ws..
.w...s..w....s..
.s......s.......`

const strider = `
h..h..h.h
.hh.hh.h.
rrrrrrrrr
rrrrrrrrr
reerrreer
rrrrrrrrr
rrkkkkkrr
rrrrrrrrr
..p...p..
..p...p..
..p...p..`

const crimsonFungus = `
....rrrrrr....
....rrlrrr....
..rrrrrrrrrr..
..rrrrrrlrrr..
rrrlrrrrrrrrrr
rrrrrrrrrrrlrr
rrrrrrlrrrrrrr
rrddddddddddrr
rr..d.st..d.rr
rr....st....rr
.d....st....d.
......st......
......st......
......ts......
......st......
......st......
......st......`

const warpedFungus = `
...cccc...
...clcc...
.cccccccc.
.cccccclc.
cccccccccc
clcccccccc
cccccclccc
ccddddddcc
cc..st..cc
.d..st..d.
....st....
....st....
....ts....
....st....
....st....
....st....
....st....
....st....`

const roots = `
r..r.
rr.r.
.rrrr`

// The ground hides what goes below it.
var lavaFall = strings.Repeat("oyo\noyy\nyyo\noyo\n", 15)
