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

// areTabsTall leaves the rows to the content of the smallest terminals.
func areTabsTall(height int) bool {
	const enough = 17
	return height >= enough
}

// tabs are the parts of a page, and the arrows go from one to the other.
func (c *Concept) tabs(b brush, id string, items []slot, width int, isTall bool) widget.Block {
	l := c.list(id)
	l.show(len(items), 1, len(items))
	margin := "  "
	named := func(i int) string { return margin + items[i].symbol + " " + items[i].label + margin }
	fits := func() bool {
		total := len(items) - 1
		for i := range items {
			total += lipgloss.Width(named(i))
		}
		return total <= width
	}
	if !fits() {
		margin = " "
	}
	isShort := !fits()
	var blocks []widget.Block
	for i, item := range items {
		label := named(i)
		if isShort && i != l.chosen() {
			label = " " + item.symbol + " "
		}
		blocks = append(blocks, b.tab(spot{id, i}, label, i == l.chosen(), isTall))
	}
	return widget.Row(1, blocks...)
}

// tab is over the area that it changes.
func (b brush) tab(at spot, label string, isChosen, isTall bool) widget.Block {
	face, style := b.card, ink(b.Muted)
	if isChosen {
		face, style = b.lifted, ink(b.Accent).Bold(true)
	}
	if b.focus == at {
		face, style = b.Selection, ink(b.Ink).Bold(true)
		label = "▸" + strings.TrimPrefix(label, " ")
	}
	width, height := lipgloss.Width(label), 1
	text := style.Background(face).Render(label)
	if isTall {
		text, height = b.edge("▄", width, face, b.Panel)+"\n"+text, 2
	}
	return widget.Block{Text: text, Targets: []widget.Target{{ID: at.id, Index: at.index, Area: image.Rect(0, 0, width, height)}}}
}

// headed is the title of a well, with how it is sorted at the other side.
func (b brush) headed(title, order string, sorting spot, width int) widget.Block {
	const least = 14
	title = b.heading(title)
	space := width - lipgloss.Width(title) - 1
	if order == "" || space < least {
		return widget.Text(fit(title, width))
	}
	order = b.orderFor(order, space)
	return widget.Row(1, widget.Text(fit(title, space-min(space, lipgloss.Width(order)+4)+lipgloss.Width(title))), b.sorter(order, sorting, space))
}

// orderFor leaves out the direction where it does not fit.
func (b brush) orderFor(order string, space int) string {
	const around = 4
	if name, _, hasDetail := strings.Cut(order, ":"); hasDetail && lipgloss.Width(order)+around > space {
		return name
	}
	return order
}

// titled only tells how the well is sorted, where a button changes it.
func (b brush) titled(title, order string, width int) widget.Block {
	title = b.heading(title)
	return widget.Text(between(title, b.quiet(b.orderFor(order, width-lipgloss.Width(title))), width))
}

// sortButtonFor is beside the other actions of what it sorts.
func sortButtonFor(order int, label string) button {
	name, _, _ := strings.Cut(label, ":")
	return button{id: sortButton, index: order, symbol: "↕", label: name}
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
