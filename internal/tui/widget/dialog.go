package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Dialog asks a question that must be answered before anything else.
type Dialog struct {
	Title   string
	Message string
	Buttons []Button
	Focused int
	// Scroll is the first line shown of a message that does not fit.
	Scroll int
}

// dialogChrome is the height of everything but the message.
const dialogChrome = frameTop + frameBottom + 2

// shape gives up tall buttons before hiding a part of the message.
func (d Dialog) shape(size image.Point) Shape {
	width := Window{Size: image.Pt(size.X, 0)}.ContentSize().X
	if len(d.lines(width))+dialogChrome+Tall.height() > size.Y {
		return Flat
	}
	return Tall
}

// Draw keeps the dialog inside the size, and the buttons always visible.
func (d Dialog) Draw(palette theme.Palette, size image.Point) Block {
	shape := d.shape(size)
	return drawAround(palette, d.Title, size.X, func(width int) Block {
		return Stack(
			Text(""),
			Text(d.drawMessage(palette, width, max(1, size.Y-dialogChrome-shape.height()))),
			Text(""),
			Centered(width, Buttons(palette, shape, d.Focused, d.Buttons...)),
		)
	})
}

func (d Dialog) drawMessage(palette theme.Palette, width, visible int) string {
	lines := d.lines(width)
	if len(lines) <= visible {
		return strings.Join(lines, "\n")
	}
	first := max(0, min(d.Scroll, len(lines)-visible))
	shown := lines[first : first+visible]
	for i, line := range shown {
		shown[i] = fit(line, width-1) + scrollMark(palette, i, first, visible, len(lines))
	}
	return strings.Join(shown, "\n")
}

func (d Dialog) lines(width int) []string {
	const scrollBar = 2
	centered := lipgloss.NewStyle().Width(width - scrollBar).Align(lipgloss.Center).MarginLeft(scrollBar / 2)
	return strings.Split(centered.Render(d.Message), "\n")
}

// MaxScroll returns the last useful value of Scroll for a size.
func (d Dialog) MaxScroll(size image.Point) int {
	width := Window{Size: image.Pt(size.X, 0)}.ContentSize().X
	return max(0, len(d.lines(width))-max(1, size.Y-dialogChrome-d.shape(size).height()))
}
