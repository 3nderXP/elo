package scene

import (
	"image"
	"strings"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// floatingPace is how many breezes a floating thing needs to move one pixel.
const floatingPace = 2

// add repeats a thing along the landscape. Its order makes two things with the same spacing
// stand in different places.
func (p painting) add(thing theme.Thing, order int) {
	rows := strings.Split(strings.TrimSpace(thing.Art), "\n")
	size := image.Pt(len(rows[0]), len(rows))
	moved := 0
	if thing.Position == theme.Floating {
		moved = p.landscape.wind / floatingPace
	}
	first := (moved-size.X)/thing.Spacing - 1
	last := (moved + p.size.X) / thing.Spacing
	for slot := first; slot <= last; slot++ {
		chance := int(noise(slot, order+1))
		left := slot*thing.Spacing + chance%max(1, thing.Spacing-size.X) - moved
		p.stamp(rows, thing, image.Pt(left, p.top(thing.Position, left+size.X/2, size.Y, chance)))
	}
}

func (p painting) top(position theme.Position, middle, height, chance int) int {
	switch position {
	case theme.Hanging:
		return p.landscape.ceilingAt(middle)
	case theme.Floating:
		highest, lowest := p.landscape.ground/8, p.landscape.ground*2/3-height
		return highest + chance/7%max(1, lowest-highest)
	}
	return p.landscape.surface(middle) - height
}

func (p painting) stamp(rows []string, thing theme.Thing, corner image.Point) {
	area := image.Rectangle{Max: p.size}
	for y, row := range rows {
		for x, letter := range row {
			at := corner.Add(image.Pt(x, y))
			if ink, isDrawn := thing.Colors[letter]; isDrawn && at.In(area) {
				p.pixels[at.Y*p.size.X+at.X] = ink
			}
		}
	}
}
