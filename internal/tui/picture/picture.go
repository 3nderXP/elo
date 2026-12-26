// Package picture draws images with the blocks that every terminal has.
package picture

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"golang.org/x/image/draw"
)

// quadrants has the block for each set of lit corners. The bits are, from the lowest,
// top left, top right, bottom left, and bottom right.
var quadrants = []rune(" ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█")

// Corners is how many pixels a cell has: top left, top right, bottom left, and bottom right.
const Corners = 4

// Draw shows an image in some cells. Each cell has four pixels but only two colors, so
// it uses the pair that is closest to what the image has there.
func Draw(source image.Image, cells image.Point, background color.Color) string {
	pixels := image.NewRGBA(image.Rect(0, 0, cells.X*2, cells.Y*2))
	draw.Draw(pixels, pixels.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(pixels, pixels.Bounds(), source, source.Bounds(), draw.Over, nil)

	lines := make([]string, cells.Y)
	for y := range cells.Y {
		var line strings.Builder
		for x := range cells.X {
			block, lit, unlit := Cell([Corners]color.RGBA{
				pixels.RGBAAt(2*x, 2*y), pixels.RGBAAt(2*x+1, 2*y),
				pixels.RGBAAt(2*x, 2*y+1), pixels.RGBAAt(2*x+1, 2*y+1),
			})
			line.WriteString(lipgloss.NewStyle().Foreground(lit).Background(unlit).Render(block))
		}
		lines[y] = line.String()
	}
	return strings.Join(lines, "\n")
}

// Cell returns the block that is closest to some pixels, with its two colors.
func Cell(pixels [Corners]color.RGBA) (block string, lit, unlit color.RGBA) {
	best, smallest := 0, -1
	// The other half of the sets only swaps the two colors.
	for set := range len(quadrants) / 2 {
		foreground, foregroundError := average(pixels, set)
		background, backgroundError := average(pixels, len(quadrants)-1-set)
		if total := foregroundError + backgroundError; smallest < 0 || total < smallest {
			best, smallest, lit, unlit = set, total, foreground, background
		}
	}
	return string(quadrants[best]), lit, unlit
}

// average returns the color of a set of corners and how far they are from it.
func average(pixels [Corners]color.RGBA, set int) (color.RGBA, int) {
	var red, green, blue, total int
	for i, pixel := range pixels {
		if set>>i&1 == 1 {
			red, green, blue, total = red+int(pixel.R), green+int(pixel.G), blue+int(pixel.B), total+1
		}
	}
	if total == 0 {
		return color.RGBA{A: 255}, 0
	}
	middle := color.RGBA{R: uint8(red / total), G: uint8(green / total), B: uint8(blue / total), A: 255}
	distance := 0
	for i, pixel := range pixels {
		if set>>i&1 == 1 {
			distance += square(pixel.R, middle.R) + square(pixel.G, middle.G) + square(pixel.B, middle.B)
		}
	}
	return middle, distance
}

func square(a, b uint8) int { return (int(a) - int(b)) * (int(a) - int(b)) }
