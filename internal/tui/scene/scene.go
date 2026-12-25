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
	groundShare   = 4 // one part in four of the height
	cloudCell     = 6 // clouds are made of blocks this wide
	cloudDensity  = 30
	speckleChance = 25
	speckleShade  = 0.12
)

// Draw returns a landscape of a size. Each cell shows two pixels, one above the other,
// which makes them almost square. The wind is how far the clouds went.
func Draw(colors theme.Scene, size image.Point, wind int) *lipgloss.Canvas {
	canvas := lipgloss.NewCanvas(max(0, size.X), max(0, size.Y))
	landscape := newLandscape(colors, 2*size.Y, wind)
	for y := range size.Y {
		for x := range size.X {
			canvas.SetCell(x, y, &uv.Cell{Content: "▀", Width: 1, Style: uv.Style{Fg: landscape.pixel(x, 2*y), Bg: landscape.pixel(x, 2*y+1)}})
		}
	}
	return canvas
}

type landscape struct {
	colors theme.Scene
	wind   int
	sky    []color.Color
	ground int
	// Mixing colors is slow, so each one is mixed once.
	darkSurface, darkSoil color.Color
}

func newLandscape(colors theme.Scene, height, wind int) landscape {
	ground := height - height/groundShare
	return landscape{
		colors:      colors,
		wind:        wind,
		sky:         lipgloss.Blend1D(max(2, ground), colors.SkyTop, colors.SkyBottom),
		ground:      ground,
		darkSurface: lipgloss.Darken(colors.Surface, speckleShade),
		darkSoil:    lipgloss.Darken(colors.Soil, speckleShade),
	}
}

func (l landscape) pixel(x, y int) color.Color {
	surface := l.ground + hill(x)
	if y < surface {
		return l.skyPixel(x, y)
	}
	base, dark := l.colors.Soil, l.darkSoil
	if y < surface+2 {
		base, dark = l.colors.Surface, l.darkSurface
	}
	if noise(x/2, y)%100 < speckleChance {
		return dark
	}
	return base
}

func (l landscape) skyPixel(x, y int) color.Color {
	row := y / 3
	isCloudRow := row%3 == 1 && y < l.ground*2/3
	if isCloudRow && noise((x+row*4+l.drift(row))/cloudCell, row)%100 < cloudDensity {
		return l.colors.Cloud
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
