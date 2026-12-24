package tui

import (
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
}

// divided is a panel with several areas. advance moves the focus to the next one, or
// returns to the first and answers false.
type divided interface {
	advance() bool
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

// aboveButtons puts the content at the top and the buttons at the bottom.
func aboveButtons(content, buttons widget.Block, height int) widget.Block {
	above := max(1, height-lipgloss.Height(buttons.Text))
	content.Text = lipgloss.NewStyle().Height(above).MaxHeight(above).Render(content.Text)
	return widget.Stack(content, buttons)
}
