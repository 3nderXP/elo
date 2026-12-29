package concept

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

func (c *Concept) list(id string) *list {
	if c.lists[id] == nil {
		c.lists[id] = &list{columns: 1}
	}
	return c.lists[id]
}

func (c *Concept) isList(id string) bool { return c.lists[id] != nil }

// show tells the list what a drawing learned, and returns its visible rows.
func (l *list) show(total, visible, columns int) (first, end int) {
	l.total, l.columns = total, max(1, columns)
	return l.cursor.Show(total, max(1, visible), l.columns)
}

// scrolled puts the bar at the right margin, where it takes no space from the rows.
func (c *Concept) scrolled(b brush, l *list, rows widget.Block, size image.Point, visible int) widget.Block {
	l.height = size.Y
	rows.Text = paint(rows.Text, size, b.Text, b.well)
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
func (c *Concept) rows(b brush, id string, size image.Point, total, height int, draw rowDrawing) widget.Block {
	l := c.list(id)
	fitting := max(1, (size.Y-1)/(height+1))
	first, end := l.show(total, fitting, 1)
	width := size.X
	isAt := func(index int) bool { return index == l.chosen() && index >= first && index < end }

	var lines []string
	var block widget.Block
	for i := first; i < end; i++ {
		lines = append(lines, c.separator(b, id, width, isAt(i-1), isAt(i)))
		area := image.Rect(0, len(lines), width, len(lines)+height)
		block.Targets = append(block.Targets, widget.Target{ID: id, Index: i, Area: area})
		lines = append(lines, c.item(b, id, i, width, height, isAt(i), draw)...)
	}
	if end > first {
		lines = append(lines, c.separator(b, id, width, isAt(end-1), false))
	}
	block.Text = strings.Join(lines, "\n")
	return c.scrolled(b, l, block, size, fitting)
}

const markerWidth = 1

func (c *Concept) separator(b brush, id string, width int, isBelowCard, isAboveCard bool) string {
	half := map[bool]string{true: "▀", false: "▄"}[isBelowCard]
	if !isBelowCard && !isAboveCard {
		return strings.Repeat(" ", width)
	}
	return b.edge(half, markerWidth, c.markerColor(b, id), b.well) + b.edge(half, width-markerWidth, b.lifted, b.well)
}

func (c *Concept) markerColor(b brush, id string) color.Color {
	if b.focus.id == id {
		return b.Selection
	}
	return b.StoneLit
}

func (c *Concept) item(b brush, id string, index, width, height int, isChosen bool, draw rowDrawing) []string {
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
	marker := lipgloss.NewStyle().Foreground(b.Ink).Background(c.markerColor(b, id)).Bold(true)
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

// tabs are the parts of a page, and the arrows go from one to the other.
// aired leaves a row above the tabs, so they do not touch the title bar.
func aired(tabs widget.Block, height int) widget.Block {
	const enough = 22
	if height < enough {
		return tabs
	}
	return widget.Stack(widget.Text(""), tabs)
}

func (c *Concept) tabs(b brush, id string, items []slot, width int) widget.Block {
	l := c.list(id)
	l.show(len(items), 1, len(items))
	named := func(i int) string { return " " + items[i].symbol + " " + items[i].label + " " }
	total := 0
	for i := range items {
		total += lipgloss.Width(named(i)) + 1
	}
	isShort := total-1 > width
	var blocks []widget.Block
	for i, item := range items {
		label := named(i)
		if isShort && i != l.chosen() {
			label = " " + item.symbol + " "
		}
		style := ink(b.Muted)
		if i == l.chosen() {
			style = ink(b.Accent).Background(b.lifted).Bold(true)
		}
		if b.has(id, i) {
			style = ink(b.Ink).Background(b.Selection).Bold(true)
			label = "▸" + strings.TrimPrefix(label, " ")
		}
		blocks = append(blocks, widget.Block{
			Text:    style.Render(label),
			Targets: []widget.Target{{ID: id, Index: i, Area: image.Rect(0, 0, lipgloss.Width(label), 1)}},
		})
	}
	return widget.Row(1, blocks...)
}

// headed is the title of a well, with how it is sorted at the other side.
func (b brush) headed(title, order string, sorting spot, width int) widget.Block {
	const least = 14
	title = b.heading(title)
	space := width - lipgloss.Width(title) - 1
	if name, _, hasDetail := strings.Cut(order, ":"); hasDetail && lipgloss.Width(order)+4 > space {
		order = name
	}
	if order == "" || space < least {
		return widget.Text(fit(title, width))
	}
	return widget.Row(1, widget.Text(fit(title, space-min(space, lipgloss.Width(order)+4)+lipgloss.Width(title))), b.sorter(order, sorting, space))
}

func (b brush) sorter(order string, sorting spot, space int) widget.Block {
	style, label := ink(b.Muted), " ↕ "+order+" "
	if b.focus == sorting {
		style, label = ink(b.Ink).Background(b.Selection).Bold(true), "▸↕ "+order+" "
	}
	width := min(space, lipgloss.Width(label))
	return widget.Block{
		Text:    style.Render(fit(label, width)),
		Targets: []widget.Target{{ID: sorting.id, Index: sorting.index, Area: image.Rect(0, 0, width, 1)}},
	}
}
