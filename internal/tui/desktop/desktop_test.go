package desktop

import (
	"image"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

var palette = theme.Overworld.Palette

func newDesktop() *Desktop {
	content := func(theme.Palette, image.Point, bool) widget.Block {
		return widget.Block{Text: "row", Targets: []widget.Target{{ID: "row", Area: image.Rect(0, 0, 3, 1)}}}
	}
	desktop := New(
		&Window{ID: "back", Title: "back", Content: content},
		&Window{ID: "front", Title: "front", Content: content},
	)
	desktop.Resize(image.Pt(80, 24))
	desktop.Place("back", image.Rect(0, 0, 30, 10))
	desktop.Place("front", image.Rect(20, 5, 50, 15))
	return desktop
}

func (d *Desktop) heights() []int {
	var heights []int
	for _, layer := range d.Layers(palette) {
		heights = append(heights, lipgloss.Height(layer.GetContent()))
	}
	return heights
}

func TestClickFocusesTheWindowInFront(t *testing.T) {
	desktop := newDesktop()
	desktop.Click(palette, image.Pt(25, 7))
	if got := desktop.Focused(); got != "front" {
		t.Errorf("the overlap focused %q", got)
	}
	desktop.Click(palette, image.Pt(5, 5))
	if got := desktop.Focused(); got != "back" {
		t.Errorf("the window behind was not focused: %q", got)
	}
}

func TestClickReturnsTargetsOfTheContent(t *testing.T) {
	target, hit := newDesktop().Click(palette, image.Pt(2, 2))
	if !hit || target.ID != "row" {
		t.Errorf("got %+v, %v", target, hit)
	}
}

func TestClickOutsideDoesNothing(t *testing.T) {
	desktop := newDesktop()
	if _, hit := desktop.Click(palette, image.Pt(79, 23)); hit || desktop.Focused() != "front" {
		t.Error("clicking the background changed something")
	}
}

func TestControlsWork(t *testing.T) {
	const minimize, maximize, closing = 40, 43, 46
	click := func(d *Desktop, x int) { d.Click(palette, image.Pt(x, 6)) }

	desktop := newDesktop()
	click(desktop, minimize)
	if got := desktop.heights()[1]; got != 3 {
		t.Errorf("minimized height = %d, want 3", got)
	}
	click(desktop, minimize)
	if got := desktop.heights()[1]; got != 10 {
		t.Errorf("height after minimizing twice = %d, want 10", got)
	}
	click(desktop, maximize)
	if got := desktop.heights()[1]; got != 24 {
		t.Errorf("maximized height = %d, want 24", got)
	}

	desktop = newDesktop()
	click(desktop, closing)
	if len(desktop.heights()) != 1 || desktop.Focused() != "back" {
		t.Error("closing did not hide the window and focus the next one")
	}
	desktop.Restore()
	if len(desktop.heights()) != 2 {
		t.Error("the window was not restored")
	}
}

func TestOpenBringsAnyWindowBack(t *testing.T) {
	for name, hide := range map[string]func(*Desktop){"closed": (*Desktop).Close, "minimized": (*Desktop).Minimize} {
		desktop := newDesktop()
		hide(desktop)
		desktop.Focus("back")
		desktop.Open("front")
		if heights := desktop.heights(); desktop.Focused() != "front" || heights[len(heights)-1] != 10 {
			t.Errorf("%s: focused = %q, heights = %v", name, desktop.Focused(), heights)
		}
	}
}

func TestActionsWithoutWindows(t *testing.T) {
	desktop := newDesktop()
	desktop.Close()
	desktop.Close()
	desktop.Minimize()
	desktop.Maximize()
	desktop.Close()
	desktop.FocusNext()
	if desktop.Focused() != "" {
		t.Errorf("focused = %q, want none", desktop.Focused())
	}
}

func TestPlaceKeepsWindowsInside(t *testing.T) {
	desktop := newDesktop()
	for _, area := range []image.Rectangle{image.Rect(-40, -5, 10, 5), image.Rect(70, 20, 120, 40), image.Rect(0, 0, 200, 90)} {
		desktop.Place("front", area)
		if got := desktop.top().Area; !got.In(image.Rect(0, 0, 80, 24)) {
			t.Errorf("%v was placed at %v", area, got)
		}
	}
}

func TestFocusedWindowIsMarked(t *testing.T) {
	layers := newDesktop().Layers(palette)
	if !strings.Contains(layers[1].GetContent(), "◆") || strings.Contains(layers[0].GetContent(), "◆") {
		t.Error("only the window in front should be marked")
	}
}
