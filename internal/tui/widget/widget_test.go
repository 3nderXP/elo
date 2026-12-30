package widget

import (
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
	button := Block{Text: "OK", Targets: []Target{{ID: "ok", Area: image.Rect(0, 0, 2, 1)}}}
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

func TestNoticesFillTheirWidth(t *testing.T) {
	for width := 20; width < 50; width += 7 {
		notice := Toast{Heading: "Done!", Message: "Your choices were saved."}.Draw(palette, width)
		requireSize(t, notice, image.Pt(width, lipgloss.Height(notice.Text)))
	}
}

func TestFocusOfAWindowIsVisibleWithoutColors(t *testing.T) {
	window := Window{Title: "elo", Size: image.Pt(20, 5)}
	idle := plain(window.Draw(palette, Text("")))
	window.Focused = true
	if plain(window.Draw(palette, Text(""))) == idle {
		t.Error("a focused window looks the same")
	}
}

func TestViewFollowsTheCursor(t *testing.T) {
	const total, visible = 20, 5
	var cursor Cursor
	for _, test := range []struct{ to, position, first int }{{0, 0, 0}, {4, 4, 0}, {12, 12, 8}, {99, 19, 15}, {3, 3, 3}, {-5, 0, 0}} {
		cursor.MoveTo(test.to, total)
		first, end := cursor.Show(total, visible, 1)
		if cursor.Position() != test.position || first != test.first || end != first+visible {
			t.Errorf("moving to %d chose %d and shows %d to %d", test.to, cursor.Position(), first, end)
		}
	}
}

func TestCursorOfNothing(t *testing.T) {
	var cursor Cursor
	cursor.MoveBy(1, 0)
	if first, end := cursor.Show(0, 5, 1); cursor.Position() != 0 || first != 0 || end != 0 {
		t.Errorf("chose %d and shows %d to %d", cursor.Position(), first, end)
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
	var screen Screen
	screen.Draw(Frame{Size: size, Lit: image.Rectangle{Max: size}, Blocks: []Placed{{block, image.Rectangle{Max: size}}}})
	canvas := screen.cells
	for _, y := range []int{0, 2} {
		if cell := canvas.CellAt(0, y); cell.Style.Bg != behind || cell.Style.Fg != brighter(face) {
			t.Errorf("row %d has %v over %v", y, cell.Style.Fg, cell.Style.Bg)
		}
	}
	if got := canvas.CellAt(0, 1).Style.Bg; got != brighter(face) {
		t.Errorf("the middle has %v", got)
	}
}
