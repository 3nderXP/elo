package scene

import (
	"image/color"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

// texture is a color in a few shades, as the pixels of a block have.
type texture [4]color.Color

// newTexture makes the color brighter with more light than 1, and darker with less.
func newTexture(base color.Color, light float64) texture {
	var shades texture
	for i, shade := range [len(shades)]float64{0.89, 0.95, 1, 1.05} {
		shades[i] = lit(base, light*shade)
	}
	return shades
}

func (t *texture) at(x, y int) color.Color { return t[terrain.Noise(x, y)%uint32(len(t))] }

func lit(base color.Color, light float64) color.Color {
	red, green, blue, _ := base.RGBA()
	channel := func(value uint32) uint8 { return uint8(min(255, float64(value>>8)*light)) }
	return color.RGBA{R: channel(red), G: channel(green), B: channel(blue), A: 255}
}
