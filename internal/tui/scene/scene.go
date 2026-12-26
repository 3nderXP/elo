// Package scene draws the landscape behind the windows.
package scene

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/3nderXP/elo/internal/tui/terrain"
	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	// A landscape needs at least this size for each pixel of the art.
	leastWidth, leastHeight = 72, 42

	groundShare = 28 // of a hundred parts of the height
	moteChance  = 5  // in a thousand
)

// Draw returns a landscape of a size. Each cell shows two pixels, one above the other,
// which makes them almost square. The wind is how far the clouds went.
func Draw(colors theme.Scene, size image.Point, wind int) *lipgloss.Canvas {
	p := newPainting(colors, image.Pt(max(0, size.X), 2*max(0, size.Y)), wind)
	p.addSky()
	for order, thing := range colors.Sky {
		p.add(thing, order)
	}
	for _, hills := range colors.Hills {
		p.addLand(hills, 0)
	}
	p.addMotes()
	for order, thing := range colors.Things {
		p.add(thing, order)
	}
	p.addCeiling()
	p.addLand(colors.Ground, deepest)
	return p.canvas()
}

// painting is a landscape whose pixels can still change.
type painting struct {
	scene  theme.Scene
	size   image.Point
	pixels []color.Color
	wind   int
	// unit is how many pixels of the screen, in each direction, a pixel of the art has.
	unit int
	// level is the row of ground that is neither high nor low.
	level int
	// trunks are the columns where the trees and other tall things stand.
	trunks []int
	rooms  []room
}

func newPainting(colors theme.Scene, size image.Point, wind int) *painting {
	return &painting{
		scene:  colors,
		size:   size,
		pixels: make([]color.Color, size.X*size.Y),
		wind:   wind,
		unit:   max(1, min(size.X/leastWidth, size.Y/leastHeight)),
		level:  size.Y - size.Y*groundShare/100,
	}
}

func (p *painting) block() int { return p.unit * theme.PixelsInBlock }

func (p *painting) set(x, y int, ink color.Color) { p.pixels[y*p.size.X+x] = ink }

func (p *painting) at(x, y int) color.Color { return p.pixels[y*p.size.X+x] }

func (p *painting) addSky() {
	horizon := p.level
	if p.scene.Ground.Below != nil {
		horizon = p.size.Y
	}
	sky := lipgloss.Blend1D(max(2, horizon), p.scene.SkyTop, p.scene.SkyBottom)
	for y := range p.size.Y {
		for x := range p.size.X {
			p.set(x, y, sky[min(y, len(sky)-1)])
		}
	}
}

func (p *painting) addMotes() {
	motes := p.scene.Motes
	for y := range p.size.Y / p.unit {
		for x := range p.size.X / p.unit {
			if terrain.Noise(x-motes.Drift.X*p.wind, y-motes.Drift.Y*p.wind)%1000 < moteChance {
				p.set(x*p.unit, y*p.unit, motes.Color)
			}
		}
	}
}

func (p *painting) canvas() *lipgloss.Canvas {
	canvas := lipgloss.NewCanvas(p.size.X, p.size.Y/2)
	for y := range p.size.Y / 2 {
		for x := range p.size.X {
			canvas.SetCell(x, y, &uv.Cell{Content: "▀", Width: 1, Style: uv.Style{Fg: p.at(x, 2*y), Bg: p.at(x, 2*y+1)}})
		}
	}
	return canvas
}
