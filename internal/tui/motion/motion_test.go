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

func TestLeavingEndsAsSoonAsNothingElseChanges(t *testing.T) {
	window := image.Rect(10, 2, 170, 50)
	for name, destination := range map[string]image.Rectangle{
		"button":          image.Rect(48, 14, 72, 17),
		"distant button":  image.Rect(150, 48, 174, 51),
		"taskbar":         image.Rect(0, 55, 40, 56),
		"almost the same": window.Add(image.Pt(1, 0)),
	} {
		t.Run(name, func(t *testing.T) {
			var area Area
			area.JumpTo(window)
			area.LeaveTo(destination)
			still := 0
			for steps := 0; area.IsMoving() && steps < 1000; steps++ {
				before := area.Current()
				area.Step()
				still++
				if area.Current() != before {
					still = 0
				}
			}
			if area.Current() != destination {
				t.Errorf("stopped at %v", area.Current())
			}
			if waited := time.Duration(still) * Frame; waited > 40*time.Millisecond {
				t.Errorf("stood still for %v before it left", waited)
			}
		})
	}
}

func TestStepTellsWhatIsNew(t *testing.T) {
	var area Area
	area.MoveTo(image.Rect(0, 0, 0, 3))
	steps, moves := 0, 0
	for ; area.IsMoving(); steps++ {
		before := area.Current()
		hasMoved := area.Step()
		if !hasMoved && (area.Current() != before || !area.IsMoving()) {
			t.Fatalf("step %d went from %v to %v without a word", steps, before, area.Current())
		}
		if hasMoved {
			moves++
		}
	}
	if moves > steps/2 {
		t.Errorf("%d of %d steps are something new, in a move of 3 cells", moves, steps)
	}
	if area.Step() {
		t.Error("something still moves")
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
