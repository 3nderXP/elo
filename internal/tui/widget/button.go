package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Shape is how tall buttons are.
type Shape int

const (
	Tall Shape = iota
	Flat       // where space is short
)

// ShapeFor chooses the shape for the height of what has the buttons.
func ShapeFor(height int) Shape {
	const enough = 8
	if height < enough {
		return Flat
	}
	return Tall
}

func (s Shape) Height() int { return map[Shape]int{Tall: 3, Flat: 2}[s] }

type Button struct {
	ID string
	// Symbol is drawn before the label, or alone.
	Symbol  string
	Label   string
	Focused bool
	// Shines draws the symbol in a color that calls the attention, more quietly than the focus.
	Shines bool
	Shape  Shape
	// Width is the smallest width, to make buttons of a column alike.
	Width int
}

// Draw marks the focus with arrows too, because the terminal may have no colors.
func (b Button) Draw(palette theme.Palette) Block {
	color, face := palette.Stone, lipgloss.NewStyle().Foreground(palette.Text).Background(palette.Stone)
	name := lipgloss.PlaceHorizontal(b.Width-4, lipgloss.Center, strings.TrimSpace(b.Symbol+" "+b.Label))
	label := "  " + name + "  "
	if b.Focused {
		color, face = palette.Accent, lipgloss.NewStyle().Foreground(palette.Ink).Background(palette.Accent).Bold(true)
		label = "▸ " + name + " ◂"
	}
	width := lipgloss.Width(label)
	shadow := lipgloss.NewStyle().Foreground(palette.StoneDark)
	middle := face.Render(label)
	if b.Shines && !b.Focused {
		before, after, _ := strings.Cut(label, b.Symbol)
		middle = face.Render(before) + face.Foreground(palette.Selection).Bold(true).Render(b.Symbol) + face.Render(after)
	}
	lines := []string{middle}
	if b.Shape == Tall {
		// The face has half a row on each side of the label, or it would look off center.
		top := lipgloss.NewStyle().Foreground(color)
		lines = []string{top.Render(strings.Repeat("▄", width)), middle}
		shadow = top.Background(palette.StoneDark)
	}
	lines = append(lines, shadow.Render(strings.Repeat("▀", width)))
	return Block{
		Text:    strings.Join(lines, "\n"),
		Targets: []Target{{ID: b.ID, Area: image.Rect(0, 0, width, b.Shape.Height())}},
	}
}

// Buttons draws a row of buttons with one of them focused.
func Buttons(palette theme.Palette, shape Shape, focused int, buttons ...Button) Block {
	blocks := make([]Block, len(buttons))
	for i, button := range buttons {
		button.Focused, button.Shape = i == focused, shape
		blocks[i] = button.Draw(palette)
	}
	return Row(2, blocks...)
}

// Column draws buttons of the same width, one below the other.
func Column(palette theme.Palette, shape Shape, width, focused int, buttons ...Button) Block {
	blocks := make([]Block, len(buttons))
	for i, button := range buttons {
		button.Focused, button.Shape, button.Width = i == focused, shape, width
		blocks[i] = button.Draw(palette)
	}
	return Stack(blocks...)
}
