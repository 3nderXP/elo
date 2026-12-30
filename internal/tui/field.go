package tui

import (
	"image"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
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
}

type textField struct {
	description
	input textinput.Model
}

func newTextField(about description, value string) *textField {
	input := textinput.New()
	input.Prompt = ""
	// The terminal has the cursor. Another one would draw everything again each time that it blinks.
	input.SetVirtualCursor(false)
	input.SetValue(value)
	input.Focus()
	return &textField{description: about, input: input}
}

func (f *textField) value() string { return f.input.Value() }

func (f *textField) fill(value string) {
	f.input.SetValue(value)
	f.input.CursorEnd()
}

func (f *textField) update(message tea.Msg) (next tea.Cmd) {
	f.input, next = f.input.Update(message)
	return next
}

// shown is the part of the text that fits, with the cursor of the terminal where the user writes.
func (f *textField) shown(b brush, width int, isFocused bool) string {
	letters, at := []rune(f.value()), f.input.Position()
	if !isFocused {
		return ink(b.Text).Render(string(letters[:min(len(letters), max(0, width))]))
	}
	width = max(1, width)
	first := max(0, at-width+1)
	end := max(at, min(len(letters), first+width-1))
	return ink(b.Text).Render(string(letters[first:at])) + b.cursor() + ink(b.Text).Render(string(letters[at:end]))
}

type choiceField struct {
	description
	options []string
	chosen  int
}

func (f *choiceField) value() string { return f.options[f.chosen] }

func (f *choiceField) choice() choice {
	return choice{options: f.options, chosen: f.chosen, choose: func(position int) response {
		f.chosen = position
		return response{}
	}}
}

// cursor marks where the cursor of the terminal goes.
func (b brush) cursor() string { return string(cursorMark) }

// field is four pixels tall, with a line of gold below while it has the focus.
func (b brush) field(at spot, left, right string, width int) widget.Block {
	line, marker := b.Panel, "  "
	if b.focus == at {
		line, marker = b.Selection, "▸ "
	}
	content := between(ink(b.Selection).Render(marker)+left, right, width-padding)
	return widget.Block{
		Text:    b.edge("▄", width, b.well, b.Panel) + "\n" + widget.Paint(content, image.Pt(width, 1), b.Text, b.well) + "\n" + b.edge("▀", width, b.well, line),
		Targets: []widget.Target{{ID: at.id, Index: at.index, Area: image.Rect(0, 0, width, 1+edges)}},
	}
}

// choiceField opens a menu, as its caret tells.
func (b brush) choiceField(at spot, label, value string, width int) widget.Block {
	return b.field(at, b.quiet(label), b.title(value)+" "+b.caret(at), width)
}

func (b brush) caret(at spot) string {
	style := ink(b.Structure)
	if b.focus == at {
		style = ink(b.Selection).Bold(true)
	}
	return style.Render("▾")
}
