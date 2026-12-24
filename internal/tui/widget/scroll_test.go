package widget

import (
	"image"
	"strings"
	"testing"
)

func longList() (List, image.Point) {
	return List{ID: "list", Items: make([]Item, 40), Cursor: &Cursor{}}, image.Pt(20, 10)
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

func TestLongMessageScrolls(t *testing.T) {
	var scroll Scroll
	dialog := Dialog{Message: strings.Repeat("line\n", 40) + "end", Buttons: []Button{{ID: "ok", Label: "OK"}}, Scroll: &scroll}
	size := image.Pt(40, 20)
	dialog.Draw(palette, size)
	scroll.By(100)
	if block := dialog.Draw(palette, size); !strings.Contains(plain(block), "end") {
		t.Errorf("the end is not visible:\n%s", plain(block))
	}
}

func TestLightKeepsWhatIsOutside(t *testing.T) {
	block := Button{Label: "OK"}.Draw(palette)
	area := image.Rect(0, 0, 8, 3)
	dark := Compose(image.Pt(8, 3), nil, image.Rectangle{}, Placed{Block: block, Area: area})
	if lit := Compose(image.Pt(8, 3), nil, area, Placed{Block: block, Area: area}); lit == dark {
		t.Error("nothing got brighter")
	}
	if other := Compose(image.Pt(8, 3), nil, image.Rect(20, 20, 30, 30), Placed{Block: block, Area: area}); other != dark {
		t.Error("an area outside of the screen changed it")
	}
}
