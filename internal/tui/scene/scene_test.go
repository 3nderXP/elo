package scene

import (
	"image"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

func TestDrawFillsTheSize(t *testing.T) {
	for _, size := range []image.Point{{X: 80, Y: 24}, {X: 7, Y: 3}, {X: 1, Y: 1}} {
		for line := range strings.SplitSeq(Draw(theme.Overworld.Scene, size, 0).Render(), "\n") {
			if got := lipgloss.Width(line); got != size.X {
				t.Fatalf("%v: a line is %d wide", size, got)
			}
		}
	}
	if got := Draw(theme.Overworld.Scene, image.Point{}, 0).Render(); got != "" {
		t.Errorf("an empty size drew %q", got)
	}
}

func TestDrawNeverFlickers(t *testing.T) {
	size := image.Pt(40, 12)
	if Draw(theme.End.Scene, size, 0).Render() != Draw(theme.End.Scene, size, 0).Render() {
		t.Error("the same landscape was drawn in two ways")
	}
}

func TestWindMovesOnlyTheSky(t *testing.T) {
	size := image.Pt(80, 24)
	before := strings.Split(Draw(theme.Overworld.Scene, size, 0).Render(), "\n")
	after := strings.Split(Draw(theme.Overworld.Scene, size, 6).Render(), "\n")
	if strings.Join(before, "") == strings.Join(after, "") {
		t.Error("the clouds did not move")
	}
	for y := size.Y - size.Y/groundShare; y < size.Y; y++ {
		if before[y] != after[y] {
			t.Errorf("row %d of the ground moved", y)
		}
	}
}
