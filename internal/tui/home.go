package tui

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/assets/branding"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	homeWidth = 46
	buttonGap = 2
)

type homeButton struct {
	id     string
	symbol string
	label  string
	tip    string
	choose func() response
}

// home is the main menu. It stays behind the windows and has no controls, like the
// title screen of the game.
type home struct {
	title   string
	tagline string
	summary func(theme.Palette) string
	// card shows the active instance, where there is space for it.
	card   func(palette theme.Palette, width int) (widget.Block, bool)
	rows   [][]homeButton
	row    int
	column int
}

func (h *home) draw(palette theme.Palette, screen image.Point, focused bool) (widget.Block, image.Rectangle) {
	block := h.fit(palette, screen, focused)
	size := sizeOf(block)
	corner := screen.Sub(size).Div(2)
	corner.Y = max(0, corner.Y)
	return block, image.Rectangle{Min: corner, Max: corner.Add(size)}
}

// fit gives up the card, then tall buttons, and then the logo.
func (h *home) fit(palette theme.Palette, screen image.Point, focused bool) widget.Block {
	logo := h.drawLogo(palette)
	summary := widget.Centered(h.width(), widget.Text(h.summary(palette)))
	if card, found := h.card(palette, h.width()); found {
		block := h.drawWindow(palette, screen, widget.Tall, focused, card, widget.Text(""), logo)
		if lipgloss.Height(block.Text) <= screen.Y {
			return block
		}
	}
	for _, shape := range []widget.Shape{widget.Tall, widget.Flat} {
		block := h.drawWindow(palette, screen, shape, focused, summary, logo)
		if lipgloss.Height(block.Text) <= screen.Y {
			return block
		}
	}
	return h.drawWindow(palette, screen, widget.Flat, focused, summary)
}

func (h *home) drawLogo(palette theme.Palette) widget.Block {
	logo := lipgloss.NewStyle().Foreground(palette.Selection).Bold(true).Render(strings.TrimRight(branding.Wordmark, " \n"))
	return widget.Centered(h.width(), widget.Text(logo))
}

func (h *home) width() int {
	return widget.Window{Size: image.Pt(homeWidth, 0)}.ContentSize().X
}

func (h *home) drawWindow(palette theme.Palette, screen image.Point, shape widget.Shape, focused bool, active widget.Block, heading ...widget.Block) widget.Block {
	tagline := lipgloss.NewStyle().Foreground(palette.Structure).Render(h.tagline)
	content := widget.Stack(append(heading,
		widget.Centered(h.width(), widget.Text(tagline)),
		widget.Text(""),
		active,
		widget.Text(""),
		h.drawButtons(palette, shape, focused),
	)...)
	window := widget.Window{
		Title:    h.title,
		Focused:  focused,
		Controls: widget.NoControls,
		HasTip:   true,
		Size:     widget.WindowSize(image.Pt(h.width(), lipgloss.Height(content.Text))),
	}
	window.Size.X = min(window.Size.X, screen.X)
	return window.Draw(palette, content)
}

func (h *home) drawButtons(palette theme.Palette, shape widget.Shape, focused bool) widget.Block {
	rows := make([]widget.Block, len(h.rows))
	for i, row := range h.rows {
		buttons := make([]widget.Block, len(row))
		for j, button := range row {
			buttons[j] = widget.Button{
				ID:      button.id,
				Shape:   shape,
				Symbol:  button.symbol,
				Label:   button.label,
				Focused: focused && i == h.row && j == h.column,
				Width:   (h.width() - buttonGap*(len(row)-1)) / len(row),
			}.Draw(palette)
		}
		rows[i] = widget.Row(buttonGap, buttons...)
	}
	return widget.Stack(rows...)
}

func (h *home) press(key string) response {
	switch key {
	case "up":
		h.focus(h.row-1, h.column)
	case "down":
		h.focus(h.row+1, h.column)
	case "left":
		h.focus(h.row, h.column-1)
	case "right":
		h.focus(h.row, h.column+1)
	case "enter":
		return h.rows[h.row][h.column].choose()
	}
	return response{}
}

func (h *home) tip() tip {
	focused := h.rows[h.row][h.column]
	return tip{title: focused.label, text: focused.tip}
}

// step goes through every button in reading order.
func (h *home) step(delta int) {
	var places []image.Point
	focused := 0
	for i, row := range h.rows {
		for j := range row {
			if i == h.row && j == h.column {
				focused = len(places)
			}
			places = append(places, image.Pt(j, i))
		}
	}
	next := places[(focused+delta+len(places))%len(places)]
	h.focus(next.Y, next.X)
}

func (h *home) focus(row, column int) {
	h.row = max(0, min(row, len(h.rows)-1))
	h.column = max(0, min(column, len(h.rows[h.row])-1))
}

func (h *home) click(target widget.Target) response {
	for i, row := range h.rows {
		for j, button := range row {
			if button.id == target.ID {
				h.focus(i, j)
				return button.choose()
			}
		}
	}
	return response{}
}
