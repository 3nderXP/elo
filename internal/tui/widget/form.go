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

// Draw leaves out the empty lines when the form would not fit in the size.
func (f Form) Draw(palette theme.Palette, size image.Point) Block {
	spacious := f.draw(palette, size.X, Stack)
	if lipgloss.Height(spacious.Text) <= size.Y {
		return spacious
	}
	return f.draw(palette, size.X, stackWithoutGaps)
}

func stackWithoutGaps(blocks ...Block) Block {
	return Stack(slices.DeleteFunc(blocks, func(block Block) bool { return block.Text == "" })...)
}

func (f Form) draw(palette theme.Palette, width int, stack func(...Block) Block) Block {
	return drawAround(palette, f.Title, width, func(width int) Block {
		blocks := []Block{Text("")}
		if f.Introduction != "" {
			blocks = append(blocks, paragraph(f.Introduction, width), Text(""))
		}
		for i, field := range f.Fields {
			blocks = append(blocks, field.draw(palette, i, width, i == f.Focused), Text(""))
		}
		if f.Problem != "" {
			problem := lipgloss.NewStyle().Foreground(palette.Alert).Render(f.Problem)
			blocks = append(blocks, paragraph(problem, width), Text(""))
		}
		blocks = append(blocks, Centered(width, Buttons(palette, f.Focused-len(f.Fields), f.Buttons...)))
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
