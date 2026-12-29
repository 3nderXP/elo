package widget

import (
	"image"
	"image/color"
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
	frameWidth = 1
	frameTop   = 2
	padding    = 1

	controlWidth = 3
	// wideControl is for windows with space for buttons that are easier to click.
	wideControl = 5
)

// Window is a frame with a title bar. Its size includes the frame.
type Window struct {
	Title    string
	Size     image.Point
	Focused  bool
	Controls Controls
	HasTip   bool
	Material Material
	// Footer is optional, for what is always useful there, such as the keys. It mirrors the title
	// bar, so the four corners are the same.
	Footer func(width int) string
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
	size := content.Add(image.Pt(2*(frameWidth+padding), frameTop))
	size.Y += bottomOf(size.Y + cornerHeight)
	return size
}

// drawAround draws a dialog as tall as its content, which learns the width
// it has.
func drawAround(palette theme.Palette, title string, width int, draw func(width int) Block) Block {
	window := Window{Title: title, Size: image.Pt(width, 0), Focused: true, Controls: OnlyClose, Material: Wood}
	space := window.ContentSize().X
	content := draw(space)
	window.Size = WindowSize(image.Pt(space, lipgloss.Height(content.Text)))
	return window.Draw(palette, content)
}

// ContentSize returns the space inside the window.
func (w Window) ContentSize() image.Point {
	size := w.Size.Sub(image.Pt(2*(frameWidth+padding), frameTop+w.rowsBelow()))
	return image.Pt(max(0, size.X), max(0, size.Y))
}

// Around returns the window with the size that it needs for its content.
func (w Window) Around(content image.Point) Window {
	w.Size = content.Add(image.Pt(2*(frameWidth+padding), frameTop+cornerHeight))
	if w.Footer == nil {
		w.Size = WindowSize(content)
	}
	return w
}

func (w Window) rowsBelow() int {
	if w.Footer != nil {
		return cornerHeight
	}
	return bottomOf(w.Size.Y)
}

func (w Window) Draw(palette theme.Palette, content Block) Block {
	frame := frame{palette: palette, material: w.Material, focused: w.Focused, width: w.Size.X, height: w.Size.Y}
	below := frame.bottom()
	if w.Footer != nil {
		below = Stack(w.drawFooter(palette, frame), frame.lastRow())
	}
	return Stack(frame.top(), w.drawBar(palette, frame), frame.body(content, w.ContentSize().Y), below)
}

func (w Window) drawFooter(palette theme.Palette, frame frame) Block {
	style := lipgloss.NewStyle().Foreground(palette.Text).Background(frame.face())
	left, right := frame.besideFooter()
	width := max(0, w.Size.X-lipgloss.Width(left.Text)-lipgloss.Width(right.Text)-2*padding)
	line := paint(w.Footer(width), image.Pt(width, 1), palette.Text, frame.face())
	margin := Text(style.Render(strings.Repeat(" ", padding)))
	return Row(0, left, margin, Text(line), margin, right)
}

func (w Window) drawBar(palette theme.Palette, frame frame) Block {
	controls := w.drawControls(palette)
	left, right := frame.besideTitle()
	titleWidth := w.Size.X - lipgloss.Width(left.Text) - lipgloss.Width(right.Text) - lipgloss.Width(controls.Text) - padding
	title := " ◇ " + w.Title
	style := lipgloss.NewStyle().Foreground(palette.Text).Background(frame.face())
	if w.Focused {
		title = " ◆ " + w.Title
		style = style.Bold(true)
	}
	return Row(0,
		left,
		Block{
			Text:    style.Render(fit(title, titleWidth)),
			Targets: []Target{{ID: TitleBar, Area: image.Rect(0, 0, titleWidth, 1)}},
		},
		controls,
		Text(style.Render(strings.Repeat(" ", padding))),
		right,
	)
}

func drawControl(palette theme.Palette, id, symbol string, face color.Color, width int) Block {
	style := lipgloss.NewStyle().Foreground(palette.Ink).Background(face).Bold(true)
	return Block{
		Text:    style.Render(lipgloss.PlaceHorizontal(width, lipgloss.Center, symbol)),
		Targets: []Target{{ID: id, Area: image.Rect(0, 0, width, 1)}},
	}
}

func (w Window) controlWidth() int {
	const roomy = 60
	if w.Size.X < roomy {
		return controlWidth
	}
	return wideControl
}

func (w Window) drawControls(palette theme.Palette) Block {
	control := func(id, symbol string, face color.Color) Block {
		drawn := drawControl(palette, id, symbol, face, w.controlWidth())
		// The frame above belongs to the button too, because one row is hard to click.
		drawn.Targets[0].Area.Min.Y--
		return drawn
	}
	tip := Text("")
	if w.HasTip {
		tip = control(TipButton, "i", palette.Structure)
	}
	if w.Controls == NoControls {
		return tip
	}
	closing := control(CloseButton, "x", palette.Controls.Close)
	if w.Controls == OnlyClose {
		return Row(0, tip, closing)
	}
	return Row(0,
		tip,
		control(MinimizeButton, "-", palette.Controls.Minimize),
		control(MaximizeButton, "+", palette.Controls.Maximize),
		closing,
	)
}
