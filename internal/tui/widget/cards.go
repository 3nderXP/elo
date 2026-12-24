package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Card is an item with a picture beside a title and a text, which wraps. The detail is
// aligned to the right of the title.
type Card struct {
	Picture string
	Title   string
	Detail  string
	Text    string
}

// Cards lets the user choose one card. All of them have the same height.
type Cards struct {
	ID     string
	Items  []Card
	Height int
	Cursor Cursor
}

func (c Cards) VisibleRows(height int) int { return height / c.Height }

func (c Cards) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	visible := c.VisibleRows(size.Y)
	overflows := len(c.Items) > visible
	width := size.X
	if overflows {
		width--
	}
	first := max(0, min(c.Cursor.first, len(c.Items)-visible))
	last := min(first+visible, len(c.Items))

	var block Block
	var lines []string
	for i := first; i < last; i++ {
		top := len(lines)
		lines = append(lines, c.drawCard(palette, c.Items[i], width, i == c.Cursor.position, focused)...)
		block.Targets = append(block.Targets, Target{ID: c.ID, Index: i, Area: image.Rect(0, top, width, len(lines))})
	}
	if overflows {
		for i := range lines {
			lines[i] += scrollMark(palette, i, first*c.Height, visible*c.Height, len(c.Items)*c.Height)
		}
	}
	block.Text = strings.Join(lines, "\n")
	return block
}

func (c Cards) drawCard(palette theme.Palette, card Card, width int, selected, focused bool) []string {
	marker := "  "
	title, line := lipgloss.NewStyle().Bold(true), lipgloss.NewStyle().Foreground(palette.Muted)
	if selected {
		marker = lipgloss.NewStyle().Foreground(palette.Selection).Render("▸ ")
		title = title.Foreground(palette.Selection)
	}
	if selected && focused {
		line = lipgloss.NewStyle().Foreground(palette.Ink).Background(palette.Selection)
		title = line.Bold(true)
	}
	picture := strings.Split(card.Picture, "\n")
	space := max(0, width-lipgloss.Width(marker)-lipgloss.Width(card.Picture)-1)
	inner := max(0, space-2)
	name := fit(card.Title, max(0, inner-lipgloss.Width(card.Detail)-1))

	lines := shorten(card.Text, inner, c.Height-1)

	drawn := make([]string, c.Height)
	for i := range drawn {
		text := line.Render(" " + fit(lineAt(lines, i-1), inner) + " ")
		if i == 0 {
			text = title.Render(" "+name+" ") + line.Render(card.Detail+" ")
		}
		drawn[i] = fit(marker+lineAt(picture, i)+text, width)
		marker = "  "
	}
	return drawn
}

// shorten wraps a text and tells with dots that a part of it does not fit.
func shorten(text string, width, height int) []string {
	lines := strings.Split(ansi.Wrap(text, max(1, width), ""), "\n")
	if len(lines) <= height || height < 1 {
		return lines
	}
	lines[height-1] = ansi.Truncate(lines[height-1]+" "+lines[height], max(1, width-1), "") + "…"
	return lines[:height]
}

func lineAt(lines []string, i int) string {
	if i < 0 || i >= len(lines) {
		return ""
	}
	return lines[i]
}
