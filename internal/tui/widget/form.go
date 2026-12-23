package widget

import (
	"image"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// FormField is the target of every field of a form. Its index tells which one.
const FormField = "form:field"

type Field struct {
	Label string
	// Value is already drawn, because each kind of field shows its own cursor.
	Value string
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

func (f Form) Draw(palette theme.Palette, width int) Block {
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
		return Stack(blocks...)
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
	box := paint(" "+f.Value, image.Pt(width, 1), palette.Text, palette.StoneDark)
	return Block{
		Text:    label.Render(fit(marker+f.Label, width)) + "\n" + box,
		Targets: []Target{{ID: FormField, Index: index, Area: image.Rect(0, 0, width, 2)}},
	}
}
