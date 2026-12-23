package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

const buttonHeight = 2 // the face and its shadow

type Button struct {
	ID      string
	Label   string
	Focused bool
	// Width is the smallest width, to make buttons of a column alike.
	Width int
}

// Draw marks the focus with arrows too, because the terminal may have no colors.
func (b Button) Draw(palette theme.Palette) Block {
	face := lipgloss.NewStyle().Foreground(palette.Text).Background(palette.Stone)
	name := lipgloss.PlaceHorizontal(b.Width-4, lipgloss.Center, b.Label)
	label := "  " + name + "  "
	if b.Focused {
		face = lipgloss.NewStyle().Foreground(palette.Ink).Background(palette.Accent).Bold(true)
		label = "▸ " + name + " ◂"
	}
	width := lipgloss.Width(label)
	shadow := lipgloss.NewStyle().Foreground(palette.StoneDark).Render(strings.Repeat("▀", width))
	return Block{
		Text:    face.Render(label) + "\n" + shadow,
		Targets: []Target{{ID: b.ID, Area: image.Rect(0, 0, width, buttonHeight)}},
	}
}

// Buttons draws a row of buttons with one of them focused.
func Buttons(palette theme.Palette, focused int, buttons ...Button) Block {
	blocks := make([]Block, len(buttons))
	for i, button := range buttons {
		button.Focused = i == focused
		blocks[i] = button.Draw(palette)
	}
	return Row(2, blocks...)
}
