package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Targets of an option. The index tells which one.
const (
	OptionRow      = "option:row"
	OptionPrevious = "option:previous"
	OptionValue    = "option:value"
	OptionNext     = "option:next"
)

// Option is a choice that applies at once, with what it is for below its name.
type Option struct {
	Label   string
	Purpose string
	Value   string
	// IsAction is for what opens something, and has no other value to go to.
	IsAction bool
}

const optionHeight = 3

// Options is a column of choices, with their values aligned to the right.
type Options struct {
	Items  []Option
	Cursor *Cursor
}

func (o Options) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	o.Cursor.fit(len(o.Items), size.Y/optionHeight)
	width := size.X
	if o.Cursor.overflows() {
		width--
	}
	var rows []Block
	for i := o.Cursor.first; i < o.Cursor.End(); i++ {
		rows = append(rows, o.Items[i].draw(palette, i, width, focused && i == o.Cursor.position))
	}
	return o.Cursor.drawBar(palette, Stack(rows...), image.Pt(size.X, max(1, size.Y/optionHeight*optionHeight)))
}

func (o Option) draw(palette theme.Palette, index, width int, focused bool) Block {
	marker, label := "  ", lipgloss.NewStyle().Bold(true)
	face := lipgloss.NewStyle().Foreground(palette.Text).Background(palette.Stone)
	if focused {
		marker, label = "▸ ", label.Foreground(palette.Selection)
		face = lipgloss.NewStyle().Foreground(palette.Ink).Background(palette.Accent).Bold(true)
	}
	value := o.face()
	space := max(0, width-lipgloss.Width(value))
	const arrow = 3
	purpose := lipgloss.NewStyle().Foreground(palette.Muted).Render(fit("  "+o.Purpose, width))
	target := func(id string, left, right int) Target {
		return Target{ID: id, Index: index, Area: image.Rect(left, 0, right, 1)}
	}
	buttons := []Target{target(OptionPrevious, space, space+arrow), target(OptionValue, space+arrow, width-arrow), target(OptionNext, width-arrow, width)}
	if o.IsAction {
		buttons = []Target{target(OptionValue, space, width)}
	}
	return Block{
		Text:    label.Render(fit(marker+o.Label, space)) + face.Render(value) + "\n" + purpose + "\n" + strings.Repeat(" ", width),
		Targets: append([]Target{{ID: OptionRow, Index: index, Area: image.Rect(0, 0, width, optionHeight-1)}}, buttons...),
	}
}

func (o Option) face() string {
	if o.IsAction {
		return "   " + o.Value + "   "
	}
	return " ◂ " + o.Value + " ▸ "
}
