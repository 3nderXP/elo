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
	// Scroll moves a message that does not fit.
	Scroll *Scroll
}

// dialogChrome is the height of everything but the message.
const dialogChrome = frameTop + cornerHeight + 2

// shape gives up tall buttons before hiding a part of the message.
func (d Dialog) shape(size image.Point) Shape {
	width := Window{Size: image.Pt(size.X, 0)}.ContentSize().X
	if len(d.lines(width))+dialogChrome+Tall.Height() > size.Y {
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
			d.drawMessage(palette, width, max(1, size.Y-dialogChrome-shape.Height())),
			Text(""),
			Centered(width, Buttons(palette, shape, d.Focused, d.Buttons...)),
		)
	})
}

func (d Dialog) drawMessage(palette theme.Palette, width, height int) Block {
	lines := d.lines(width)
	if len(lines) <= height || d.Scroll == nil {
		return Text(strings.Join(lines, "\n"))
	}
	d.Scroll.fit(len(lines), height)
	shown := Text(strings.Join(lines[d.Scroll.first:d.Scroll.End()], "\n"))
	return d.Scroll.drawBar(palette, shown, image.Pt(width, height))
}

func (d Dialog) lines(width int) []string {
	const scrollBar = 2
	style := lipgloss.NewStyle().Width(width - scrollBar).Align(d.alignment()).MarginLeft(scrollBar / 2)
	return strings.Split(style.Render(d.Message), "\n")
}

// alignment centers a short question, but lists and paragraphs need a common edge.
func (d Dialog) alignment() lipgloss.Position {
	if strings.Contains(d.Message, "\n\n") {
		return lipgloss.Left
	}
	return lipgloss.Center
}
