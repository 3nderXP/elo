package widget

import (
	"image"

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
	window := Window{Title: d.Title, Size: image.Pt(width, 0), Focused: true, Fixed: true}
	space := window.ContentSize().X
	message := lipgloss.NewStyle().Width(space).Align(lipgloss.Center).Render(d.Message)
	content := Stack(
		Text(""),
		Text(message),
		Text(""),
		Centered(space, Buttons(palette, d.Focused, d.Buttons...)),
	)
	window.Size = WindowSize(image.Pt(space, lipgloss.Height(content.Text)))
	return window.Draw(palette, content)
}
