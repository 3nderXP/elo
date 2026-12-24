package tui

import (
	"image"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/assets/branding"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	homeWidth = 46
	buttonGap = 2
	// aroundLabel has the margins and the symbol of a button.
	aroundLabel = 6
)

type homeButton struct {
	id     string
	symbol string
	label  string
	choose func() response
}

// home is the main menu. It stays behind the windows and has no controls, like the
// title screen of the game.
type home struct {
	title   string
	tagline string
	summary func(theme.Palette) string
	// active opens the instance that the game uses, when there is one.
	active func() (homeButton, bool)
	menu   [][]homeButton
	// focused is the id of a button, or empty for the first one.
	focused string
}

func (h *home) rows() [][]homeButton {
	active, found := h.active()
	if !found {
		return h.menu
	}
	return slices.Insert(slices.Clone(h.menu), 0, []homeButton{active})
}

// place is where the focus is. The first button takes it when the focused one is gone.
func (h *home) place() (row, column int) {
	for i, buttons := range h.rows() {
		for j, button := range buttons {
			if button.id == h.focused {
				return i, j
			}
		}
	}
	return 0, 0
}

func (h *home) draw(palette theme.Palette, screen image.Point, focused bool) (widget.Block, image.Rectangle) {
	block := h.fit(palette, screen, focused)
	size := sizeOf(block)
	corner := screen.Sub(size).Div(2)
	corner.Y = max(0, corner.Y)
	return block, image.Rectangle{Min: corner, Max: corner.Add(size)}
}

// fit gives up tall buttons and then the logo.
func (h *home) fit(palette theme.Palette, screen image.Point, focused bool) widget.Block {
	logo := h.drawLogo(palette)
	for _, shape := range []widget.Shape{widget.Tall, widget.Flat} {
		block := h.drawWindow(palette, screen, shape, focused, logo)
		if lipgloss.Height(block.Text) <= screen.Y {
			return block
		}
	}
	return h.drawWindow(palette, screen, widget.Flat, focused)
}

func (h *home) drawLogo(palette theme.Palette) widget.Block {
	logo := lipgloss.NewStyle().Foreground(palette.Selection).Bold(true).Render(strings.TrimRight(branding.Wordmark, " \n"))
	return widget.Centered(h.width(), widget.Text(logo))
}

func (h *home) width() int {
	return widget.Window{Size: image.Pt(homeWidth, 0)}.ContentSize().X
}

func (h *home) drawWindow(palette theme.Palette, screen image.Point, shape widget.Shape, focused bool, heading ...widget.Block) widget.Block {
	tagline := lipgloss.NewStyle().Foreground(palette.Structure).Render(h.tagline)
	content := widget.Stack(append(heading,
		widget.Centered(h.width(), widget.Text(tagline)),
		widget.Text(""),
		widget.Centered(h.width(), widget.Text(h.summary(palette))),
		widget.Text(""),
		h.drawButtons(palette, shape, focused),
	)...)
	window := widget.Window{
		Title:    h.title,
		Focused:  focused,
		Controls: widget.NoControls,
		Size:     widget.WindowSize(image.Pt(h.width(), lipgloss.Height(content.Text))),
	}
	window.Size.X = min(window.Size.X, screen.X)
	return window.Draw(palette, content)
}

func (h *home) drawButtons(palette theme.Palette, shape widget.Shape, focused bool) widget.Block {
	menu := h.rows()
	focusedRow, focusedColumn := h.place()
	rows := make([]widget.Block, len(menu))
	for i, row := range menu {
		width := (h.width() - buttonGap*(len(row)-1)) / len(row)
		buttons := make([]widget.Block, len(row))
		for j, button := range row {
			buttons[j] = widget.Button{
				ID:      button.id,
				Shape:   shape,
				Symbol:  button.symbol,
				Label:   ansi.Truncate(button.label, width-aroundLabel, "…"),
				Focused: focused && i == focusedRow && j == focusedColumn,
				Width:   width,
			}.Draw(palette)
		}
		rows[i] = widget.Row(buttonGap, buttons...)
	}
	return widget.Stack(rows...)
}

func (h *home) press(key string) response {
	row, column := h.place()
	switch key {
	case "up":
		h.focus(row-1, column)
	case "down":
		h.focus(row+1, column)
	case "left":
		h.focus(row, column-1)
	case "right":
		h.focus(row, column+1)
	case "enter":
		return h.choose(h.rows()[row][column])
	}
	return response{}
}

// step goes through every button in reading order.
func (h *home) step(delta int) {
	buttons := slices.Concat(h.rows()...)
	row, column := h.place()
	focused := h.rows()[row][column].id
	position := slices.IndexFunc(buttons, func(button homeButton) bool { return button.id == focused })
	h.focused = buttons[(position+delta+len(buttons))%len(buttons)].id
}

func (h *home) focus(row, column int) {
	rows := h.rows()
	buttons := rows[max(0, min(row, len(rows)-1))]
	h.focused = buttons[max(0, min(column, len(buttons)-1))].id
}

// choose keeps the focus where it is, even if a new button appears before it.
func (h *home) choose(button homeButton) response {
	h.focused = button.id
	return button.choose()
}

func (h *home) click(target widget.Target) response {
	for _, button := range slices.Concat(h.rows()...) {
		if button.id == target.ID {
			return h.choose(button)
		}
	}
	return response{}
}
