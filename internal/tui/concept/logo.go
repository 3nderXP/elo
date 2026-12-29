package concept

import (
	"image"

	"github.com/3nderXP/elo/internal/tui/terrain"
	"github.com/3nderXP/elo/internal/tui/theme"
)

// letters follow the sign of the website.
var letters = []string{
	".......###.......",
	".......###.......",
	".......###.......",
	"######.###.######",
	"##..##.###.##..##",
	"######.###.##..##",
	"##.....###.##..##",
	"######.###.######",
}

// drawLogo carves the letters in the wood of the theme, with light from above.
func drawLogo(palette theme.Palette, scale int) bitmap {
	depth := scale - 1
	shape := map[image.Point]bool{}
	size := image.Pt(len(letters[0]), len(letters)).Mul(scale)
	isFilled := func(at image.Point) bool {
		return at.In(image.Rectangle{Max: size}) && letters[at.Y/scale][at.X/scale] == '#'
	}
	for y := range size.Y {
		for x := range size.X {
			at := image.Pt(x, y)
			shape[at] = isFilled(at) && !(scale > 1 && isCorner(at, isFilled))
		}
	}

	const outline = 1
	drawn := newBitmap(size.Add(image.Pt(2*outline, 2*outline+depth)))
	place := func(at image.Point) image.Point { return at.Add(image.Pt(outline, outline)) }
	for at, isInk := range shape {
		if !isInk {
			continue
		}
		for y := -outline; y <= outline+depth; y++ {
			for x := -outline; x <= outline; x++ {
				if _, taken := drawn.pixels[place(at.Add(image.Pt(x, y)))]; !taken {
					drawn.pixels[place(at.Add(image.Pt(x, y)))] = palette.Ink
				}
			}
		}
	}
	for at, isInk := range shape {
		if isInk && depth > 0 && !shape[at.Add(image.Pt(0, 1))] {
			drawn.pixels[place(at.Add(image.Pt(0, depth)))] = palette.WoodDark
		}
	}
	for at, isInk := range shape {
		if !isInk {
			continue
		}
		face := palette.Wood
		if !shape[at.Sub(image.Pt(0, 1))] || terrain.Noise(at.X, at.Y)%7 == 0 {
			face = palette.WoodLit
		}
		drawn.pixels[place(at)] = face
	}
	return drawn
}

// isCorner tells whether a pixel has nothing on two sides that meet.
func isCorner(at image.Point, isFilled func(image.Point) bool) bool {
	isAlone := func(before, after image.Point) bool { return !isFilled(at.Add(before)) && !isFilled(at.Add(after)) }
	left, right, up, down := image.Pt(-1, 0), image.Pt(1, 0), image.Pt(0, -1), image.Pt(0, 1)
	return isAlone(left, up) || isAlone(right, up) || isAlone(left, down) || isAlone(right, down)
}
