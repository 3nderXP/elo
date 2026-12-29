package widget

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/tui/theme"
)

var palette = theme.Overworld.Palette

func plain(block Block) string { return ansi.Strip(block.Text) }

func requireSize(t *testing.T, block Block, want image.Point) {
	t.Helper()
	lines := strings.Split(plain(block), "\n")
	if len(lines) != want.Y {
		t.Errorf("height = %d, want %d", len(lines), want.Y)
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got != want.X {
			t.Errorf("line %d is %d wide, want %d: %q", i, got, want.X, line)
		}
	}
}

func TestWindowKeepsItsSize(t *testing.T) {
	tests := map[string]string{
		"short content":   "one",
		"long content":    strings.Repeat("wide ", 40) + strings.Repeat("\ntall", 40),
		"wide letters":    "日本語のテキスト",
		"accents":         "instâncias não gerenciadas",
		"without content": "",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			window := Window{Title: "a title that does not fit in here", Size: image.Pt(30, 10)}
			requireSize(t, window.Draw(palette, Text(content)), window.Size)
		})
	}
}

// Every corner is the same block, with the light from the same side, also in a small window.
func TestFooterMakesTheFourCornersEqual(t *testing.T) {
	const cornerWidth = 4
	for _, height := range []int{8, 14, 40} {
		size := image.Pt(40, height)
		window := Window{Title: "elo", Size: size, Controls: OnlyClose, Footer: func(int) string { return "enter opens" }}
		block := window.Draw(palette, Text("content"))
		requireSize(t, block, size)
		canvas := lipgloss.NewCanvas(size.X, size.Y)
		canvas.Compose(lipgloss.NewLayer(block.Text))
		for _, corner := range []image.Point{{size.X - cornerWidth, 0}, {0, size.Y - cornerHeight}, {size.X - cornerWidth, size.Y - cornerHeight}} {
			for i := range cornerWidth * cornerHeight {
				x, y := i%cornerWidth, i/cornerWidth
				upper, lower := halvesAt(canvas, x, y)
				otherUpper, otherLower := halvesAt(canvas, corner.X+x, corner.Y+y)
				if upper != otherUpper || lower != otherLower {
					t.Errorf("height %d: the corner at %v is not equal to the first one at %d,%d", height, corner, x, y)
				}
			}
		}
	}
}

// halvesAt has the colors of the two halves of a cell.
func halvesAt(canvas *lipgloss.Canvas, x, y int) (upper, lower color.Color) {
	cell := canvas.CellAt(x, y)
	front, behind := cell.Style.Fg, cell.Style.Bg
	switch cell.Content {
	case "▀":
		return front, behind
	case "▄":
		return behind, front
	case "█":
		return front, front
	}
	return behind, behind
}

func TestWindowControlsAreOnTheRight(t *testing.T) {
	window := Window{Title: "elo", Size: image.Pt(30, 6)}.Draw(palette, Text(""))
	bar := strings.Split(plain(window), "\n")[1]
	if !strings.HasSuffix(bar, " -  +  x  ▀▀▀▀") {
		t.Errorf("title bar = %q", bar)
	}
	for x, want := range map[int]string{6: TitleBar, 17: MinimizeButton, 20: MaximizeButton, 23: CloseButton} {
		if target, _ := window.TargetAt(image.Pt(x, 1)); target.ID != want {
			t.Errorf("target at %d = %q, want %q", x, target.ID, want)
		}
	}
}

func TestTargetsFollowTheirContentIntoTheWindow(t *testing.T) {
	button := Button{ID: "ok", Label: "OK"}.Draw(palette)
	window := Window{Size: image.Pt(30, 8)}.Draw(palette, Stack(Text("title"), Centered(26, button)))
	lines := strings.Split(plain(window), "\n")
	for y, line := range lines {
		before, _, ok := strings.Cut(line, "OK")
		if !ok {
			continue
		}
		column := lipgloss.Width(before)
		if target, _ := window.TargetAt(image.Pt(column, y)); target.ID != "ok" {
			t.Errorf("clicking the label hit %q", target.ID)
		}
		return
	}
	t.Error("the button was not drawn")
}

func TestCornersAreNeverCut(t *testing.T) {
	low := frame{palette: palette, focused: true, width: 40, height: 10}.bottom()
	corner := frame{palette: palette, focused: true}.corner(lowCarving[0], lowCarving[1])
	if !strings.HasPrefix(low.Text, corner) || !strings.HasSuffix(low.Text, corner) {
		t.Error("a frame with one row below does not have whole corners")
	}
}

func TestNoticesAndDialogsFillTheirWidth(t *testing.T) {
	for width := 20; width < 50; width += 7 {
		notice := Toast{Heading: "Done!", Message: "Your choices were saved."}.Draw(palette, width)
		requireSize(t, notice, image.Pt(width, lipgloss.Height(notice.Text)))
		dialog := Dialog{Title: "elo", Message: "Continue?"}.Draw(palette, image.Pt(width, 20))
		requireSize(t, dialog, image.Pt(width, lipgloss.Height(dialog.Text)))
	}
}

func TestNoticesHaveTheSameMarginOnEverySide(t *testing.T) {
	const width = 30
	lines := strings.Split(plain(Toast{Heading: "Done!", Message: strings.Repeat("x", 100)}.Draw(palette, width)), "\n")
	last := len(lines) - 1
	for _, y := range []int{1, last - 1} {
		if strings.Trim(lines[y], "▐▌ ") != "" {
			t.Errorf("row %d is not a margin: %q", y, lines[y])
		}
	}
	text := strings.Trim(lines[3], "▐▌")
	left := len(text) - len(strings.TrimLeft(text, " "))
	if right := len(text) - len(strings.TrimRight(text, " ")); left != 2 || right != left {
		t.Errorf("margins are %d and %d: %q", left, right, text)
	}
}

func TestFocusIsVisibleWithoutColors(t *testing.T) {
	idle := plain(Button{Label: "Play"}.Draw(palette))
	focused := plain(Button{Label: "Play", Focused: true}.Draw(palette))
	if idle == focused {
		t.Error("a focused button looks the same without colors")
	}
	if lipgloss.Width(idle) != lipgloss.Width(focused) {
		t.Error("a button changes its width with the focus")
	}
	if plain(Window{Size: image.Pt(20, 5)}.Draw(palette, Text(""))) == plain(Window{Size: image.Pt(20, 5), Focused: true}.Draw(palette, Text(""))) {
		t.Error("a focused window looks the same without colors")
	}
}

func TestListScrollsToTheCursor(t *testing.T) {
	list := List{ID: "list", Cursor: &Cursor{}}
	for i := range 20 {
		list.Items = append(list.Items, Item{Title: fmt.Sprintf("item %02d", i)})
	}
	size := image.Pt(20, 5)
	tests := []struct {
		position int
		want     string
	}{{0, "item 00"}, {4, "item 04"}, {12, "item 12"}, {99, "item 19"}, {3, "item 03"}, {-5, "item 00"}}
	for _, test := range tests {
		list.Cursor.MoveTo(test.position, len(list.Items))
		block := list.Draw(palette, size, true)
		requireSize(t, block, size)
		if !strings.Contains(plain(block), "▸ "+test.want) {
			t.Errorf("moving to %d does not show %q selected:\n%s", test.position, test.want, plain(block))
		}
	}
}

func TestRowTargetsKnowTheirIndex(t *testing.T) {
	list := List{ID: "list", Items: make([]Item, 20), Cursor: &Cursor{}}
	list.Cursor.MoveTo(12, 20)
	target, _ := list.Draw(palette, image.Pt(20, 5), true).TargetAt(image.Pt(2, 0))
	if target.ID != "list" || target.Index != 8 {
		t.Errorf("got %+v, want row 8 of list", target)
	}
}

func TestEmptyListAndTable(t *testing.T) {
	var cursor Cursor
	cursor.MoveBy(1, 0)
	if cursor.Position() != 0 {
		t.Errorf("position = %d, want 0", cursor.Position())
	}
	List{Cursor: &cursor}.Draw(palette, image.Pt(20, 5), true)
	Table{Columns: []string{"NAME"}, Cursor: &cursor}.Draw(palette, image.Pt(20, 5), true)
}

func TestTableAlignsColumns(t *testing.T) {
	table := Table{Cursor: &Cursor{}, Columns: []string{"NAME", "VERSÃO"}, Rows: [][]string{{"alpha", "1.21"}, {"instância", "1.20"}}}
	want := "  NAME       VERSÃO     \n────────────────────────\n▸ alpha      1.21       \n  instância  1.20       "
	if got := plain(table.Draw(palette, image.Pt(24, 4), true)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestProgress(t *testing.T) {
	tests := map[string]struct {
		progress Progress
		filled   int
		percent  string
	}{
		"empty":         {Progress{Done: 0, Total: 10}, 0, "  0%"},
		"half":          {Progress{Done: 5, Total: 10}, 10, " 50%"},
		"complete":      {Progress{Done: 10, Total: 10}, 20, "100%"},
		"beyond":        {Progress{Done: 11, Total: 10}, 20, "100%"},
		"unknown total": {Progress{Done: 3}, 0, "  0%"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := plain(test.progress.Draw(palette, 20))
			if strings.Count(got, "█") != test.filled || !strings.Contains(got, test.percent) {
				t.Errorf("got:\n%s", got)
			}
		})
	}
}

func TestDialogAlignsListsToTheLeft(t *testing.T) {
	message := "Continue?\n\nContents:\n  mods   1 file\n  saves  2 files"
	for _, line := range (Dialog{Message: message}).lines(40)[2:] {
		if !strings.HasPrefix(line, " Contents:") && !strings.HasPrefix(line, "   ") {
			t.Errorf("%q is not aligned", line)
		}
	}
	if line := (Dialog{Message: "Continue?"}).lines(40)[0]; !strings.HasPrefix(line, "     ") {
		t.Errorf("%q is not centered", line)
	}
}

func TestTableDropsColumnsThatDoNotFit(t *testing.T) {
	table := Table{Cursor: &Cursor{}, Columns: []string{"NAME", "VERSION", "STATE"}, Rows: [][]string{{"sodium-extra", "0.8.15-fabric", "managed"}}}
	wide := plain(table.Draw(palette, image.Pt(60, 4), true))
	narrow := plain(table.Draw(palette, image.Pt(30, 4), true))
	if !strings.Contains(wide, "managed") {
		t.Errorf("a column is missing:\n%s", wide)
	}
	if strings.Contains(narrow, "STATE") || !strings.Contains(narrow, "0.8.15-") {
		t.Errorf("the last column should give its space:\n%s", narrow)
	}
}

// The frame goes around each control, so the area that answers has no row that looks like the frame.
func TestControlsAreAsLargeAsTheyLook(t *testing.T) {
	faces := map[string]color.Color{
		MinimizeButton: palette.Controls.Minimize, MaximizeButton: palette.Controls.Maximize, CloseButton: palette.Controls.Close,
	}
	for _, window := range []Window{
		{Title: "elo", Size: image.Pt(100, 12)}, {Title: "elo", Size: image.Pt(40, 12)}, {Title: "elo", Size: image.Pt(100, 12), IsTall: true},
		{Title: "elo", Size: image.Pt(40, 12), IsTall: true, Material: Wood}, {Title: "elo", Size: image.Pt(100, 12), IsTall: true, Header: Text("tabs")},
	} {
		block := window.Draw(palette, Text("content"))
		requireSize(t, block, window.Size)
		canvas := lipgloss.NewCanvas(window.Size.X, window.Size.Y)
		canvas.Compose(lipgloss.NewLayer(block.Text))
		for id, face := range faces {
			at := slices.IndexFunc(block.Targets, func(target Target) bool { return target.ID == id })
			area := block.Targets[at].Area
			for y := area.Min.Y; y < area.Max.Y; y++ {
				for x := area.Min.X; x < area.Max.X; x++ {
					if style := canvas.CellAt(x, y).Style; style.Bg != face && style.Fg != face {
						t.Errorf("%s of %+v answers at %d,%d, where it is not drawn", id, window, x, y)
					}
				}
			}
			if window.IsTall && area.Dy() != frameTop+1 {
				t.Errorf("%s has %d rows in a tall bar", id, area.Dy())
			}
		}
	}
}

func TestHeaderIsPartOfTheTitleBar(t *testing.T) {
	header := Block{Text: "one two\n       ", Targets: []Target{{ID: "one", Area: image.Rect(0, 0, 3, 2)}}}
	window := Window{Title: "elo", Size: image.Pt(60, 14), IsTall: true, Header: header}
	block := window.Draw(palette, Text("content"))
	requireSize(t, block, window.Size)
	lines := strings.Split(plain(block), "\n")
	if !strings.Contains(lines[frameTop+1], "one two") || !strings.Contains(lines[frameTop+3], "content") {
		t.Errorf("the header is not between the title and the content:\n%s", plain(block))
	}
	if target, found := block.TargetAt(image.Pt(frameWidth, frameTop+2)); !found || target.ID != "one" {
		t.Errorf("the header has %v", target)
	}
	if got := window.ContentSize().Y; got != 14-frameTop-1-2-bottomOf(14) {
		t.Errorf("the content has %d rows", got)
	}
}

// The half of a cell that is around a button belongs to what is behind it.
func TestLightStaysInsideOfTheShape(t *testing.T) {
	behind, face := color.RGBA{10, 10, 10, 255}, color.RGBA{100, 100, 100, 255}
	style := lipgloss.NewStyle().Foreground(face).Background(behind)
	block := Text(style.Render("▄▄") + "\n" + lipgloss.NewStyle().Background(face).Render("  ") + "\n" + style.Render("▀▀"))
	size := image.Pt(2, 3)
	canvas := Arrange(size, nil, image.Rectangle{Max: size}, Placed{block, image.Rectangle{Max: size}})
	for _, y := range []int{0, 2} {
		if cell := canvas.CellAt(0, y); cell.Style.Bg != behind || cell.Style.Fg != brighter(face) {
			t.Errorf("row %d has %v over %v", y, cell.Style.Fg, cell.Style.Bg)
		}
	}
	if got := canvas.CellAt(0, 1).Style.Bg; got != brighter(face) {
		t.Errorf("the middle has %v", got)
	}
}
