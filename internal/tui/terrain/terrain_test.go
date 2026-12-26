package terrain

import (
	"math"
	"testing"
)

func TestHillsAreMadeOfBlocks(t *testing.T) {
	hills := Hills(1, Wave{Height: 2, Length: 20}, Wave{Height: 0.5, Length: 7, Start: 0.3})
	for distance := -40.0; distance < 40; distance += 0.25 {
		if height := hills(distance); height != snap(height, halfBlock) || height != hills(math.Floor(distance)) {
			t.Fatalf("%.2f blocks away the ground is %.2f high", distance, height)
		}
	}
}

func TestDunesFallFasterThanTheyRise(t *testing.T) {
	dune := Dunes(2, 10)
	top := 0.0
	for distance := 0.0; distance < 10; distance += smallest {
		if dune(distance) > dune(top) {
			top = distance
		}
	}
	if top <= 5 || dune(0) != 0 {
		t.Errorf("the top is at %.2f of 10, and it starts at %.2f", top, dune(0))
	}
}

func TestPlateausRepeat(t *testing.T) {
	plateaus := Plateaus(Piece{Width: 2, Height: 1}, Piece{Width: 3, Height: -1})
	for distance, want := range map[float64]float64{0: 1, 1.9: 1, 2: -1, 4.9: -1, 5: 1, -1: -1, -4: 1} {
		if got := plateaus(distance); got != want {
			t.Errorf("%.1f: got %.1f, want %.1f", distance, got, want)
		}
	}
}

func TestDomesAreFlatBetweenThem(t *testing.T) {
	domes, holes := Domes(12, 8, 3), Domes(12, 8, -3)
	highest, flat := 0.0, 0
	for distance := 0.0; distance < 120; distance += halfBlock {
		highest = max(highest, domes(distance))
		if domes(distance) == 0 {
			flat++
		}
		if domes(distance) != -holes(distance) {
			t.Fatalf("a hole is not a dome upside down at %.1f", distance)
		}
	}
	if highest < 2.5 || flat < 240/12*4 {
		t.Errorf("the highest is %.2f, and %d places are flat", highest, flat)
	}
}

func TestIslandsHaveAGapAndABottom(t *testing.T) {
	islands := Islands{Every: 12, Width: 9, Lowest: 0, Highest: 3, Depth: 2}
	land, gap := 0, 0
	for distance := 0.0; distance < 240; distance++ {
		top, bottom := islands.Top(distance), islands.Bottom(distance)
		if top == nowhere {
			gap++
			continue
		}
		land++
		if top < -halfBlock || top > 3 || bottom >= top {
			t.Errorf("at %.0f the island goes from %.2f to %.2f", distance, top, bottom)
		}
	}
	if gap < 240/12*3 || land < 240/12*6 {
		t.Errorf("%d blocks of land and %d of nothing", land, gap)
	}
}

func TestSumPutsAShapeOverAnother(t *testing.T) {
	flat := Plateaus(Piece{Width: 1, Height: 2})
	if got := Sum(flat, flat, flat)(7); got != 6 {
		t.Errorf("got %.1f", got)
	}
}
