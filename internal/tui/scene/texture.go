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
	ink := solid(base)
	channel := func(value uint8) uint8 { return uint8(min(255, float64(value)*light)) }
	return color.RGBA{R: channel(ink.R), G: channel(ink.G), B: channel(ink.B), A: 255}
}

// hazy makes a color pale, as the air does with what is far. What shines still does.
func hazy(base, air color.Color) color.Color {
	ink, haze := solid(base), solid(air)
	channel := func(value, mist uint8) uint8 { return 255 - uint8(int(255-value)*int(255-mist)/255) }
	return color.RGBA{R: channel(ink.R, haze.R), G: channel(ink.G, haze.G), B: channel(ink.B, haze.B), A: 255}
}

func solid(ink color.Color) color.RGBA {
	red, green, blue, _ := ink.RGBA()
	return color.RGBA{R: uint8(red >> 8), G: uint8(green >> 8), B: uint8(blue >> 8), A: 255}
}
