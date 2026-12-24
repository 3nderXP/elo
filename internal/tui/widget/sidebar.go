package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Section is the target of every item of a sidebar. Its index tells which one.
const Section = "section"

// Sidebar goes to the main pages of a window.
type Sidebar struct {
	Items   []TabItem
	Chosen  int
	Cursor  int
	Focused bool
}

const (
	// wideWindow is the width from which the names fit beside the content.
	wideWindow    = 100
	sectionHeight = 2
)

// Draw receives the size of the window. Where it is narrow, only the symbols are visible.
func (s Sidebar) Draw(palette theme.Palette, window image.Point) Block {
	labels, width := make([]string, len(s.Items)), 0
	for i, item := range s.Items {
		labels[i] = item.Symbol
		if window.X >= wideWindow {
			labels[i] = " " + item.Symbol + " " + item.Label + " "
		}
		width = max(width, lipgloss.Width(labels[i])+2)
	}
	lines := make([]string, max(0, window.Y))
	for i := range lines {
		lines[i] = strings.Repeat(" ", width)
	}
	var targets []Target
	for i, label := range labels {
		row := 1 + i*sectionHeight
		if row >= len(lines) {
			break
		}
		lines[row] = s.drawItem(palette, i, fit(label, width-1))
		targets = append(targets, Target{ID: Section, Index: i, Area: image.Rect(0, row, width, row+1)})
	}
	rule := lipgloss.NewStyle().Foreground(palette.Stone).Render("│")
	return Block{Text: strings.Join(lines, rule+"\n") + rule, Targets: targets}
}

// drawItem marks the section in use and the focus with symbols too, for terminals without
// colors.
func (s Sidebar) drawItem(palette theme.Palette, position int, label string) string {
	if s.Focused && position == s.Cursor {
		return lipgloss.NewStyle().Foreground(palette.Ink).Background(palette.Accent).Bold(true).Render("▸" + label)
	}
	if position == s.Chosen {
		return lipgloss.NewStyle().Foreground(palette.Accent).Bold(true).Render("▌" + label)
	}
	return lipgloss.NewStyle().Foreground(palette.Muted).Render(" " + label)
}
