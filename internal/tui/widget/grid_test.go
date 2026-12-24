package widget

import (
	"image"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func gridOf(tiles int) (Grid, image.Point) {
	picture := image.Pt(12, 6)
	blank := strings.TrimSuffix(strings.Repeat(strings.Repeat(" ", picture.X)+"\n", picture.Y), "\n")
	items := make([]Tile, tiles)
	for i := range items {
		items[i] = Tile{Title: string(rune('a' + i)), Picture: func() string { return blank }}
	}
	return Grid{ID: "grid", Items: items, Picture: picture, Cursor: &Cursor{}}, image.Pt(60, 20)
}

func TestGridMovesByRowsAndColumns(t *testing.T) {
	grid, size := gridOf(8) // rows of 3, and 2 of them fit
	grid.Draw(palette, size, true)
	for _, test := range []struct{ rows, want int }{{1, 3}, {1, 6}, {1, 6}, {-2, 0}} {
		grid.Cursor.MoveRows(test.rows, len(grid.Items))
		if got := grid.Cursor.Position(); got != test.want {
			t.Errorf("%+d rows: at %d, want %d", test.rows, got, test.want)
		}
	}
	grid.Cursor.MoveTo(5, len(grid.Items))
	grid.Cursor.MoveRows(1, len(grid.Items))
	if got := grid.Cursor.Position(); got != 7 {
		t.Errorf("the last row is shorter, and the cursor is at %d", got)
	}
}

func TestGridShowsTheCursorAndItsTargets(t *testing.T) {
	grid, size := gridOf(8)
	grid.Cursor.MoveTo(7, len(grid.Items))
	block := grid.Draw(palette, size, true)
	if !strings.Contains(block.Text, "▸ h") || lipgloss.Width(block.Text) > size.X || lipgloss.Height(block.Text) > size.Y {
		t.Errorf("drew %dx%d:\n%s", lipgloss.Width(block.Text), lipgloss.Height(block.Text), block.Text)
	}
	target, found := block.TargetAt(image.Pt(20, 12))
	if !found || target.ID != "grid" || target.Index != 7 {
		t.Errorf("the second tile of the second row is %+v", target)
	}
}

func TestTabsShortenWhereTheyDoNotFit(t *testing.T) {
	tabs := Tabs{Chosen: 1, Items: []TabItem{{"x", "First page"}, {"y", "Second page"}, {"z", "Third page"}}}
	for width, wants := range map[int]bool{60: true, 30: false} {
		text := tabs.Draw(palette, width, true).Text
		if strings.Contains(text, "Third page") != wants || !strings.Contains(text, "Second page") || lipgloss.Width(text) > width {
			t.Errorf("width %d:\n%s", width, text)
		}
	}
}
