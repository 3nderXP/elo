package scene

import (
	"image"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/tui/terrain"
	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	// A creature stays in a place for some breezes.
	shortestStay, longestStay = 12, 22
	// Of a hundred times, it goes this many near and far. In the others it is nowhere.
	nearShare, farShare = 50, 35

	betweenPlaces = 4  // in pixels of the art
	sparkChance   = 12 // in a hundred
	sparkMargin   = 2  // in pixels of the art
)

// nowhere is the place of a creature that is not in the landscape.
const nowhere = -1

// spot is where a creature may be. Its area has some space around the picture.
type spot struct {
	sprite
	area image.Rectangle
}

// crowd has the creatures of a kind that teleport. The spots never change, so nothing else
// moves when a creature leaves.
type crowd struct {
	// spots has the near ones first, and each creature starts in the one with its number.
	spots []spot
	near  int
	count int
}

// distantLand is something in the sky where a creature may stand when it has a distance.
type distantLand struct {
	sprite
	distance int
}

// gather returns a crowd that starts in some places, and finds where else it may go.
func (p *painting) gather(thing theme.Thing, start []sprite, lands []distantLand) crowd {
	rows, inks := rowsOf(thing.Art), inksOf(thing)
	places := slices.Clone(start)
	for left := 0; left+len(rows[0])*p.unit <= p.size.X; left += betweenPlaces * p.unit {
		if p.canStand(rows, thing, left) {
			corner, _ := p.placeFor(rows, thing, left, 0)
			places = append(places, sprite{rows, inks, corner})
		}
	}
	near := len(places)
	for _, land := range lands {
		if land.distance > 0 && land.distance <= len(thing.Smaller) {
			places = append(places, p.placesOn(land, rowsOf(thing.Smaller[land.distance-1]), inks)...)
		}
	}
	found := crowd{near: near, count: len(start)}
	for _, place := range places {
		found.spots = append(found.spots, spot{place, p.areaOf(place).Inset(-sparkMargin * p.unit)})
	}
	return found
}

// tallestAt returns the space that creatures need above a land at a distance.
func (p *painting) tallestAt(distance int) int {
	tallest := 0
	for _, thing := range p.scene.Things {
		if distance <= len(thing.Smaller) {
			tallest = max(tallest, len(rowsOf(thing.Smaller[distance-1]))*p.unit)
		}
	}
	return tallest
}

// floorOf returns the first row without gaps, which is where creatures stand.
func floorOf(rows []string) int {
	return slices.IndexFunc(rows, func(row string) bool { return !strings.Contains(row, ".") })
}

func (p *painting) placesOn(land distantLand, rows []string, inks map[rune]texture) []sprite {
	var places []sprite
	for x := len(rows[0]); x+len(rows[0]) < len(land.rows[0]); x += betweenPlaces {
		place := sprite{rows, inks, land.corner.Add(image.Pt(x, floorOf(land.rows)-len(rows)).Mul(p.unit))}
		if p.areaOf(place).In(image.Rectangle{Max: p.size}) {
			places = append(places, place)
		}
	}
	return places
}

// spotsAt returns where each creature is. Who would be over another is nowhere.
func (c crowd) spotsAt(wind int) []int {
	spots := make([]int, c.count)
	for creature := range spots {
		spots[creature] = c.choose(creature, wind)
		if slices.ContainsFunc(spots[:creature], func(taken int) bool { return c.isOver(spots[creature], taken) }) {
			spots[creature] = nowhere
		}
	}
	return spots
}

func (c crowd) isOver(one, other int) bool {
	return one != nowhere && other != nowhere && c.spots[one].area.Overlaps(c.spots[other].area)
}

func (c crowd) choose(creature, wind int) int {
	chance := int(terrain.Noise(creature, 0) >> 1)
	stay := shortestStay + chance%(longestStay-shortestStay)
	visit := (wind + 1 + chance/longestStay%(stay-1)) / stay
	if visit <= 0 {
		return creature
	}
	luck := int(terrain.Noise(creature, visit) >> 1)
	share, choice, far := luck%100, luck/100, len(c.spots)-c.near
	if share < nearShare {
		return choice % c.near
	}
	if share < nearShare+farShare && far > 0 {
		return c.near + choice%far
	}
	return nowhere
}

// teleport adds the creatures where they are now, with sparks where one left or arrived.
func (p *painting) teleport(creatures crowd, far, near *layer) {
	before, now := creatures.spotsAt(p.wind-1), creatures.spotsAt(p.wind)
	for index, place := range creatures.spots {
		chosen := near
		if index >= creatures.near {
			chosen = far
		}
		isHere := slices.Contains(now, index)
		if isHere {
			chosen.pictures = append(chosen.pictures, place.sprite)
		}
		if isHere != slices.Contains(before, index) {
			chosen.sparks = append(chosen.sparks, place.area)
		}
	}
}

func (p *painting) addSparks(area image.Rectangle) {
	area = area.Intersect(image.Rectangle{Max: p.size})
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if terrain.Noise(x/p.unit, y/p.unit+p.wind)%100 < sparkChance {
				p.set(x, y, p.scene.Motes.Color)
			}
		}
	}
}
