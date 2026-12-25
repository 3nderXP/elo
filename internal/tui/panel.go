package tui

import (
	"github.com/3nderXP/elo/internal/i18n"
	"image"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// panel is the content of a window of the desktop.
type panel interface {
	draw(palette theme.Palette, size image.Point, focused bool) widget.Block
	press(key string) response
	click(target widget.Target) response
	show(data loaded)
	// tip explains what has the focus, or is empty when its name is enough.
	tip() tip
}

// tip explains something whose name is not enough.
type tip struct {
	title string
	text  string
}

func (t tip) exists() bool { return t.text != "" }

func (t tip) open(text i18n.Messages) response {
	if !t.exists() {
		return response{}
	}
	return response{overlay: newNotice(t.title, t.text, text.Interface.Accept)}
}

// tipOfButton explains a button that has a text in texts.
func tipOfButton(buttons []widget.Button, focused int, texts map[string]string) tip {
	if focused < 0 || focused >= len(buttons) {
		return tip{}
	}
	return tip{title: buttons[focused].Label, text: texts[buttons[focused].ID]}
}

// divided is a panel with several areas, which take the focus in order.
type divided interface {
	areas() (focused, total int)
	focus(area int)
}

// areaTarget is the whole of an area, whose index tells which one.
const areaTarget = "area"

// typist is a panel that may have the focus on a text field.
type typist interface {
	isTyping() bool
	write(message tea.Msg) tea.Cmd
}

// opener is a panel with rows that a double click opens.
type opener interface {
	doubleClick(target widget.Target) response
}

const rowsByPage = 10

// rowsOf returns how many rows a key moves.
func rowsOf(key string) (rows int, vertical bool) {
	rows, vertical = map[string]int{"up": -1, "down": 1, "pgup": -rowsByPage, "pgdown": rowsByPage}[key]
	return rows, vertical
}

// actionButtons are side by side, or one below the other where that is too wide.
func actionButtons(palette theme.Palette, shape widget.Shape, width, focused int, buttons ...widget.Button) widget.Block {
	row := widget.Buttons(palette, shape, focused, buttons...)
	if lipgloss.Width(row.Text) <= width {
		return row
	}
	return widget.Column(palette, shape, width, focused, buttons...)
}

// aboveButtons puts the content at the top and the buttons at the bottom.
func aboveButtons(content, buttons widget.Block, height int) widget.Block {
	above := max(1, height-lipgloss.Height(buttons.Text))
	content.Text = lipgloss.NewStyle().Height(above).MaxHeight(above).Render(content.Text)
	return widget.Stack(content, buttons)
}
