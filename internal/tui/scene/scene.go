// Package scene draws the landscape behind the windows.
package scene

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	groundShare   = 4  // one part in four of the height
	ceilingShare  = 12 // one part in twelve
	cloudCell     = 6  // clouds are made of blocks this wide
	cloudDensity  = 30
	speckleChance = 25
	speckleShade  = 0.12
	glowChance    = 4
	moteChance    = 6 // in a thousand pixels
)

// Draw returns a landscape of a size. Each cell shows two pixels, one above the other,
// which makes them almost square. The wind is how far the clouds went.
func Draw(colors theme.Scene, size image.Point, wind int) *lipgloss.Canvas {
	pixels := image.Pt(max(0, size.X), 2*max(0, size.Y))
	painted := newPainting(pixels, newLandscape(colors, pixels.Y, wind))
	for order, thing := range colors.Things {
		painted.add(thing, order)
	}
	return painted.canvas()
}

type landscape struct {
	colors theme.Scene
	wind   int
	sky    []color.Color
	ground int
	// ceiling is where it ends, or 0 under an open sky.
	ceiling int
	// Mixing colors is slow, so each one is mixed once.
	darkSurface, darkSoil, darkCeiling color.Color
}

func newLandscape(colors theme.Scene, height, wind int) landscape {
	ground := height - height/groundShare
	created := landscape{
		colors:      colors,
		wind:        wind,
		sky:         lipgloss.Blend1D(max(2, ground), colors.SkyTop, colors.SkyBottom),
		ground:      ground,
		darkSurface: lipgloss.Darken(colors.Surface, speckleShade),
		darkSoil:    lipgloss.Darken(colors.Soil, speckleShade),
	}
	if colors.Ceiling != nil {
		created.ceiling = height / ceilingShare
		created.darkCeiling = lipgloss.Darken(colors.Ceiling, speckleShade)
	}
	return created
}

func (l landscape) pixel(x, y int) color.Color {
	surface := l.surface(x)
	switch {
	case y < l.ceilingAt(x):
		return l.rock(x, y, l.colors.Ceiling, l.darkCeiling)
	case y < surface:
		return l.air(x, y)
	case y < surface+2:
		return l.rock(x, y, l.colors.Surface, l.darkSurface)
	}
	return l.rock(x, y, l.colors.Soil, l.darkSoil)
}

func (l landscape) surface(x int) int { return l.ground + hill(x) }

func (l landscape) ceilingAt(x int) int {
	if l.colors.Ceiling == nil {
		return 0
	}
	const otherHills = 1000
	return l.ceiling + hill(x+otherHills)
}

func (l landscape) rock(x, y int, base, dark color.Color) color.Color {
	chance := noise(x/2, y) % 100
	if l.colors.Glow != nil && chance >= 100-glowChance {
		return l.colors.Glow
	}
	if chance < speckleChance {
		return dark
	}
	return base
}

func (l landscape) air(x, y int) color.Color {
	row := y / 3
	isCloudRow := l.colors.Cloud != nil && row%3 == 1 && y < l.ground*2/3
	if isCloudRow && noise((x+row*4+l.drift(row))/cloudCell, row)%100 < cloudDensity {
		return l.colors.Cloud
	}
	motes := l.colors.Motes
	if motes.Color != nil && noise(x-motes.Drift.X*l.wind, y-motes.Drift.Y*l.wind)%1000 < moteChance {
		return motes.Color
	}
	return l.sky[min(y, len(l.sky)-1)]
}

// drift moves every second layer of clouds at half the speed, as if it were farther.
func (l landscape) drift(row int) int {
	if row/3%2 == 1 {
		return l.wind / 2
	}
	return l.wind
}

// hill returns 0 to 2 pixels in steps as wide as a block.
func hill(x int) int {
	return int(noise(x/8, 0) % 3)
}

// noise returns the same number for the same point, so the landscape never flickers.
func noise(x, y int) uint32 {
	hash := uint32(x)*374761393 + uint32(y)*668265263
	hash = (hash ^ hash>>13) * 1274126177
	return hash ^ hash>>16
}

// painting is a landscape whose pixels can still change.
type painting struct {
	landscape landscape
	size      image.Point
	pixels    []color.Color
}

func newPainting(size image.Point, land landscape) painting {
	created := painting{landscape: land, size: size, pixels: make([]color.Color, 0, size.X*size.Y)}
	for y := range size.Y {
		for x := range size.X {
			created.pixels = append(created.pixels, land.pixel(x, y))
		}
	}
	return created
}

func (p painting) at(x, y int) color.Color { return p.pixels[y*p.size.X+x] }

func (p painting) canvas() *lipgloss.Canvas {
	canvas := lipgloss.NewCanvas(p.size.X, p.size.Y/2)
	for y := range p.size.Y / 2 {
		for x := range p.size.X {
			canvas.SetCell(x, y, &uv.Cell{Content: "▀", Width: 1, Style: uv.Style{Fg: p.at(x, 2*y), Bg: p.at(x, 2*y+1)}})
		}
	}
	return canvas
}
