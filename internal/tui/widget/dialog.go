package widget

import (
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Dialog asks a question that must be answered before anything else.
type Dialog struct {
	Title   string
	Message string
	Buttons []Button
	Focused int
}

func (d Dialog) Draw(palette theme.Palette, width int) Block {
	return drawAround(palette, d.Title, width, func(width int) Block {
		message := lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(d.Message)
		return Stack(
			Text(""),
			Text(message),
			Text(""),
			Centered(width, Buttons(palette, d.Focused, d.Buttons...)),
		)
	})
}
