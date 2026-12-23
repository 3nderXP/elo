package widget

import (
	"image"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Toast tells that something happened, without interrupting.
type Toast struct {
	Title   string
	Heading string
	Message string
}

func (t Toast) Draw(palette theme.Palette, width int) Block {
	window := Window{Title: t.Title, Size: image.Pt(width, 0), Focused: true, Fixed: true}
	space := window.ContentSize().X
	content := Stack(
		Text(lipgloss.NewStyle().Foreground(palette.Alert).Bold(true).Render(fit(t.Heading, space))),
		Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(space).Render(t.Message)),
	)
	window.Size = WindowSize(image.Pt(space, lipgloss.Height(content.Text)))
	return window.Draw(palette, content)
}
