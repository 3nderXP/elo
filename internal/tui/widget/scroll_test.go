package widget

import (
	"image"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func longList() (Tree, image.Point) {
	return Tree{ID: "list", Branches: make([]Branch, 40), Cursor: &Cursor{}}, image.Pt(20, 10)
}

func barOf(t *testing.T, block Block) Target {
	t.Helper()
	target, found := block.TargetAt(image.Pt(19, 0))
	if !found || target.ID != ScrollBar {
		t.Fatalf("the bar is %+v", target)
	}
	return target
}

func TestScrollBarFollowsTheMouse(t *testing.T) {
	list, size := longList()
	bar := barOf(t, list.Draw(palette, size, true))
	drag, grabbed := bar.Grab(image.Pt(19, 1))
	if !grabbed || list.Cursor.first != 0 {
		t.Fatalf("grabbing the thumb moved the view to %d", list.Cursor.first)
	}
	for _, test := range []struct{ line, first int }{{9, 30}, {50, 30}, {5, 15}, {-7, 0}} {
		drag.To(image.Pt(3, test.line))
		if list.Cursor.first != test.first {
			t.Errorf("at line %d the first row is %d, want %d", test.line, list.Cursor.first, test.first)
		}
	}
	if list.Cursor.Position() != 0 {
		t.Error("dragging changed the selection")
	}
}

func TestClickBesideTheThumbJumps(t *testing.T) {
	list, size := longList()
	bar := barOf(t, list.Draw(palette, size, true))
	bar.Grab(image.Pt(19, 9))
	if list.Cursor.first != 30 {
		t.Errorf("the first row is %d", list.Cursor.first)
	}
}

func TestViewStaysWhereTheMouseLeftIt(t *testing.T) {
	list, size := longList()
	list.Draw(palette, size, true)
	list.Cursor.Turn(5)
	list.Draw(palette, size, true)
	if list.Cursor.first != 10 || list.Cursor.Position() != 0 {
		t.Errorf("the view is at %d and the selection at %d", list.Cursor.first, list.Cursor.Position())
	}
	list.Cursor.MoveBy(1, 40)
	list.Draw(palette, size, true)
	if list.Cursor.first != 1 {
		t.Errorf("a key did not bring the selection into view: %d", list.Cursor.first)
	}
}

func TestLightKeepsWhatIsOutside(t *testing.T) {
	const face = "OK "
	size := image.Pt(8, 3)
	area := image.Rectangle{Max: size}
	button := Text(strings.Repeat(lipgloss.NewStyle().Background(palette.Stone).Render(face)+"\n", size.Y))
	var screen Screen
	draw := func(lit image.Rectangle) string {
		text, _ := screen.Draw(Frame{Size: size, Lit: lit, Blocks: []Placed{{Block: button, Area: area}}})
		return text
	}
	dark := draw(image.Rectangle{})
	if draw(area) == dark {
		t.Error("nothing got brighter")
	}
	if draw(image.Rect(20, 20, 30, 30)) != dark {
		t.Error("an area outside of the screen changed it")
	}
}
