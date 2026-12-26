package scene

import (
	"image"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/tui/theme"
)

const manyBreezes = 2000

// crowdOf returns the creatures that teleport in a landscape, and the pictures of the lands
// where they may stand.
func crowdOf(t *testing.T, chosen theme.Scene, size image.Point) (*painting, crowd, []distantLand) {
	t.Helper()
	p := newPainting(chosen, size, 0)
	var lands []distantLand
	for order, thing := range chosen.Sky {
		for _, picture := range p.place(thing, order) {
			lands = append(lands, distantLand{picture, thing.Distance})
		}
	}
	for order, thing := range chosen.Things {
		if start := p.place(thing, order); len(thing.Smaller) > 0 {
			p.rooms, p.trunks = nil, nil
			return p, p.gather(thing, start, lands), lands
		}
	}
	t.Fatal("nothing teleports")
	return nil, crowd{}, nil
}

func TestCreaturesTeleport(t *testing.T) {
	_, creatures, _ := crowdOf(t, theme.End.Scene, image.Pt(190, 100))
	wasNear, wasFar, wasNowhere := false, false, false
	for wind := range manyBreezes {
		for _, spot := range creatures.spotsAt(wind) {
			wasNear = wasNear || spot >= 0 && spot < creatures.near
			wasFar = wasFar || spot >= creatures.near
			wasNowhere = wasNowhere || spot == nowhere
		}
	}
	if !wasNear || !wasFar || !wasNowhere {
		t.Errorf("near: %t, far: %t, nowhere: %t; want all", wasNear, wasFar, wasNowhere)
	}
}

func TestCreaturesStartNear(t *testing.T) {
	_, creatures, _ := crowdOf(t, theme.End.Scene, image.Pt(190, 100))
	for creature, spot := range creatures.spotsAt(0) {
		if spot != creature {
			t.Errorf("creature %d starts in the spot %d", creature, spot)
		}
	}
}

func TestCreaturesStayForAWhile(t *testing.T) {
	_, creatures, _ := crowdOf(t, theme.End.Scene, image.Pt(190, 100))
	changes, before := 0, creatures.choose(0, 0)
	for wind := range manyBreezes {
		now := creatures.choose(0, wind)
		if now != before {
			changes++
		}
		before = now
	}
	if changes == 0 || changes > manyBreezes/shortestStay {
		t.Errorf("it moved %d times in %d breezes", changes, manyBreezes)
	}
}

func TestCreaturesNeverOverlap(t *testing.T) {
	_, creatures, _ := crowdOf(t, theme.End.Scene, image.Pt(320, 100))
	for wind := range manyBreezes {
		spots := creatures.spotsAt(wind)
		for creature, spot := range spots {
			if slices.ContainsFunc(spots[:creature], func(other int) bool { return creatures.isOver(spot, other) }) {
				t.Fatalf("breeze %d: the creature %d is over another", wind, creature)
			}
		}
	}
}

func TestFarCreaturesStandOnLand(t *testing.T) {
	for _, size := range []image.Point{{X: 80, Y: 48}, {X: 190, Y: 100}, {X: 320, Y: 180}} {
		p, creatures, lands := crowdOf(t, theme.End.Scene, size)
		if creatures.near == len(creatures.spots) {
			t.Errorf("%v: no creature fits far away", size)
		}
		for _, far := range creatures.spots[creatures.near:] {
			feet := p.areaOf(far.sprite)
			if !slices.ContainsFunc(lands, func(land distantLand) bool {
				area := p.areaOf(land.sprite)
				isOnFloor := feet.Max.Y == area.Min.Y+floorOf(land.rows)*p.unit
				return land.distance > 0 && isOnFloor && feet.Min.X >= area.Min.X && feet.Max.X <= area.Max.X
			}) {
				t.Errorf("%v: a creature at %v is in the air", size, feet)
			}
		}
	}
}
