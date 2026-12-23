package tui

import (
	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

const fieldWidth = 50

type field interface {
	label() string
	value() string
	draw(palette theme.Palette) string
	setFocus(focused bool)
	update(message tea.Msg)
}

type textField struct {
	name  string
	input textinput.Model
}

func newTextField(name, value string) *textField {
	input := textinput.New()
	input.Prompt = ""
	input.SetWidth(fieldWidth)
	input.SetValue(value)
	return &textField{name: name, input: input}
}

func (f *textField) label() string { return f.name }
func (f *textField) value() string { return f.input.Value() }

func (f *textField) setFocus(focused bool) {
	if !focused {
		f.input.Blur()
		return
	}
	f.input.Focus()
}

func (f *textField) update(message tea.Msg) { f.input, _ = f.input.Update(message) }

func (f *textField) draw(palette theme.Palette) string {
	style := textinput.StyleState{Text: lipgloss.NewStyle().Foreground(palette.Text)}
	f.input.SetStyles(textinput.Styles{
		Focused: style,
		Blurred: style,
		// Without blinking there is nothing to redraw while the user thinks.
		Cursor: textinput.CursorStyle{Color: palette.Selection, Blink: false},
	})
	return f.input.View()
}

type choiceField struct {
	name    string
	options []string
	chosen  int
}

func (f *choiceField) label() string { return f.name }
func (f *choiceField) value() string { return f.options[f.chosen] }
func (f *choiceField) setFocus(bool) {}

func (f *choiceField) draw(theme.Palette) string { return "◂ " + f.value() + " ▸" }

func (f *choiceField) update(message tea.Msg) {
	key, pressed := message.(tea.KeyPressMsg)
	if !pressed {
		return
	}
	switch key.String() {
	case "left":
		f.chosen = (f.chosen + len(f.options) - 1) % len(f.options)
	case "right", "space":
		f.chosen = (f.chosen + 1) % len(f.options)
	}
}
