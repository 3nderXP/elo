package widget

import (
	"image"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func landOf(size image.Point, text string) *lipgloss.Canvas {
	canvas := lipgloss.NewCanvas(size.X, size.Y)
	uv.NewStyledString(text).Draw(canvas, canvas.Bounds())
	return canvas
}

func blankFor(Mark) *uv.Cell { return nil }

// TestScreenShowsWhatIsNew goes through frames that keep most of the one before.
func TestScreenShowsWhatIsNew(t *testing.T) {
	size := image.Pt(12, 4)
	at := func(x, y int, text string) Placed {
		return Placed{Text(text), image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+4, y+2)}}
	}
	land, sameLand, otherLand := landOf(size, "~~~~\n~~~~\n~~~~"), landOf(size, "~~~~\n~~~~\n~~~~"), landOf(size, "~~~~\n≈~~~\n~~~~")
	red, blue := lipgloss.Color("#ff0000"), lipgloss.Color("#0000ff")
	frames := map[string]Frame{
		"land":           {Behind: land},
		"same land":      {Behind: sameLand},
		"other land":     {Behind: otherLand},
		"no land":        {},
		"block":          {Behind: land, Blocks: []Placed{at(1, 1, "one\ntwo")}},
		"other text":     {Behind: land, Blocks: []Placed{at(1, 1, "one\nsix")}},
		"moved":          {Behind: land, Blocks: []Placed{at(2, 1, "one\ntwo")}},
		"short":          {Behind: land, Blocks: []Placed{at(1, 1, "one")}},
		"below another":  {Behind: land, Blocks: []Placed{at(1, 1, "one\ntwo"), at(3, 2, "top")}},
		"lit":            {Behind: land, Blocks: []Placed{at(1, 1, "▄▄▄\n▀▀▀")}, Lit: image.Rect(1, 1, 3, 3)},
		"dot":            {Behind: land, Dots: []Dot{{image.Pt(3, 2), red}}},
		"dot in blue":    {Behind: land, Dots: []Dot{{image.Pt(3, 2), blue}}},
		"dot outside":    {Behind: land, Dots: []Dot{{image.Pt(3, 9), blue}, {image.Pt(-1, 2), blue}}},
		"smaller":        {Behind: land, Size: image.Pt(6, 2)},
		"mark":           {Behind: land, Blocks: []Placed{at(1, 1, "a"+string(FirstMark))}},
		"mark elsewhere": {Behind: land, Blocks: []Placed{at(1, 2, "a"+string(FirstMark))}},
	}
	var screen Screen
	for before, first := range frames {
		for after, second := range frames {
			for _, frame := range []*Frame{&first, &second} {
				frame.Fill = blankFor
				if frame.Size == (image.Point{}) {
					frame.Size = size
				}
			}
			screen.Draw(first)
			got, gotMarks := screen.Draw(second)
			want, wantMarks := new(Screen).Draw(second)
			if got != want || len(gotMarks) != len(wantMarks) {
				t.Errorf("%s after %s is\n%s\nwant\n%s", after, before, got, want)
			}
		}
	}
}

func TestScreenMakesOnlyTheRowsThatChanged(t *testing.T) {
	size := image.Pt(8, 5)
	rows := strings.Split(strings.Repeat(string(FirstMark)+"\n", size.Y-1)+string(FirstMark), "\n")
	made := 0
	draw := func(screen *Screen) {
		made = 0
		screen.Draw(Frame{
			Size: size, Blocks: []Placed{{Text(strings.Join(rows, "\n")), image.Rectangle{Max: size}}},
			Fill: func(Mark) *uv.Cell { made++; return nil },
		})
	}
	var screen Screen
	draw(&screen)
	if made != size.Y {
		t.Errorf("the first frame made %d rows", made)
	}
	rows[2] += "x"
	if draw(&screen); made != 1 {
		t.Errorf("one row changed, and %d were made", made)
	}
	screen.Forget()
	if draw(&screen); made != size.Y {
		t.Errorf("after forgetting, %d rows were made", made)
	}
}
