package widget

import (
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Toast tells that something happened, without interrupting. It is too small for a title
// bar, so the heading takes its place.
type Toast struct {
	Heading string
	Message string
}

func (t Toast) Draw(palette theme.Palette, width int) Block {
	inside := max(0, width-2*(frameWidth+padding))
	heading := lipgloss.NewStyle().Foreground(palette.Alert).Bold(true)
	content := Stack(
		Row(0,
			Text(heading.Render(fit(t.Heading, max(0, inside-controlWidth)))),
			drawControl(palette, CloseButton, "x", palette.Controls.Close),
		),
		Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(inside).Render(t.Message)),
	)
	frame := frame{palette: palette, material: Stone, focused: true, width: width}
	return Stack(frame.top(), frame.body(content, lipgloss.Height(content.Text)), frame.bottom())
}
