package widget

import (
	"image"
	"slices"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// FormField is the target of every field of a form. Its index tells which one.
const FormField = "form:field"

type Field struct {
	Label string
	// Tip explains the field while it has the focus.
	Tip string
	// Value draws itself, because each kind of field shows its own cursor.
	Value func(width int) string
}

// Form asks for values. Its focus goes through the fields and then the buttons.
type Form struct {
	Title        string
	Introduction string
	Fields       []Field
	Problem      string
	Buttons      []Button
	Focused      int
}

// Draw leaves out the tips, the empty lines, and tall buttons when the form would not
// fit in the size.
func (f Form) Draw(palette theme.Palette, size image.Point) Block {
	spacious := f.draw(palette, size.X, Tall, Stack)
	if lipgloss.Height(spacious.Text) <= size.Y {
		return spacious
	}
	for i := range f.Fields {
		f.Fields[i].Tip = ""
	}
	return f.draw(palette, size.X, Flat, stackWithoutGaps)
}

// drawTip always takes the space of the longest one, so the form does not jump when the
// focus moves.
func (f Form) drawTip(palette theme.Palette, width int) string {
	height := 0
	style := lipgloss.NewStyle().Foreground(palette.Muted).Width(width)
	for _, field := range f.Fields {
		if field.Tip != "" {
			height = max(height, lipgloss.Height(style.Render(field.Tip)))
		}
	}
	if height == 0 {
		return ""
	}
	tip := ""
	if f.Focused < len(f.Fields) {
		tip = f.Fields[f.Focused].Tip
	}
	return style.Height(height).Render(tip)
}

func stackWithoutGaps(blocks ...Block) Block {
	return Stack(slices.DeleteFunc(blocks, func(block Block) bool { return block.Text == "" })...)
}

func (f Form) draw(palette theme.Palette, width int, shape Shape, stack func(...Block) Block) Block {
	return drawAround(palette, f.Title, width, func(width int) Block {
		blocks := []Block{Text("")}
		if f.Introduction != "" {
			blocks = append(blocks, paragraph(f.Introduction, width), Text(""))
		}
		for i, field := range f.Fields {
			blocks = append(blocks, field.draw(palette, i, width, i == f.Focused), Text(""))
		}
		if tip := f.drawTip(palette, width); tip != "" {
			blocks = append(blocks, Text(tip), Text(""))
		}
		if f.Problem != "" {
			problem := lipgloss.NewStyle().Foreground(palette.Alert).Render(f.Problem)
			blocks = append(blocks, paragraph(problem, width), Text(""))
		}
		blocks = append(blocks, Centered(width, Buttons(palette, shape, f.Focused-len(f.Fields), f.Buttons...)))
		return stack(blocks...)
	})
}

func paragraph(text string, width int) Block {
	return Text(lipgloss.NewStyle().Width(width).Render(text))
}

func (f Field) draw(palette theme.Palette, index, width int, focused bool) Block {
	label := lipgloss.NewStyle().Foreground(palette.Structure)
	marker := "  "
	if focused {
		label = lipgloss.NewStyle().Foreground(palette.Selection).Bold(true)
		marker = "▸ "
	}
	const margins = 2
	box := paint(" "+f.Value(max(1, width-margins)), image.Pt(width, 1), palette.Text, palette.StoneDark)
	return Block{
		Text:    label.Render(fit(marker+f.Label, width)) + "\n" + box,
		Targets: []Target{{ID: FormField, Index: index, Area: image.Rect(0, 0, width, 2)}},
	}
}
