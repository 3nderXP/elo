package scene

import (
	"image/color"
	"math"

	"github.com/3nderXP/elo/internal/tui/terrain"
	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	edgeLight    = 1.18
	deepest      = 5 // how many times the soil may get darker, once in each half block
	strataShade  = 0.13
	glowChance   = 3 // in a hundred
	ceilingLevel = 1 // in blocks
)

// addLand paints from the surface down. The strata are how many times its soil gets darker.
func (p *painting) addLand(land theme.Land, strata int) {
	if land.Shape == nil {
		return
	}
	paint := p.paintFor(land, strata)
	for x := range p.size.X {
		top, bottom := p.surfaceOf(land, x), p.undersideOf(land, x)
		for y := max(0, top); y < min(bottom, p.size.Y); y++ {
			p.set(x, y, paint.at(x, y, y-top, y-p.level))
		}
		p.fill(land.Liquid, x, top)
	}
}

// addCeiling paints from the edge up.
func (p *painting) addCeiling() {
	if p.scene.Ceiling.Shape == nil {
		return
	}
	paint := p.paintFor(p.scene.Ceiling, deepest)
	for x := range p.size.X {
		edge := p.ceilingAt(x)
		for y := range min(edge, p.size.Y) {
			p.set(x, y, paint.at(x, y, edge-1-y, edge-1-y))
		}
	}
}

func (p *painting) fill(liquid theme.Liquid, x, bottom int) {
	if liquid.Color == nil {
		return
	}
	level := p.rowOf(liquid.Level)
	bright, calm := newTexture(liquid.Color, edgeLight), newTexture(liquid.Color, 1)
	for y := max(0, level); y < min(bottom, p.size.Y); y++ {
		ink := calm
		if y < level+p.unit {
			ink = bright
		}
		p.set(x, y, ink.at(x/(2*p.unit), y/p.unit))
	}
}

func (p *painting) surfaceOf(land theme.Land, x int) int { return p.rowOf(land.Shape(p.distance(x))) }

func (p *painting) undersideOf(land theme.Land, x int) int {
	if land.Below == nil {
		return p.size.Y
	}
	return p.rowOf(land.Below(p.distance(x)))
}

// ceilingAt returns the first row of air, which is 0 under an open sky.
func (p *painting) ceilingAt(x int) int {
	if p.scene.Ceiling.Shape == nil {
		return 0
	}
	return max(0, p.length(ceilingLevel+p.scene.Ceiling.Shape(p.distance(x))))
}

// lowestCeiling is the same for the whole landscape, so what flies does not jump.
func (p *painting) lowestCeiling() int {
	lowest := 0
	for x := 0; x < p.size.X; x += p.unit {
		lowest = max(lowest, p.ceilingAt(x))
	}
	return lowest
}

func (p *painting) distance(x int) float64 { return float64(x) / float64(p.block()) }

func (p *painting) rowOf(height float64) int { return p.level - p.length(height) }

func (p *painting) length(blocks float64) int { return int(math.Round(blocks * float64(p.block()))) }

// paint has the colors of a land, mixed once because that is slow, and its sizes in pixels.
type paint struct {
	unit, block, cover int
	edge, surface      texture
	soil               []texture
	glow               color.Color
}

func (p *painting) paintFor(land theme.Land, strata int) *paint {
	created := &paint{
		unit:    p.unit,
		block:   p.block(),
		cover:   p.length(land.Cover),
		edge:    newTexture(land.Surface, edgeLight),
		surface: newTexture(land.Surface, 1),
		glow:    land.Glow,
	}
	for i := range strata + 1 {
		created.soil = append(created.soil, newTexture(land.Soil, 1-strataShade*float64(i)))
	}
	return created
}

// at returns the color of a pixel. Its depth starts at the surface, and it is below the usual
// level of the ground, or above it when negative.
func (c *paint) at(x, y, depth, below int) color.Color {
	if depth < c.unit {
		return c.edge.at(x, y)
	}
	ragged := int(terrain.Noise(x/c.unit, 1)%2) * c.unit
	if depth < c.cover+ragged {
		return c.surface.at(x, y)
	}
	if c.glow != nil && terrain.Noise(x/(2*c.unit), y/c.unit)%100 < glowChance {
		return c.glow
	}
	stratum := (below - c.block) / (c.block / 2)
	return c.soil[min(max(0, stratum), len(c.soil)-1)].at(x/2, y)
}
