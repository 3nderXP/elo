package tui

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

// list is a sequence that keeps the chosen item. Only a drawing knows how many items there are
// and how many fit in a row.
type list struct {
	cursor  widget.Cursor
	total   int
	columns int
	height  int // of its area, also where there are few rows
	// tree is not nil for the relations, where the headings cannot be chosen.
	tree *widget.Tree
}

func (l *list) chosen() int { return l.cursor.Position() }

func (l *list) choose(index int) { l.cursor.MoveTo(index, max(l.total, index+1)) }

func (s *board) list(id string) *list {
	if s.lists[id] == nil {
		s.lists[id] = &list{columns: 1}
	}
	return s.lists[id]
}

func (s *board) isList(id string) bool { return s.lists[id] != nil }

// show tells the list what a drawing learned, and returns its visible rows.
func (l *list) show(total, visible, columns int) (first, end int) {
	l.total, l.columns = total, max(1, columns)
	return l.cursor.Show(total, max(1, visible), l.columns)
}

// scrolled puts the bar at the right margin, where it takes no space from the rows.
func (s *board) scrolled(b brush, l *list, rows widget.Block, size image.Point, visible int) widget.Block {
	l.height = size.Y
	rows.Text = paint(rows.Text, size, b.Text, b.well)
	for i := range rows.Targets {
		rows.Targets[i].Area = rows.Targets[i].Area.Intersect(image.Rectangle{Max: size})
	}
	area := widget.Target{ID: widget.ScrollArea, Area: image.Rectangle{Max: size}, Scroll: &l.cursor.Scroll}
	rows.Targets = append([]widget.Target{area}, rows.Targets...)
	if total := (l.total + l.columns - 1) / l.columns; total <= visible {
		return rows
	}
	return widget.Row(0, rows, l.cursor.Bar(b.Palette, size.Y))
}

type rowDrawing func(index, width int, isChosen bool) []string

// rows draws a list where the chosen item is a card. Between two items there is a row, and the card
// takes the half of it that is on its side, so nothing moves when another one is chosen.
func (s *board) rows(b brush, id string, size image.Point, total, height int, draw rowDrawing) widget.Block {
	l := s.list(id)
	fitting := max(1, (size.Y-1)/(height+1))
	first, end := l.show(total, fitting, 1)
	width := size.X
	isAt := func(index int) bool { return index == l.chosen() && index >= first && index < end }

	var lines []string
	var block widget.Block
	for i := first; i < end; i++ {
		lines = append(lines, s.separator(b, id, width, isAt(i-1), isAt(i)))
		area := image.Rect(0, len(lines), width, len(lines)+height)
		block.Targets = append(block.Targets, widget.Target{ID: id, Index: i, Area: area})
		lines = append(lines, s.item(b, id, i, width, height, isAt(i), draw)...)
	}
	if end > first {
		lines = append(lines, s.separator(b, id, width, isAt(end-1), false))
	}
	block.Text = strings.Join(lines, "\n")
	return s.scrolled(b, l, block, size, fitting)
}

const markerWidth = 1

func (s *board) separator(b brush, id string, width int, isBelowCard, isAboveCard bool) string {
	half := map[bool]string{true: "▀", false: "▄"}[isBelowCard]
	if !isBelowCard && !isAboveCard {
		return strings.Repeat(" ", width)
	}
	return b.edge(half, markerWidth, s.markerColor(b, id), b.well) + b.edge(half, width-markerWidth, b.lifted, b.well)
}

func (s *board) markerColor(b brush, id string) color.Color {
	if b.focus.id == id {
		return b.Selection
	}
	return b.StoneLit
}

func (s *board) item(b brush, id string, index, width, height int, isChosen bool, draw rowDrawing) []string {
	const right = 1
	content := draw(index, width-markerWidth-1-right, isChosen)
	for len(content) < height {
		content = append(content, "")
	}
	if !isChosen {
		for i := range content {
			content[i] = "  " + content[i]
		}
		return strings.Split(paint(strings.Join(content, "\n"), image.Pt(width, height), b.Text, b.well), "\n")
	}
	marker := lipgloss.NewStyle().Foreground(b.Ink).Background(s.markerColor(b, id)).Bold(true)
	drawn := strings.Split(paint(" "+strings.Join(content, "\n "), image.Pt(width-markerWidth, height), b.Text, b.lifted), "\n")
	for i := range drawn {
		symbol := " "
		if i == 0 {
			symbol = "▸"
		}
		drawn[i] = marker.Render(symbol) + drawn[i]
	}
	return drawn
}

// orderFor leaves out the direction where it does not fit.
func (b brush) orderFor(order string, space int) string {
	const around = 4
	if name, _, hasDetail := strings.Cut(order, ":"); hasDetail && widget.WidthOf(order)+around > space {
		return name
	}
	return order
}

// titled only tells how the well is sorted, where a button changes it.
func (b brush) titled(title, order string, width int) widget.Block {
	title = b.heading(title)
	return widget.Text(between(title, b.quiet(b.orderFor(order, width-widget.WidthOf(title))), width))
}

// beside puts the lines of an item at the right of its icon. Where there are only two rows, the
// last one goes to the end of the first.
func beside(icon widget.Block, width, height int, name, detail, state string) []string {
	space := width - sizeOf(icon).X - gutter
	if icon.Text == "" {
		space = width
	}
	lines := []string{fit(name, space), fit(detail, space), fit(state, space)}
	if height < len(lines) {
		lines = []string{between(name, state, space), fit(detail, space)}
	}
	if icon.Text == "" {
		return lines
	}
	return strings.Split(widget.Row(gutter, icon, widget.Text(strings.Join(lines, "\n"))).Text, "\n")
}
