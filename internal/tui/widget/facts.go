package widget

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

type Fact struct {
	Label string
	Value string
}

// Facts is a column of labels and a column of values.
type Facts []Fact

func (f Facts) Draw(palette theme.Palette, width int) Block {
	labels := 0
	for _, fact := range f {
		labels = max(labels, lipgloss.Width(fact.Label))
	}
	lines := make([]string, len(f))
	for i, fact := range f {
		label := lipgloss.NewStyle().Foreground(palette.Structure).Render(fit(fact.Label, labels))
		lines[i] = fit(label+strings.Repeat(" ", columnGap)+fact.Value, width)
	}
	return Text(strings.Join(lines, "\n"))
}
