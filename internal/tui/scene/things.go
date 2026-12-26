package scene

import (
	"image"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/tui/terrain"
	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	// farthest is how many blocks a thing may move to find a place.
	farthest = 5
	// Two trunks have some blocks between them. A trunk is tall and narrow.
	betweenTrunks, leastTrunk, widestTrunk = 1.5, 2, 1.5
)

// sprite is a picture in its place.
type sprite struct {
	rows   []string
	inks   map[rune]texture
	corner image.Point
	// pixel is the size of the ones of the art, or 0 when they are half as wide as usual.
	pixel int
}

func (s sprite) isFine() bool { return s.pixel == 0 }

func (s sprite) size() image.Point {
	if s.isFine() {
		return image.Pt(len(s.rows[0])/2, len(s.rows))
	}
	return image.Pt(len(s.rows[0]), len(s.rows)).Mul(s.pixel)
}

func (s sprite) area() image.Rectangle {
	return image.Rectangle{Min: s.corner, Max: s.corner.Add(s.size())}
}

func rowsOf(art string) []string { return strings.Split(strings.TrimSpace(art), "\n") }

func inksOf(thing theme.Thing) map[rune]texture {
	inks := make(map[rune]texture, len(thing.Colors))
	for letter, ink := range thing.Colors {
		inks[letter] = newTexture(ink, 1)
	}
	return inks
}

// place repeats a thing along the landscape. Its order makes two things with the same spacing
// stand in different places.
func (p *painting) place(thing theme.Thing, order int) []sprite {
	var sprites []sprite
	rows, inks := rowsOf(thing.Art), inksOf(thing)
	width, spacing, moved := len(rows[0])*p.unit, thing.Spacing*p.unit, 0
	if thing.Position == theme.Floating {
		moved = p.wind / (1 + order%2)
	}
	first, last := (moved-width)/spacing-1, (moved+p.size.X)/spacing
	for slot := first; slot <= last; slot++ {
		chance := int(terrain.Noise(slot, order+1) >> 1)
		left := slot*spacing + chance%max(1, spacing-width) - moved
		grown := grow(rows, thing.Stem, chance/7)
		if corner, hasPlace := p.placeFor(grown, thing, left, chance/11); hasPlace {
			sprites = append(sprites, sprite{grown, inks, corner, p.unit})
			p.remember(grown, thing, corner)
		}
	}
	return sprites
}

// remember keeps other things away from a new one.
func (p *painting) remember(rows []string, thing theme.Thing, corner image.Point) {
	if thing.Room > 0 {
		p.rooms = append(p.rooms, room{thing.Position, corner.X, corner.X + len(rows[0])*p.unit})
	}
	start, width := feetOf(rows[len(rows)-1])
	isTrunk := len(rows)*p.unit >= p.length(leastTrunk) && width*p.unit <= p.length(widestTrunk)
	if thing.Position == theme.Standing && isTrunk {
		p.trunks = append(p.trunks, corner.X+start*p.unit+width*p.unit/2)
	}
}

func (p *painting) rememberAll(pictures []sprite, thing theme.Thing) {
	for _, picture := range pictures {
		p.remember(picture.rows, thing, picture.corner)
	}
}

// room is the columns that belong to one thing. What is far does not take the room of what is near.
type room struct {
	position    theme.Position
	first, last int
}

func (p *painting) hasRoom(thing theme.Thing, first, width int) bool {
	distance := thing.Room * p.unit
	return thing.Room == 0 || !slices.ContainsFunc(p.rooms, func(taken room) bool {
		return taken.position == thing.Position && first < taken.last+distance && taken.first < first+width+distance
	})
}

func grow(rows []string, stem theme.Stem, chance int) []string {
	end := len(rows) - stem.Above
	return slices.Insert(slices.Clone(rows), end, slices.Repeat(rows[end-stem.Rows:end], chance%(stem.Most+1))...)
}

// placeFor returns the corner of a picture, or false when nothing holds it there.
func (p *painting) placeFor(rows []string, thing theme.Thing, left, chance int) (image.Point, bool) {
	size := image.Pt(len(rows[0]), len(rows)).Mul(p.unit)
	switch thing.Position {
	case theme.Hanging:
		middle := left + size.X/2
		return image.Pt(left, p.ceilingAt(middle)-p.unit), true
	case theme.Floating, theme.Distant:
		highest, lowest := p.lowestCeiling()+p.unit, p.level-size.Y-4*p.block()
		floor := floorOf(rows) * p.unit
		if thing.Distance > 0 {
			highest = max(highest, p.tallestAt(thing.Distance)-floor)
		}
		top := highest + chance%max(1, lowest-highest)
		if thing.Distance > 0 {
			// Two rows share the colors of a cell, so the feet of a creature need one of their own.
			top += (top + floor) % 2
		}
		return image.Pt(left, top), p.hasRoom(thing, left, size.X)
	case theme.Afloat:
		moved, isFound := p.nearest(left, size.X, p.isLiquid)
		return image.Pt(moved, p.rowOf(p.scene.Ground.Liquid.Level)-size.Y+p.unit), isFound
	}
	start, width := feetOf(rows[len(rows)-1])
	moved, isFound := p.nearest(left+start*p.unit, width*p.unit, func(feet, _ int) bool {
		return p.canStand(rows, thing, feet-start*p.unit)
	})
	// Something wide may stand on uneven ground, but not partly out of an island.
	if !isFound && thing.Room == 0 && p.scene.Ground.Below == nil {
		moved, isFound = p.nearest(left+start*p.unit, width*p.unit, p.isLand)
	}
	return image.Pt(moved-start*p.unit, p.lowest(moved, width*p.unit)-size.Y), isFound
}

func (p *painting) canStand(rows []string, thing theme.Thing, left int) bool {
	start, width := feetOf(rows[len(rows)-1])
	return p.isFree(left+start*p.unit, width*p.unit) && p.hasRoom(thing, left, len(rows[0])*p.unit)
}

func feetOf(row string) (start, width int) {
	start = strings.IndexFunc(row, func(letter rune) bool { return letter != '.' })
	return start, len(strings.TrimRight(row, ".")) - start
}

// nearest looks to both sides for a place that is suitable for something of a width.
func (p *painting) nearest(left, width int, isSuitable func(left, width int) bool) (int, bool) {
	for away := 0; away <= farthest*p.block(); away += p.unit {
		for _, moved := range []int{left + away, left - away} {
			if isSuitable(moved, width) {
				return moved, true
			}
		}
	}
	return 0, false
}

func (p *painting) isLiquid(left, width int) bool {
	liquid := p.scene.Ground.Liquid
	return liquid.Color != nil && !p.isDry(left) && !p.isDry(left+width/2) && !p.isDry(left+width-1)
}

func (p *painting) isLand(left, width int) bool { return p.isDry(left + width/2) }

// isFree tells if the ground is level and has no trunk near it.
func (p *painting) isFree(left, width int) bool {
	middle := left + width/2
	isTaken := slices.ContainsFunc(p.trunks, func(trunk int) bool {
		return max(trunk-middle, middle-trunk) < p.length(betweenTrunks)
	})
	return !isTaken && p.isLevel(left, width)
}

func (p *painting) isLevel(left, width int) bool {
	highest, lowest := p.size.Y, 0
	for x := left; x < left+width; x += p.unit {
		if !p.isDry(x) {
			return false
		}
		row := p.surfaceOf(p.scene.Ground, x)
		highest, lowest = min(highest, row), max(lowest, row)
	}
	return lowest-highest <= p.block()/2
}

func (p *painting) isDry(x int) bool {
	ground := p.scene.Ground
	row := p.surfaceOf(ground, x)
	return row < p.undersideOf(ground, x) && (ground.Liquid.Color == nil || row < p.rowOf(ground.Liquid.Level))
}

// lowest returns the lowest surface below something, so none of it is in the air. The ground
// is painted later, and hides what is under it.
func (p *painting) lowest(left, width int) int {
	lowest := p.surfaceOf(p.scene.Ground, left+width/2)
	for x := left; x < left+width; x += p.unit {
		if p.isDry(x) {
			lowest = max(lowest, p.surfaceOf(p.scene.Ground, x))
		}
	}
	return lowest
}

func (p *painting) stamp(picture sprite) {
	pixel, corner, screen, set := picture.pixel, picture.corner, image.Rectangle{Max: p.size}, p.set
	if picture.isFine() {
		pixel, set = 1, p.setHalf
		corner.X *= 2
		screen.Max.X *= 2
	}
	for y := range len(picture.rows) * pixel {
		for x := range len(picture.rows[0]) * pixel {
			ink, isDrawn := picture.inks[rune(picture.rows[y/pixel][x/pixel])]
			if at := corner.Add(image.Pt(x, y)); isDrawn && at.In(screen) {
				set(at.X, at.Y, ink.at(x, y))
			}
		}
	}
}
