package widget

import (
	"strings"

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
	// A row is as tall as two columns are wide, so this margin looks the same on every side.
	const margin = 1
	inside := max(0, width-2*(frameWidth+padding+margin))
	heading := lipgloss.NewStyle().Foreground(palette.Alert).Bold(true)
	content := Stack(
		Row(0,
			Text(heading.Render(fit(t.Heading, max(0, inside-controlWidth)))),
			drawControl(palette, control{CloseButton, "x", palette.Controls.Close, controlWidth}),
		),
		Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(inside).Render(t.Message)),
	)
	content = Stack(Text(""), Row(0, Text(strings.Repeat(" ", margin)), content), Text(""))
	frame := frame{palette: palette, material: Stone, focused: true, width: width}
	return Stack(frame.top(nil), frame.body(content, lipgloss.Height(content.Text)), frame.bottom())
}
