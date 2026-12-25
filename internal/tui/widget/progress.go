package widget

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

type Progress struct {
	Label string
	Done  int
	Total int
	// IsPercent hides the count.
	IsPercent bool
}

func (p Progress) Draw(palette theme.Palette, width int) Block {
	fraction := p.fraction()
	amount := fmt.Sprintf("%3.0f%%", fraction*100)
	if !p.IsPercent {
		amount = fmt.Sprintf("%d/%d  %s", p.Done, p.Total, amount)
	}
	label := fit(p.Label, width-lipgloss.Width(amount)-1) + " " + lipgloss.NewStyle().Foreground(palette.Muted).Render(amount)

	filled := int(fraction * float64(width))
	bar := lipgloss.NewStyle().Foreground(palette.Accent).Render(strings.Repeat("█", filled)) +
		lipgloss.NewStyle().Foreground(palette.Stone).Render(strings.Repeat("░", max(0, width-filled)))
	return Text(label + "\n" + bar)
}

func (p Progress) fraction() float64 {
	if p.Total <= 0 {
		return 0
	}
	return max(0, min(1, float64(p.Done)/float64(p.Total)))
}
