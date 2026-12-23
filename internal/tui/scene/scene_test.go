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
		for line := range strings.SplitSeq(Draw(theme.Overworld.Scene, size), "\n") {
			if got := lipgloss.Width(line); got != size.X {
				t.Fatalf("%v: a line is %d wide", size, got)
			}
		}
	}
	if got := Draw(theme.Overworld.Scene, image.Point{}); got != "" {
		t.Errorf("an empty size drew %q", got)
	}
}

func TestDrawNeverFlickers(t *testing.T) {
	size := image.Pt(40, 12)
	if Draw(theme.End.Scene, size) != Draw(theme.End.Scene, size) {
		t.Error("the same landscape was drawn in two ways")
	}
}
