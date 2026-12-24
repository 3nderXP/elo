package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Targets that every window has.
const (
	TitleBar       = "window:title"
	MinimizeButton = "window:minimize"
	MaximizeButton = "window:maximize"
	CloseButton    = "window:close"
	// TipButton explains what has the focus in the window.
	TipButton = "window:tip"
)

const (
	frameWidth  = 1
	frameTop    = 2
	frameBottom = 1
	padding     = 1

	controlWidth = 3
)

// Window is a frame with a title bar. Its size includes the frame.
type Window struct {
	Title    string
	Size     image.Point
	Focused  bool
	Controls Controls
	HasTip   bool
}

// Controls are the buttons on the right of the title bar.
type Controls int

const (
	AllControls Controls = iota
	OnlyClose            // dialogs and notices
	NoControls           // what is part of the background
)

// WindowSize returns the size a window needs around its content.
func WindowSize(content image.Point) image.Point {
	return content.Add(image.Pt(2*(frameWidth+padding), frameTop+frameBottom))
}

// drawAround draws a fixed window as tall as its content, which learns the width
// it has.
func drawAround(palette theme.Palette, title string, width int, draw func(width int) Block) Block {
	window := Window{Title: title, Size: image.Pt(width, 0), Focused: true, Controls: OnlyClose}
	space := window.ContentSize().X
	content := draw(space)
	window.Size = WindowSize(image.Pt(space, lipgloss.Height(content.Text)))
	return window.Draw(palette, content)
}

// ContentSize returns the space inside the window.
func (w Window) ContentSize() image.Point {
	size := w.Size.Sub(WindowSize(image.Point{}))
	return image.Pt(max(0, size.X), max(0, size.Y))
}

func (w Window) Draw(palette theme.Palette, content Block) Block {
	bar := w.drawBar(palette)
	return Stack(w.drawEdge(palette, "▛▀▜"), bar, w.drawBody(palette, content), w.drawEdge(palette, "▙▄▟"))
}

func (w Window) drawEdge(palette theme.Palette, corners string) Block {
	edge := []rune(corners)
	text := string(edge[0]) + strings.Repeat(string(edge[1]), max(0, w.Size.X-2)) + string(edge[2])
	return Text(w.frameStyle(palette).Render(text))
}

func (w Window) frameStyle(palette theme.Palette) lipgloss.Style {
	if w.Focused {
		return lipgloss.NewStyle().Foreground(palette.StoneLit).Background(palette.Stone)
	}
	return lipgloss.NewStyle().Foreground(palette.StoneDark).Background(palette.Stone)
}

func (w Window) drawBar(palette theme.Palette) Block {
	controls := w.drawControls(palette)
	titleWidth := w.Size.X - 2*frameWidth - lipgloss.Width(controls.Text) - padding
	title := " ◇ " + w.Title
	style := lipgloss.NewStyle().Foreground(palette.Text).Background(palette.Stone)
	if w.Focused {
		title = " ◆ " + w.Title
		style = style.Bold(true)
	}
	return Row(0,
		Text(w.frameStyle(palette).Render("▌")),
		Block{
			Text:    style.Render(fit(title, titleWidth)),
			Targets: []Target{{ID: TitleBar, Area: image.Rect(0, 0, titleWidth, 1)}},
		},
		controls,
		Text(style.Render(strings.Repeat(" ", padding))),
		Text(w.frameStyle(palette).Render("▐")),
	)
}

func (w Window) drawControls(palette theme.Palette) Block {
	control := func(id, symbol string, style lipgloss.Style) Block {
		return Block{
			Text:    style.Foreground(palette.Ink).Bold(true).Render(" " + symbol + " "),
			Targets: []Target{{ID: id, Area: image.Rect(0, 0, controlWidth, 1)}},
		}
	}
	tip := Text("")
	if w.HasTip {
		tip = control(TipButton, "i", lipgloss.NewStyle().Background(palette.Structure))
	}
	if w.Controls == NoControls {
		return tip
	}
	closing := control(CloseButton, "x", lipgloss.NewStyle().Background(palette.Controls.Close))
	if w.Controls == OnlyClose {
		return Row(0, tip, closing)
	}
	return Row(0,
		tip,
		control(MinimizeButton, "-", lipgloss.NewStyle().Background(palette.Controls.Minimize)),
		control(MaximizeButton, "+", lipgloss.NewStyle().Background(palette.Controls.Maximize)),
		closing,
	)
}

func (w Window) drawBody(palette theme.Palette, content Block) Block {
	size := w.ContentSize()
	inside := image.Pt(max(0, w.Size.X-2*frameWidth), size.Y)
	padded := lipgloss.NewStyle().MarginLeft(padding).Render(content.Text)
	side := strings.TrimSuffix(strings.Repeat("▌\n", size.Y), "\n")
	otherSide := strings.ReplaceAll(side, "▌", "▐")
	return Row(0,
		Text(w.frameStyle(palette).Render(side)),
		Block{
			Text:    paint(padded, inside, palette.Text, palette.Panel),
			Targets: content.targetsMovedBy(image.Pt(padding, 0)),
		},
		Text(w.frameStyle(palette).Render(otherSide)),
	)
}
