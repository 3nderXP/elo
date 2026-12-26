package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	acceptButton  = "accept"
	cancelButton  = "cancel"
	anotherButton = "another"
)

// overlay is a window over the desktop that takes all the input while it is open.
type overlay interface {
	draw(palette theme.Palette, size image.Point) widget.Block
	update(message tea.Msg) response
	click(target widget.Target) response
}

// wide is an overlay that needs more than the usual width.
type wide interface{ width() int }

// scenic is an overlay that may need the landscape without windows in front of it.
type scenic interface{ isScenic() bool }

// asking is an overlay with answers of the user, which a problem must not throw away.
type asking interface{ hold(problem string) }

// response tells what the application does after some input.
type response struct {
	overlay   overlay // nil closes the one that is open
	operation tea.Cmd // changes files, so the application waits for it
	effect    tea.Cmd // anything else, such as leaving
}

// question is a dialog that runs an operation when it is accepted.
type question struct {
	dialog  widget.Dialog
	scroll  widget.Scroll
	accept  tea.Cmd
	another tea.Cmd
	dismiss tea.Cmd
}

func newQuestion(ask asked, cancel string) *question {
	buttons := []widget.Button{{ID: acceptButton, Symbol: acceptSymbol, Label: ask.accept}}
	if ask.another.label != "" {
		buttons = append(buttons, widget.Button{ID: anotherButton, Label: ask.another.label})
	}
	buttons = append(buttons, widget.Button{ID: cancelButton, Label: cancel})
	focused := 0
	if ask.destructive {
		focused = len(buttons) - 1
	}
	return &question{
		accept:  ask.apply,
		another: ask.another.ask,
		dismiss: ask.dismiss,
		dialog: widget.Dialog{
			Title:   ask.title,
			Message: ask.question,
			Buttons: buttons,
			Focused: focused,
		},
	}
}

// newNotice makes a dialog that only has to be read.
func newNotice(title, message, close string) *question {
	return &question{dialog: widget.Dialog{
		Title:   title,
		Message: message,
		Buttons: []widget.Button{{ID: cancelButton, Label: close}},
	}}
}

func (q *question) draw(palette theme.Palette, size image.Point) widget.Block {
	q.dialog.Scroll = &q.scroll
	return q.dialog.Draw(palette, size)
}

func (q *question) update(message tea.Msg) response {
	key, pressed := message.(tea.KeyPressMsg)
	if !pressed {
		return response{overlay: q}
	}
	return q.press(key.String())
}

func (q *question) press(key string) response {
	switch key {
	case "esc":
		return response{effect: q.dismiss}
	case "enter":
		return q.choose(q.dialog.Buttons[q.dialog.Focused].ID)
	case "up":
		q.scroll.By(-1)
	case "down":
		q.scroll.By(1)
	case "right", "tab":
		q.dialog.Focused = (q.dialog.Focused + 1) % len(q.dialog.Buttons)
	case "left", "shift+tab":
		q.dialog.Focused = (q.dialog.Focused + len(q.dialog.Buttons) - 1) % len(q.dialog.Buttons)
	}
	return response{overlay: q}
}

func (q *question) click(target widget.Target) response { return q.choose(target.ID) }

func (q *question) choose(id string) response {
	switch id {
	case acceptButton:
		return response{operation: q.accept}
	case anotherButton:
		return response{operation: q.another}
	case cancelButton, widget.CloseButton:
		return response{effect: q.dismiss}
	}
	return response{overlay: q}
}
