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
	// Header is optional, for what is part of the title bar, such as tabs. It has the width of
	// HeaderWidth.
	Header Block
	// IsTall gives the title bar one more row, so what is in it is in its middle.
	IsTall bool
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
	size := w.Size.Sub(image.Pt(2*(frameWidth+padding), w.rowsAbove()+w.rowsBelow()))
	return image.Pt(max(0, size.X), max(0, size.Y))
}

// HeaderWidth is all that is between the sides of the frame.
func (w Window) HeaderWidth() int { return max(0, w.Size.X-2*frameWidth) }

// Around returns the window with the size that it needs for its content.
func (w Window) Around(content image.Point) Window {
	w.Size = content.Add(image.Pt(2*(frameWidth+padding), w.rowsAbove()+cornerHeight))
	if w.Footer == nil {
		w.Size = WindowSize(content)
	}
	return w
}

func (w Window) hasHeader() bool { return w.Header.Text != "" }

func (w Window) rowsAbove() int {
	rows := frameTop
	if w.IsTall {
		rows++
	}
	if w.hasHeader() {
		rows += lipgloss.Height(w.Header.Text)
	}
	return rows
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
	return Stack(w.drawBar(palette, frame), frame.body(content, w.ContentSize().Y), below)
}

func (w Window) drawFooter(palette theme.Palette, frame frame) Block {
	style := lipgloss.NewStyle().Foreground(palette.Text).Background(frame.face())
	left, right := frame.besideFooter()
	width := max(0, w.Size.X-lipgloss.Width(left.Text)-lipgloss.Width(right.Text)-2*padding)
	line := paint(w.Footer(width), image.Pt(width, 1), palette.Text, frame.face())
	margin := Text(style.Render(strings.Repeat(" ", padding)))
	return Row(0, left, margin, Text(line), margin, right)
}

// drawBar has the top of the frame, the title, and what is part of it.
func (w Window) drawBar(palette theme.Palette, frame frame) Block {
	controls := w.controls(palette)
	rows := []Block{frame.top(controls), w.drawTitle(palette, frame, controls)}
	if w.IsTall {
		behind := palette.Panel
		if w.hasHeader() {
			behind = frame.face()
		}
		rows = append(rows, frame.bottomOfBar(controls, behind))
	}
	if w.hasHeader() {
		rows = append(rows, w.drawHeader(palette, frame))
	}
	return Stack(rows...)
}

func (w Window) drawTitle(palette theme.Palette, frame frame, controls []control) Block {
	left, right := frame.besideTitle()
	titleWidth := w.Size.X - lipgloss.Width(left.Text) - lipgloss.Width(right.Text) - controlsWidth(controls) - padding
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
		w.drawControls(palette, controls),
		Text(style.Render(strings.Repeat(" ", padding))),
		right,
	)
}

// drawHeader is cut while the window grows, as the content is.
func (w Window) drawHeader(palette theme.Palette, frame frame) Block {
	size := image.Pt(w.HeaderWidth(), lipgloss.Height(w.Header.Text))
	left, right := frame.sides(size.Y)
	header := CutColumns(w.Header, size.X)
	header.Text = paint(header.Text, size, palette.Text, frame.face())
	return Row(0, left, header, right)
}

// control is a button of the title bar. It stands out of the bar, and the frame goes around it, so
// what can be clicked is what is drawn.
type control struct {
	id     string
	symbol string
	face   color.Color
	width  int
}

func controlsWidth(controls []control) int {
	total := 0
	for _, one := range controls {
		total += one.width
	}
	return total
}

// controls are the ones that fit, because a window starts smaller than them when it opens.
func (w Window) controls(palette theme.Palette) []control {
	const roomy = 60
	width := wideControl
	if w.Size.X < roomy {
		width = controlWidth
	}
	var shown []control
	if w.HasTip {
		shown = append(shown, control{TipButton, "i", palette.Structure, width})
	}
	if w.Controls == AllControls {
		shown = append(shown, control{MinimizeButton, "-", palette.Controls.Minimize, width}, control{MaximizeButton, "+", palette.Controls.Maximize, width})
	}
	if w.Controls != NoControls {
		shown = append(shown, control{CloseButton, "x", palette.Controls.Close, width})
	}
	fitting := max(0, w.Size.X-2*cornerWidth-padding) / width
	return shown[max(0, len(shown)-fitting):]
}

// drawControls has the symbols. The targets also have the rows of the frame that the buttons take.
func (w Window) drawControls(palette theme.Palette, controls []control) Block {
	blocks := []Block{Text("")}
	for _, one := range controls {
		drawn := drawControl(palette, one)
		drawn.Targets[0].Area.Min.Y--
		if w.IsTall {
			drawn.Targets[0].Area.Max.Y++
		}
		blocks = append(blocks, drawn)
	}
	return Row(0, blocks...)
}

func drawControl(palette theme.Palette, shown control) Block {
	style := lipgloss.NewStyle().Foreground(palette.Ink).Background(shown.face).Bold(true)
	return Block{
		Text:    style.Render(lipgloss.PlaceHorizontal(shown.width, lipgloss.Center, shown.symbol)),
		Targets: []Target{{ID: shown.id, Area: image.Rect(0, 0, shown.width, 1)}},
	}
}
