package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Cursor is a position in a sequence of rows that may not fit on the screen.
type Cursor struct {
	position int
	first    int
}

func (c Cursor) Position() int { return c.position }

// MoveTo selects a row and keeps it inside the visible part.
func (c *Cursor) MoveTo(position, total, visible int) {
	c.position = max(0, min(position, total-1))
	c.first = min(c.first, c.position)
	c.first = max(c.first, c.position-visible+1, 0)
}

func (c *Cursor) MoveBy(delta, total, visible int) {
	c.MoveTo(c.position+delta, total, visible)
}

// drawRows draws the visible rows, the selected one, and a scroll bar when
// there are more rows than space.
func drawRows(palette theme.Palette, id string, rows []string, cursor Cursor, size image.Point, focused bool) Block {
	var block Block
	overflows := len(rows) > size.Y
	width := size.X
	if overflows {
		width--
	}
	first := max(0, min(cursor.first, len(rows)-size.Y))
	last := min(first+size.Y, len(rows))

	lines := make([]string, 0, size.Y)
	for i := first; i < last; i++ {
		line := drawRow(palette, rows[i], width, i == cursor.position, focused)
		if overflows {
			line += scrollMark(palette, i-first, first, size.Y, len(rows))
		}
		lines = append(lines, line)
		block.Targets = append(block.Targets, Target{ID: id, Index: i, Area: image.Rect(0, i-first, width, i-first+1)})
	}
	block.Text = strings.Join(lines, "\n")
	return block
}

func drawRow(palette theme.Palette, row string, width int, selected, focused bool) string {
	if !selected {
		return fit("  "+row, width)
	}
	if !focused {
		return lipgloss.NewStyle().Foreground(palette.Selection).Render(fit("▸ "+row, width))
	}
	return lipgloss.NewStyle().Foreground(palette.Ink).Background(palette.Selection).Bold(true).Render(fit("▸ "+row, width))
}

func scrollMark(palette theme.Palette, line, first, visible, total int) string {
	length := max(1, visible*visible/total)
	start := first * (visible - length) / (total - visible)
	if line >= start && line < start+length {
		return lipgloss.NewStyle().Foreground(palette.StoneLit).Render("█")
	}
	return lipgloss.NewStyle().Foreground(palette.Stone).Render("│")
}
