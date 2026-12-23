package widget

import (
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
	return drawAround(palette, t.Title, width, func(width int) Block {
		return Stack(
			Text(lipgloss.NewStyle().Foreground(palette.Alert).Bold(true).Render(fit(t.Heading, width))),
			Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(width).Render(t.Message)),
		)
	})
}
