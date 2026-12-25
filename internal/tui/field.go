package tui

import (
	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// description is what a person reads about a field.
type description struct {
	name    string
	purpose string
}

func (d description) label() string { return d.name }
func (d description) tip() string   { return d.purpose }

type field interface {
	label() string
	tip() string
	value() string
	draw(palette theme.Palette, width int) string
	setFocus(focused bool)
	update(message tea.Msg) tea.Cmd
}

// Without blinking there is nothing to redraw while the user thinks.
var steadyCursor = textinput.CursorStyle{Blink: false}

type textField struct {
	description
	input textinput.Model
}

func newTextField(about description, value string) *textField {
	input := textinput.New()
	input.Prompt = ""
	input.SetStyles(textinput.Styles{Cursor: steadyCursor})
	input.SetValue(value)
	return &textField{description: about, input: input}
}

func (f *textField) value() string { return f.input.Value() }

func (f *textField) fill(value string) {
	f.input.SetValue(value)
	f.input.CursorEnd()
}

func (f *textField) setFocus(focused bool) {
	if !focused {
		f.input.Blur()
		return
	}
	f.input.Focus()
}

func (f *textField) update(message tea.Msg) (next tea.Cmd) {
	f.input, next = f.input.Update(message)
	return next
}

func (f *textField) draw(palette theme.Palette, width int) string {
	const cursorWidth = 1
	f.input.SetWidth(max(1, width-cursorWidth))
	// Moving the cursor to where it is makes the text scroll to the new width.
	f.input.SetCursor(f.input.Position())
	style := textinput.StyleState{Text: lipgloss.NewStyle().Foreground(palette.Text)}
	cursor := steadyCursor
	cursor.Color = palette.Selection
	f.input.SetStyles(textinput.Styles{Focused: style, Blurred: style, Cursor: cursor})
	return f.input.View()
}

type choiceField struct {
	description
	options []string
	chosen  int
}

func (f *choiceField) value() string { return f.options[f.chosen] }
func (f *choiceField) setFocus(bool) {}

func (f *choiceField) draw(theme.Palette, int) string { return "◂ " + f.value() + " ▸" }

func (f *choiceField) update(message tea.Msg) tea.Cmd {
	if key, pressed := message.(tea.KeyPressMsg); pressed {
		f.move(key.String())
	}
	return nil
}

func (f *choiceField) move(key string) {
	switch key {
	case "left":
		f.chosen = (f.chosen + len(f.options) - 1) % len(f.options)
	case "right", "space":
		f.chosen = (f.chosen + 1) % len(f.options)
	}
}
