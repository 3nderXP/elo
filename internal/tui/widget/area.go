package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Area is a part of a window with its own title. Its size includes the border.
type Area struct {
	// ID and Index identify the whole area to the mouse, below its content.
	ID      string
	Index   int
	Title   string
	Size    image.Point
	Focused bool
	// Corner is a button on the right of the title.
	Corner Corner
}

// Corner has the longest of its labels that fits, or only the symbol.
type Corner struct{ ID, Symbol, Label, Short string }

func (c Corner) fit(width int) string {
	for _, text := range []string{c.Symbol + " " + c.Label, c.Symbol + " " + c.Short, c.Symbol} {
		if c.ID != "" && lipgloss.Width(text) <= width {
			return " " + text + " "
		}
	}
	return ""
}

const (
	areaSides = 4 // the border and one empty column on each side
	areaEnds  = 2
)

// ContentSize returns the space inside the border.
func (a Area) ContentSize() image.Point {
	return image.Pt(max(0, a.Size.X-areaSides), max(0, a.Size.Y-areaEnds))
}

// Draw marks the focus with a symbol too, because the terminal may have no colors.
func (a Area) Draw(palette theme.Palette, content Block) Block {
	border := lipgloss.NewStyle().Foreground(palette.Stone)
	title := lipgloss.NewStyle().Foreground(palette.Structure)
	name := a.Title
	if a.Focused {
		border = border.Foreground(palette.Accent)
		title = title.Foreground(palette.Accent).Bold(true)
		name = "▸ " + name
	}
	size := a.ContentSize()
	name = strings.TrimRight(fit(name, min(lipgloss.Width(name), max(0, size.X-1))), " ")
	const sides, cornerSides = 5, 4
	rule := max(0, a.Size.X-lipgloss.Width(name)-sides)
	corner := a.Corner.fit(rule - cornerSides)
	left := max(0, rule-lipgloss.Width(corner)-1)
	above := border.Render("┌─ ") + title.Render(name) + border.Render(" "+strings.Repeat("─", left)) + title.Bold(false).Render(corner) +
		border.Render(strings.Repeat("─", rule-left-lipgloss.Width(corner))+"┐")
	below := border.Render("└" + strings.Repeat("─", max(0, a.Size.X-2)) + "┘")

	source := strings.Split(content.Text, "\n")
	side := border.Render("│")
	lines := make([]string, size.Y)
	for i := range lines {
		line := ""
		if i < len(source) {
			line = source[i]
		}
		lines[i] = side + " " + fit(line, size.X) + " " + side
	}
	targets := content.targetsInside(size, image.Pt(areaSides/2, 1))
	if corner != "" {
		end := a.Size.X - 2
		targets = append(targets, Target{ID: a.Corner.ID, Area: image.Rect(end-lipgloss.Width(corner), 0, end, 1)})
	}
	if a.ID != "" {
		targets = append([]Target{{ID: a.ID, Index: a.Index, Area: image.Rectangle{Max: a.Size}}}, targets...)
	}
	return Block{Text: strings.Join(append(append([]string{above}, lines...), below), "\n"), Targets: targets}
}

// targetsInside leaves out what was cut, so nothing invisible reacts to the mouse.
func (b Block) targetsInside(size, offset image.Point) []Target {
	var visible []Target
	for _, target := range b.Targets {
		target.Area = target.Area.Intersect(image.Rectangle{Max: size})
		if !target.Area.Empty() {
			visible = append(visible, target.MovedBy(offset))
		}
	}
	return visible
}
