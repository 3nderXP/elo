package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Task is a window that is open or minimized.
type Task struct {
	ID      string
	Title   string
	Focused bool
}

// Taskbar is one line with the windows on the left and a hint after them.
type Taskbar struct {
	Tasks []Task
	Hint  string
}

func (t Taskbar) Draw(palette theme.Palette, width int) Block {
	var tasks []Block
	for _, task := range t.Tasks {
		tasks = append(tasks, task.draw(palette))
	}
	left := width - 1
	for _, task := range tasks {
		left -= lipgloss.Width(task.Text) + 1
	}
	bar := Row(1, append(tasks, Text(" "+shortened(t.Hint, left)))...)
	bar.Text = paint(bar.Text, image.Pt(width, 1), palette.Muted, palette.Panel)
	return bar
}

const hintSeparator = " · "

// shortened drops the last parts of a hint, because half a word helps nobody.
func shortened(hint string, width int) string {
	for lipgloss.Width(hint) > width {
		end := strings.LastIndex(hint, hintSeparator)
		if end < 0 {
			return ""
		}
		hint = hint[:end]
	}
	return hint
}

func (t Task) draw(palette theme.Palette) Block {
	style := lipgloss.NewStyle().Foreground(palette.Text).Background(palette.Stone)
	label := " ◇ " + t.Title + " "
	if t.Focused {
		style = style.Foreground(palette.Ink).Background(palette.Accent)
		label = " ◆ " + t.Title + " "
	}
	return Block{
		Text:    style.Render(label),
		Targets: []Target{{ID: t.ID, Area: image.Rect(0, 0, lipgloss.Width(label), 1)}},
	}
}
