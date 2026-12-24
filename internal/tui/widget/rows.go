package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Cursor is a position in a sequence of rows that may not fit on the screen.
type Cursor struct {
	Scroll
	position int
	// isFollowed brings the position into view the next time that it is drawn. The mouse
	// may leave it outside of the view.
	isFollowed bool
}

func (c *Cursor) Position() int { return c.position }

func (c *Cursor) MoveTo(position, total int) {
	c.position = max(0, min(position, total-1))
	c.isFollowed = true
}

func (c *Cursor) MoveBy(delta, total int) { c.MoveTo(c.position+delta, total) }

func (c *Cursor) isVisible() bool { return c.position >= c.first && c.position < c.End() }

// fit is called for every drawing, because only then is the space known.
func (c *Cursor) fit(total, visible int) {
	c.isFollowed = c.isFollowed || c.isVisible()
	c.position = max(0, min(c.position, total-1))
	c.Scroll.fit(total, visible)
	if !c.isFollowed {
		return
	}
	c.isFollowed = false
	c.to(min(c.first, c.position))
	c.to(max(c.first, c.position-visible+1))
}

// drawRows draws the visible rows, the selected one, and a scroll bar when
// there are more rows than space.
func drawRows(palette theme.Palette, id string, rows []string, cursor *Cursor, size image.Point, focused bool) Block {
	cursor.fit(len(rows), size.Y)
	width := size.X
	if cursor.overflows() {
		width--
	}
	var block Block
	var lines []string
	for i := cursor.first; i < cursor.End(); i++ {
		top := len(lines)
		lines = append(lines, drawRow(palette, rows[i], width, i == cursor.position, focused))
		block.Targets = append(block.Targets, Target{ID: id, Index: i, Area: image.Rect(0, top, width, top+1)})
	}
	block.Text = strings.Join(lines, "\n")
	return cursor.drawBar(palette, block, size)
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
