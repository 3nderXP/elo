package motion

import (
	"image"
	"testing"
	"time"
)

func TestAreaArrivesQuickly(t *testing.T) {
	var area Area
	start, destination := image.Rect(10, 10, 20, 11), image.Rect(0, 0, 80, 24)
	area.JumpTo(start)
	area.MoveTo(destination)
	if area.Current() != start {
		t.Errorf("started at %v", area.Current())
	}
	steps := 0
	for ; area.IsMoving() && steps < 1000; steps++ {
		area.Step()
	}
	if area.Current() != destination {
		t.Errorf("stopped at %v", area.Current())
	}
	if spent := time.Duration(steps) * Frame; spent > 700*time.Millisecond {
		t.Errorf("took %v", spent)
	}
}

func TestChangingTheDestinationContinuesFromTheCurrentPlace(t *testing.T) {
	var area Area
	area.MoveTo(image.Rect(0, 0, 100, 100))
	for range 5 {
		area.Step()
	}
	before := area.Current()
	area.MoveTo(image.Rectangle{})
	if area.Current() != before {
		t.Errorf("jumped from %v to %v", before, area.Current())
	}
}
