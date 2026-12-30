package widget

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Placed is a block at its place on the screen.
type Placed struct {
	Block Block
	Area  image.Rectangle
}

// TargetAt returns the topmost target at a point of the screen.
func (p Placed) TargetAt(point image.Point) (Target, bool) {
	target, found := p.Block.TargetAt(point.Sub(p.Area.Min))
	return target.MovedBy(p.Area.Min), found
}

// Find returns the target with an identity at a point of the screen.
func (p Placed) Find(id string, point image.Point) (Target, bool) {
	target, found := p.Block.Find(id, point.Sub(p.Area.Min))
	return target.MovedBy(p.Area.Min), found
}

// Marks are private characters, which keep the place of something that is not text.
const (
	FirstMark rune = 0xF0000
	LastMark  rune = 0xFFFFD
)

// Mark is where one of them is on the screen.
type Mark struct {
	Character rune
	At        image.Point
}

// Dot is a small circle over everything else.
type Dot struct {
	At    image.Point
	Color color.Color
}

// Frame is everything that is on the screen at a moment.
type Frame struct {
	Size image.Point
	// Behind is already made of cells, because reading its text again would take longer than the frame.
	Behind *lipgloss.Canvas
	// Blocks have the last one on top.
	Blocks []Placed
	// Lit is brighter, whatever it has. Widgets do not have to know where the mouse is.
	Lit  image.Rectangle
	Dots []Dot
	// Fill returns what takes the place of a mark, or nil for a blank.
	Fill func(mark Mark) *uv.Cell
}

// Screen draws frames. It keeps what each row was made of, because from one frame to the next almost every row
// is the same, and making all of them took longer than everything else.
type Screen struct {
	cells  cells
	behind *lipgloss.Canvas
	rows   []row
}

// cells measure characters as Lip Gloss does.
type cells struct{ *uv.Buffer }

func (cells) WidthMethod() uv.WidthMethod { return ansi.GraphemeWidth }

// row is what a row was made of, and what came out of it.
type row struct {
	pieces  []piece
	light   light
	dots    []Dot
	isDrawn bool

	text  string
	marks []Mark
}

// piece is a line of a block, from one column to another.
type piece struct {
	text        string
	left, right int
}

// light is the part of a row that is lit. The edge leaves out the other half of its cells, which is what is
// around the area.
type light struct {
	left, right int
	edge        string
}

// Forget is for when the same marks mean something else.
func (s *Screen) Forget() { s.rows = nil }

// Draw returns the text of the screen, and its marks in the order of reading.
func (s *Screen) Draw(frame Frame) (text string, marks []Mark) {
	if s.rows == nil || s.cells.Bounds().Max != frame.Size {
		s.cells, s.rows = cells{uv.NewBuffer(frame.Size.X, frame.Size.Y)}, make([]row, frame.Size.Y)
	}
	lines, texts := make([][]string, len(frame.Blocks)), make([]string, len(s.rows))
	for i, placed := range frame.Blocks {
		lines[i] = strings.Split(placed.Block.Text, "\n")
	}
	for y := range s.rows {
		wanted := row{pieces: frame.piecesAt(y, lines), light: frame.lightAt(y), dots: frame.dotsAt(y)}
		if !s.rows[y].isMadeAs(wanted) || !s.hasSameBehind(frame.Behind, y) {
			s.rows[y] = s.make(wanted, y, frame)
		}
		texts[y] = s.rows[y].text
		marks = append(marks, s.rows[y].marks...)
	}
	s.behind = frame.Behind
	return strings.Join(texts, "\n"), marks
}

func (f Frame) piecesAt(y int, lines [][]string) []piece {
	pieces := make([]piece, 0, len(f.Blocks))
	for i, placed := range f.Blocks {
		if y >= placed.Area.Min.Y && y < placed.Area.Max.Y {
			pieces = append(pieces, piece{lineAt(lines[i], y-placed.Area.Min.Y), placed.Area.Min.X, placed.Area.Max.X})
		}
	}
	return pieces
}

func (f Frame) lightAt(y int) light {
	area := f.Lit.Intersect(image.Rectangle{Max: f.Size})
	if y < area.Min.Y || y >= area.Max.Y {
		return light{}
	}
	edges := map[int]string{area.Min.Y: "▄", area.Max.Y - 1: "▀"}
	return light{area.Min.X, area.Max.X, edges[y]}
}

func (f Frame) dotsAt(y int) []Dot {
	var dots []Dot
	for _, dot := range f.Dots {
		if dot.At.Y == y && dot.At.X >= 0 && dot.At.X < f.Size.X {
			dots = append(dots, dot)
		}
	}
	return dots
}

func (r row) isMadeAs(wanted row) bool {
	return r.isDrawn && r.light == wanted.light && slices.Equal(r.pieces, wanted.pieces) && slices.Equal(r.dots, wanted.dots)
}

func (s *Screen) hasSameBehind(behind *lipgloss.Canvas, y int) bool {
	if behind == s.behind {
		return true
	}
	if behind == nil || s.behind == nil {
		return false
	}
	for x := range s.cells.Width() {
		before, after := s.behind.CellAt(x, y), behind.CellAt(x, y)
		if before == nil || after == nil || *before != *after {
			return false
		}
	}
	return true
}

func (s *Screen) make(wanted row, y int, frame Frame) row {
	for x := range s.cells.Width() {
		s.cells.SetCell(x, y, cellOf(frame.Behind, x, y))
	}
	for _, one := range wanted.pieces {
		uv.NewStyledString(one.text).Draw(s.cells, image.Rect(one.left, y, one.right, y+1))
	}
	for x := wanted.light.left; x < wanted.light.right; x++ {
		lightCell(s.cells.CellAt(x, y), wanted.light.edge)
	}
	for _, dot := range wanted.dots {
		cell := s.cells.CellAt(dot.At.X, y)
		cell.Content, cell.Style.Fg = "●", dot.Color
	}
	wanted.marks = s.fill(y, frame.Fill)
	wanted.text, wanted.isDrawn = uv.TrimSpace(s.cells.Line(y).Render()), true
	return wanted
}

func cellOf(canvas *lipgloss.Canvas, x, y int) *uv.Cell {
	if canvas == nil {
		return nil
	}
	return canvas.CellAt(x, y)
}

// fill takes the marks out of a row.
func (s *Screen) fill(y int, fill func(mark Mark) *uv.Cell) []Mark {
	var marks []Mark
	for x := range s.cells.Width() {
		cell := s.cells.CellAt(x, y)
		character, isMark := markIn(cell)
		if !isMark {
			continue
		}
		mark := Mark{character, image.Pt(x, y)}
		marks = append(marks, mark)
		cell.Content = " "
		if inside := fill(mark); inside != nil {
			s.cells.SetCell(x, y, inside)
		}
	}
	return marks
}

func markIn(cell *uv.Cell) (character rune, isMark bool) {
	if len(cell.Content) != utf8.UTFMax {
		return 0, false
	}
	character, _ = utf8.DecodeRuneInString(cell.Content)
	return character, isPrivate(character)
}

func isPrivate(character rune) bool { return character >= FirstMark && character <= LastMark }

// lightCell leaves out the other half of an edge, which is what is around the area.
func lightCell(cell *uv.Cell, edge string) {
	if cell == nil {
		return
	}
	if cell.Content != edge {
		cell.Style.Bg = brighter(cell.Style.Bg)
	}
	if isBlock(cell.Content) {
		cell.Style.Fg = brighter(cell.Style.Fg)
	}
}

// isBlock tells whether a cell is a drawing, whose two colors are both its surface.
func isBlock(content string) bool { return content >= "▀" && content <= "▟" }

// brighter keeps the colors of a terminal with few of them, which it cannot mix.
func brighter(original color.Color) color.Color {
	mixed, isMixable := original.(color.RGBA)
	if !isMixable {
		return original
	}
	const share = 7
	mix := func(channel uint8) uint8 { return channel + (255-channel)/share }
	return color.RGBA{R: mix(mixed.R), G: mix(mixed.G), B: mix(mixed.B), A: mixed.A}
}
