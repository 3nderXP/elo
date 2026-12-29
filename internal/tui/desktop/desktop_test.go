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
	desktop := New(false,
		&Window{ID: "back", Title: "back", Content: content},
		&Window{ID: "front", Title: "front", Content: content},
	)
	desktop.Resize(image.Pt(80, 24))
	desktop.Place("back", image.Rect(0, 0, 30, 10))
	desktop.Place("front", image.Rect(20, 5, 50, 15))
	desktop.Open("back", image.Rectangle{})
	desktop.Open("front", image.Rectangle{})
	return desktop
}

func (d *Desktop) heights() []int {
	var heights []int
	for _, layer := range d.Draw(palette, true) {
		heights = append(heights, lipgloss.Height(layer.Block.Text))
	}
	return heights
}

func TestClickFocusesTheWindowInFront(t *testing.T) {
	desktop := newDesktop()
	desktop.Click(palette, image.Pt(25, 7), false)
	if got := desktop.Focused(); got != "front" {
		t.Errorf("the overlap focused %q", got)
	}
	desktop.Click(palette, image.Pt(5, 5), false)
	if got := desktop.Focused(); got != "back" {
		t.Errorf("the window behind was not focused: %q", got)
	}
}

func TestClickReturnsTargetsOfTheContent(t *testing.T) {
	target, hit := newDesktop().Click(palette, image.Pt(2, 2), false)
	if !hit || target.ID != "row" {
		t.Errorf("got %+v, %v", target, hit)
	}
}

func TestClickOutsideDoesNothing(t *testing.T) {
	desktop := newDesktop()
	if _, hit := desktop.Click(palette, image.Pt(79, 23), false); hit || desktop.Focused() != "front" {
		t.Error("clicking the background changed something")
	}
}

func TestControlsWork(t *testing.T) {
	const minimize, maximize, closing = 37, 40, 43
	click := func(d *Desktop, x int) { d.Click(palette, image.Pt(x, 6), false) }

	desktop := newDesktop()
	click(desktop, minimize)
	if len(desktop.heights()) != 1 || !desktop.IsRunning("front") || desktop.Focused() != "back" {
		t.Error("minimizing did not hide the window and focus the next one")
	}
	desktop.FocusNext()
	desktop.FocusNext()
	if desktop.Focused() != "front" || desktop.heights()[1] != 10 {
		t.Errorf("focused = %q, heights = %v", desktop.Focused(), desktop.heights())
	}
	click(desktop, maximize)
	if got := desktop.heights()[1]; got != 24 {
		t.Errorf("maximized height = %d, want 24", got)
	}

	desktop = newDesktop()
	click(desktop, closing)
	if len(desktop.heights()) != 1 || desktop.IsRunning("front") {
		t.Error("closing did not hide the window")
	}
	desktop.Open("front", image.Rectangle{})
	if len(desktop.heights()) != 2 || desktop.Focused() != "front" {
		t.Error("the window did not open again")
	}
}

func TestDoubleClickOnTheTitleMaximizes(t *testing.T) {
	desktop := newDesktop()
	desktop.Click(palette, image.Pt(25, 6), true)
	if got := desktop.heights()[1]; got != 24 {
		t.Errorf("height = %d, want 24", got)
	}
}

func TestDragging(t *testing.T) {
	tests := map[string]struct {
		from, to image.Point
		want     image.Rectangle
	}{
		"title bar":     {image.Pt(25, 6), image.Pt(15, 3), image.Rect(10, 2, 40, 12)},
		"off screen":    {image.Pt(25, 6), image.Pt(200, 90), image.Rect(50, 14, 80, 24)},
		"right edge":    {image.Pt(49, 10), image.Pt(59, 20), image.Rect(20, 5, 60, 15)},
		"bottom corner": {image.Pt(49, 14), image.Pt(59, 19), image.Rect(20, 5, 60, 20)},
		"left edge":     {image.Pt(20, 10), image.Pt(10, 10), image.Rect(10, 5, 50, 15)},
		"top edge":      {image.Pt(30, 5), image.Pt(30, 1), image.Rect(20, 1, 50, 15)},
		"too small":     {image.Pt(49, 14), image.Pt(0, 0), image.Rect(20, 5, 20+smallest.X, 5+smallest.Y)},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			desktop := newDesktop()
			desktop.Click(palette, test.from, false)
			desktop.Drag(test.to)
			desktop.Drop()
			desktop.Drag(image.Pt(1, 1))
			if got := desktop.top().Area; got != test.want {
				t.Errorf("area = %v, want %v", got, test.want)
			}
			desktop.Place("front", image.Rect(0, 0, 40, 10))
			if got := desktop.top().Area; got != test.want {
				t.Errorf("a suggested place moved it to %v", got)
			}
		})
	}
}

func TestArrangedWindowsFollowTheTerminal(t *testing.T) {
	whole := func(size image.Point) image.Rectangle { return image.Rectangle{Max: size} }
	inTheMiddle := func(size image.Point) image.Rectangle {
		return image.Rectangle{Min: size.Div(10), Max: size.Sub(size.Div(10))}
	}
	resize := func(desktop *Desktop, size image.Point, place func(image.Point) image.Rectangle) {
		desktop.Resize(size)
		desktop.Place("front", place(size))
	}
	desktop := newDesktop()
	resize(desktop, image.Pt(120, 40), inTheMiddle)
	desktop.Move(image.Pt(2, 1))
	arranged := desktop.top().Area

	resize(desktop, image.Pt(60, 20), whole)
	if got := desktop.top().Area; got != whole(image.Pt(60, 20)) {
		t.Errorf("a small terminal shows it at %v, and not whole", got)
	}
	resize(desktop, image.Pt(70, 21), inTheMiddle)
	resize(desktop, image.Pt(120, 40), inTheMiddle)
	if got := desktop.top().Area; got != arranged {
		t.Errorf("came back to %v, want %v", got, arranged)
	}
	resize(desktop, image.Pt(240, 80), inTheMiddle)
	if got, want := desktop.top().Area, (image.Rectangle{Min: arranged.Min.Mul(2), Max: arranged.Max.Mul(2)}); got != want {
		t.Errorf("a larger terminal has it at %v, want %v", got, want)
	}
}

func TestKeyboardArrangesWindowsToo(t *testing.T) {
	desktop := newDesktop()
	desktop.Move(image.Pt(-5, -1))
	desktop.ResizeWindow(image.Pt(10, 2))
	if got, want := desktop.top().Area, image.Rect(15, 4, 55, 16); got != want {
		t.Errorf("area = %v, want %v", got, want)
	}
}

func TestAnimatedWindowsGrowFromTheirOrigin(t *testing.T) {
	desktop := newDesktop()
	desktop.animated = true
	desktop.Close()
	for desktop.IsMoving() {
		desktop.Step()
	}
	origin := image.Rect(5, 5, 45, 6)
	desktop.Open("front", origin)
	if got := desktop.top().motion.Current(); got != origin {
		t.Errorf("started at %v", got)
	}
	for desktop.IsMoving() {
		desktop.Draw(palette, true)
		desktop.Step()
	}
	if got := desktop.top().motion.Current(); got != desktop.top().Area {
		t.Errorf("stopped at %v", got)
	}
}

func TestWindowsThatLeaveDoNotStandStill(t *testing.T) {
	const patience = 3 // frames
	for name, leave := range map[string]func(*Desktop){"close": (*Desktop).Close, "minimize": (*Desktop).Minimize} {
		t.Run(name, func(t *testing.T) {
			desktop := newDesktop()
			desktop.animated = true
			window := desktop.top()
			leave(desktop)
			still := 0
			for desktop.IsMoving() {
				before := window.motion.Current()
				desktop.Step()
				still++
				if window.motion.Current() != before {
					still = 0
				}
			}
			if still > patience {
				t.Errorf("stood still for %d frames", still)
			}
		})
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
	layers := newDesktop().Draw(palette, true)
	if !strings.Contains(layers[1].Block.Text, "◆") || strings.Contains(layers[0].Block.Text, "◆") {
		t.Error("only the window in front should be marked")
	}
}

func TestGrowingWindowsHaveNoSignOfWhatIsCut(t *testing.T) {
	text := strings.Repeat("wide ", 12)
	desktop := New(true, &Window{ID: "one", Content: func(theme.Palette, image.Point, bool) widget.Block { return widget.Text(text) }})
	desktop.Resize(image.Pt(80, 24))
	desktop.Place("one", image.Rect(0, 0, 80, 20))
	desktop.Open("one", image.Rect(30, 10, 50, 13))
	for desktop.IsMoving() {
		if drawn := desktop.Draw(palette, true)[0]; strings.Contains(drawn.Block.Text, "…") {
			t.Fatalf("at %v:\n%s", drawn.Area, drawn.Block.Text)
		}
		desktop.Step()
	}
}
