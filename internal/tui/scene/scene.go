// Package scene draws the landscape behind the windows.
package scene

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	groundShare   = 4 // one part in four of the height
	cloudCell     = 6 // clouds are made of blocks this wide
	cloudDensity  = 30
	speckleChance = 25
)

// Draw fills the size with a landscape. Each cell shows two pixels, one above the
// other, which makes them almost square.
func Draw(colors theme.Scene, size image.Point) string {
	if size.X <= 0 || size.Y <= 0 {
		return ""
	}
	landscape := newLandscape(colors, 2*size.Y)
	lines := make([]string, size.Y)
	for y := range size.Y {
		var line strings.Builder
		for x := range size.X {
			line.WriteString(lipgloss.NewStyle().
				Foreground(landscape.pixel(x, 2*y)).
				Background(landscape.pixel(x, 2*y+1)).
				Render("▀"))
		}
		lines[y] = line.String()
	}
	return strings.Join(lines, "\n")
}

type landscape struct {
	colors theme.Scene
	sky    []color.Color
	ground int
}

func newLandscape(colors theme.Scene, height int) landscape {
	ground := height - height/groundShare
	return landscape{
		colors: colors,
		sky:    lipgloss.Blend1D(max(2, ground), colors.SkyTop, colors.SkyBottom),
		ground: ground,
	}
}

func (l landscape) pixel(x, y int) color.Color {
	surface := l.ground + hill(x)
	if y < surface {
		return l.skyPixel(x, y)
	}
	base := l.colors.Soil
	if y < surface+2 {
		base = l.colors.Surface
	}
	if noise(x/2, y)%100 < speckleChance {
		return lipgloss.Darken(base, 0.12)
	}
	return base
}

func (l landscape) skyPixel(x, y int) color.Color {
	row := y / 3
	isCloudRow := row%3 == 1 && y < l.ground*2/3
	if isCloudRow && noise((x+row*4)/cloudCell, row)%100 < cloudDensity {
		return l.colors.Cloud
	}
	return l.sky[min(y, len(l.sky)-1)]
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
