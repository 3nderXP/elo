package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Tab is the target of every tab. Its index tells which one.
const Tab = "tab"

type TabItem struct {
	Symbol string
	Label  string
}

// Tabs chooses which of some pages is visible.
type Tabs struct {
	Items  []TabItem
	Chosen int
}

const TabsHeight = 2

// Draw leaves only the symbols of the other tabs where the names do not fit.
func (t Tabs) Draw(palette theme.Palette, width int, focused bool) Block {
	block := t.draw(palette, width, focused, false)
	if lipgloss.Width(block.Text) > width {
		return t.draw(palette, width, focused, true)
	}
	return block
}

func (t Tabs) draw(palette theme.Palette, width int, focused, isShort bool) Block {
	idle := lipgloss.NewStyle().Foreground(palette.Muted)
	chosen := lipgloss.NewStyle().Foreground(palette.Accent).Bold(true)
	if focused {
		chosen = chosen.Foreground(palette.Ink).Background(palette.Accent)
	}
	var tabs []Block
	var line strings.Builder
	rule := lipgloss.NewStyle().Foreground(palette.Stone)
	for i, item := range t.Items {
		label, style, mark, stroke := " "+item.Symbol+" "+item.Label+"  ", idle, "─", rule
		if isShort {
			label = " " + item.Symbol + "  "
		}
		if i == t.Chosen {
			label, style, mark, stroke = " "+item.Symbol+" "+item.Label+"  ", chosen, "━", rule.Foreground(palette.Accent)
		}
		if i == t.Chosen && focused {
			label = "▸" + item.Symbol + " " + item.Label + " ◂"
		}
		space := lipgloss.Width(label)
		tabs = append(tabs, Block{Text: style.Render(label), Targets: []Target{{ID: Tab, Index: i, Area: image.Rect(0, 0, space, TabsHeight)}}})
		line.WriteString(stroke.Render(strings.Repeat(mark, space)))
	}
	row := Row(0, tabs...)
	rest := strings.Repeat("─", max(0, width-lipgloss.Width(line.String())))
	row.Text += "\n" + line.String() + rule.Render(rest)
	return row
}
