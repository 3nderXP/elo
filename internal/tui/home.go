package tui

import (
	"image"
	"slices"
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

// activeCard is the target of the active instance in the menu, and activeRow is its place,
// above the buttons.
const (
	activeCard = "active"
	activeRow  = -1
)

// focusMark also shows the focus where there are no colors.
const focusMark = "▸ "

type homeButton struct {
	id     string
	symbol string
	// label is empty in a small button, which shines and leaves the space to the others.
	label   string
	purpose string
	choose  func() response
}

func (b homeButton) isSmall() bool { return b.label == "" }

// home is the main menu. It stays behind the windows and has no controls, like the
// title screen of the game.
type home struct {
	title   string
	tagline string
	// news stays above the buttons until it is no longer true.
	news    string
	summary func(palette theme.Palette, focused bool) string
	// card shows the active instance, where there is space for it.
	card       func(palette theme.Palette, width int, focused bool) (widget.Block, bool)
	hasActive  func() bool
	openActive func() response
	// activePurpose is for the active instance what the purpose is for a button.
	activePurpose string
	// twinkles tells if the small button has its other symbol now.
	twinkles func() bool
	rows     [][]homeButton
	row      int
	column   int
}

func (h *home) draw(palette theme.Palette, screen image.Point, focused bool) (widget.Block, image.Rectangle) {
	block := h.fit(palette, screen, focused)
	size := sizeOf(block)
	corner := screen.Sub(size).Div(2)
	corner.Y = max(0, corner.Y)
	return block, image.Rectangle{Min: corner, Max: corner.Add(size)}
}

// announce puts the news and its button above the others, in the place of older news. The
// focus stays on the same button, or a key that was already on its way would choose the new
// one.
func (h *home) announce(title, news string, button homeButton) {
	isFirst := h.news == ""
	h.title, h.news = title, news
	if !isFirst {
		h.rows[0] = []homeButton{button}
		return
	}
	h.rows = append([][]homeButton{{button}}, h.rows...)
	if h.row != activeRow {
		h.row++
	}
}

// fit gives up the card, then tall buttons, then the logo, and then everything that is not
// needed to choose.
func (h *home) fit(palette theme.Palette, screen image.Point, focused bool) widget.Block {
	logo := h.drawLogo(palette)
	isActiveFocused := focused && h.row == activeRow
	summary := widget.Centered(h.width(), widget.Text(h.summary(palette, isActiveFocused)))
	if h.hasActive() {
		summary.Targets = []widget.Target{{ID: activeCard, Area: image.Rect(0, 0, h.width(), 1)}}
	}
	if card, found := h.card(palette, h.width(), isActiveFocused); found {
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
	block := h.drawWindow(palette, screen, widget.Flat, focused, summary)
	if lipgloss.Height(block.Text) <= screen.Y {
		return block
	}
	return h.wrap(palette, screen, focused, widget.Stack(summary, h.drawButtons(palette, widget.Flat, focused)))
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
	above := append(heading, widget.Centered(h.width(), widget.Text(tagline)))
	if shape == widget.Tall {
		above = append(above, widget.Text(""))
	}
	content := widget.Stack(append(above,
		active,
		widget.Text(""),
		h.drawButtons(palette, shape, focused),
		h.drawPurpose(palette),
	)...)
	return h.wrap(palette, screen, focused, content)
}

func (h *home) drawPurpose(palette theme.Palette) widget.Block {
	purpose := h.activePurpose
	if h.row != activeRow {
		purpose = h.rows[h.row][h.column].purpose
	}
	return widget.Centered(h.width(), widget.Text(lipgloss.NewStyle().Foreground(palette.Muted).Render(purpose)))
}

func (h *home) wrap(palette theme.Palette, screen image.Point, focused bool, content widget.Block) widget.Block {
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
	rows := make([]widget.Block, len(h.rows))
	for i, row := range h.rows {
		buttons := make([]widget.Block, len(row))
		widths := h.widthsOf(row)
		for j, button := range row {
			buttons[j] = widget.Button{
				ID:      button.id,
				Shape:   shape,
				Symbol:  h.symbolOf(button),
				Label:   button.label,
				Focused: focused && i == h.row && j == h.column,
				Shines:  button.isSmall(),
				Width:   widths[j],
			}.Draw(palette)
		}
		rows[i] = widget.Row(buttonGap, buttons...)
	}
	if h.news == "" {
		return widget.Stack(rows...)
	}
	news := lipgloss.NewStyle().Foreground(palette.Alert).Bold(true).Render(h.news)
	return widget.Stack(append([]widget.Block{widget.Centered(h.width(), widget.Text(news))}, rows...)...)
}

// widthsOf shares the space between the buttons with a label. What remains goes to the first
// one, because the symbol of a small one would not be in the middle.
func (h *home) widthsOf(row []homeButton) []int {
	const small = 5
	space, labels := h.width()-buttonGap*(len(row)-1), len(row)
	if slices.ContainsFunc(row, homeButton.isSmall) {
		space, labels = space-small, labels-1
	}
	widths := make([]int, len(row))
	for i, button := range row {
		widths[i] = space / labels
		if button.isSmall() {
			widths[i] = small
		}
	}
	widths[0] += space % labels
	return widths
}

func (h *home) symbolOf(button homeButton) string {
	if button.isSmall() && h.twinkles() {
		return twinkleSymbol
	}
	return button.symbol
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
		return h.choose()
	}
	return response{}
}

func (h *home) choose() response {
	if h.row == activeRow {
		return h.openActive()
	}
	return h.rows[h.row][h.column].choose()
}

// step goes through the active instance and every button in reading order.
func (h *home) step(delta int) {
	var places []image.Point
	focused := 0
	if h.hasActive() {
		places = append(places, image.Pt(0, activeRow))
	}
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
	first := 0
	if h.hasActive() {
		first = activeRow
	}
	h.row = max(first, min(row, len(h.rows)-1))
	if h.row == activeRow {
		h.column = 0
		return
	}
	h.column = max(0, min(column, len(h.rows[h.row])-1))
}

func (h *home) click(target widget.Target) response {
	if target.ID == activeCard {
		h.focus(activeRow, 0)
		return h.choose()
	}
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
