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
	Picture func() string // called only for what is visible
	Title   string
	Detail  string
	Text    string
}

// Cards lets the user choose one card. All of them have the height of their pictures.
type Cards struct {
	ID      string
	Items   []Card
	Picture image.Point
	// Gap has the empty lines between cards.
	Gap    int
	Cursor *Cursor
}

func (c Cards) height() int { return c.Picture.Y + c.Gap }

func (c Cards) VisibleRows(height int) int { return (height + c.Gap) / c.height() }

func (c Cards) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	c.Cursor.fit(len(c.Items), c.VisibleRows(size.Y))
	size.Y = min(size.Y, c.VisibleRows(size.Y)*c.height())
	width := size.X
	if c.Cursor.overflows() {
		width--
	}
	var block Block
	var lines []string
	for i := c.Cursor.first; i < c.Cursor.End(); i++ {
		top := len(lines)
		lines = append(lines, c.drawCard(palette, c.Items[i], width, i == c.Cursor.position, focused)...)
		block.Targets = append(block.Targets, Target{ID: c.ID, Index: i, Area: image.Rect(0, top, width, len(lines))})
		lines = append(lines, make([]string, c.Gap)...)
	}
	block.Text = strings.Join(lines[:min(len(lines), size.Y)], "\n")
	return c.Cursor.drawBar(palette, block, size)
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
	picture := strings.Split(card.Picture(), "\n")
	space := max(0, width-lipgloss.Width(marker)-c.Picture.X-1)
	inner := max(0, space-2)
	name := fit(card.Title, max(0, inner-lipgloss.Width(card.Detail)-1))

	lines := shorten(card.Text, inner, c.Picture.Y-1)

	drawn := make([]string, c.Picture.Y)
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
