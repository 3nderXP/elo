package tui

import (
	"image"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// form asks for values. It stays open until the operation succeeds, so a mistake
// does not cost what was typed.
type form struct {
	title        string
	introduction string
	fields       []field
	buttons      []widget.Button
	submit       func(values []string) tea.Cmd
	leave        tea.Cmd
	problem      string
	focused      int
	// search is nil when no field has a path.
	search *fileSearch
}

// searchable adds a button that opens the file window of the system, if there is one.
func (f *form) searchable(search *fileSearch) *form {
	if search != nil {
		f.search = search
		f.buttons = slices.Insert(f.buttons, 0, search.button)
	}
	return f
}

func (f *form) focusAccept() {
	isAccept := func(button widget.Button) bool { return button.ID == acceptButton }
	f.focus(len(f.fields) + slices.IndexFunc(f.buttons, isAccept))
}

// hasPath tells whether the focus is on a path that is ready to be accepted.
func (f *form) hasPath() bool {
	return f.search != nil && f.focused < len(f.fields) && f.fields[f.focused] == field(f.search.field) && f.search.field.value() != ""
}

// focus moves through the fields and then the buttons, and starts again.
func (f *form) focus(position int) {
	total := len(f.fields) + len(f.buttons)
	f.focused = (position + total) % total
	for i, field := range f.fields {
		field.setFocus(i == f.focused)
	}
}

func (f *form) draw(palette theme.Palette, size image.Point) widget.Block {
	fields := make([]widget.Field, len(f.fields))
	for i, field := range f.fields {
		fields[i] = widget.Field{
			Label: field.label(),
			Tip:   field.tip(),
			Value: func(width int) string { return field.draw(palette, width) },
		}
	}
	return widget.Form{
		Title:        f.title,
		Introduction: f.introduction,
		Fields:       fields,
		Problem:      f.problem,
		Buttons:      f.buttons,
		Focused:      f.focused,
	}.Draw(palette, size)
}

func (f *form) update(message tea.Msg) response {
	if answer, chosen := message.(fileChosen); chosen {
		f.receive(answer)
		return response{overlay: f}
	}
	if key, pressed := message.(tea.KeyPressMsg); pressed {
		if handled, answer := f.press(key.String()); handled {
			return answer
		}
	}
	if f.focused >= len(f.fields) {
		return response{overlay: f}
	}
	return response{overlay: f, effect: f.fields[f.focused].update(message)}
}

func (f *form) receive(answer fileChosen) {
	if answer.search != f.search {
		return
	}
	f.problem = answer.problem
	if f.search.receive(answer) {
		f.focusAccept()
	}
}

func (f *form) press(key string) (handled bool, answer response) {
	onButtons := f.focused >= len(f.fields)
	switch {
	case key == "esc":
		return true, response{effect: f.leave}
	case key == "enter" && onButtons:
		return true, f.choose(f.buttons[f.focused-len(f.fields)].ID)
	case key == "enter" && f.hasPath():
		f.focusAccept()
		return true, response{overlay: f}
	case key == "enter", key == "tab", key == "down", key == "right" && onButtons:
		f.focus(f.focused + 1)
		return true, response{overlay: f}
	case key == "shift+tab", key == "up", key == "left" && onButtons:
		f.focus(f.focused - 1)
		return true, response{overlay: f}
	}
	return false, response{}
}

func (f *form) click(target widget.Target) response {
	if target.ID != widget.FormField {
		return f.choose(target.ID)
	}
	if target.Index == f.focused {
		f.fields[f.focused].update(tea.KeyPressMsg{Code: tea.KeyRight})
	}
	f.focus(target.Index)
	return response{overlay: f}
}

func (f *form) choose(id string) response {
	switch id {
	case acceptButton:
		return response{overlay: f, operation: f.submit(f.values())}
	case browseButton:
		return response{overlay: f, effect: f.search.start()}
	case cancelButton, widget.CloseButton:
		return response{effect: f.leave}
	}
	return response{overlay: f}
}

func (f *form) values() []string {
	values := make([]string, len(f.fields))
	for i, field := range f.fields {
		values[i] = field.value()
	}
	return values
}

func (f *form) hold(problem string) { f.problem = problem }
