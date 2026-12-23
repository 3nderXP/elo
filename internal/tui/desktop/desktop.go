// Package desktop arranges windows over a landscape and routes the mouse to them.
package desktop

import (
	"image"
	"slices"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// Content draws the inside of a window.
type Content func(palette theme.Palette, size image.Point, focused bool) widget.Block

type Window struct {
	ID      string
	Title   string
	Area    image.Rectangle
	Content Content

	minimized bool
	maximized bool
	closed    bool
}

// Desktop keeps its windows from the bottom to the top. The top one has the focus.
type Desktop struct {
	size    image.Point
	windows []*Window
}

func New(windows ...*Window) *Desktop {
	return &Desktop{windows: windows}
}

func (d *Desktop) Resize(size image.Point) { d.size = size }

// Place moves a window. Areas outside the desktop are brought inside.
func (d *Desktop) Place(id string, area image.Rectangle) {
	for _, window := range d.windows {
		if window.ID == id {
			window.Area = inside(area, d.size)
		}
	}
}

func inside(area image.Rectangle, size image.Point) image.Rectangle {
	area.Max.X = min(area.Max.X, area.Min.X+size.X)
	area.Max.Y = min(area.Max.Y, area.Min.Y+size.Y)
	overflow := image.Pt(max(0, area.Max.X-size.X), max(0, area.Max.Y-size.Y))
	area = area.Sub(overflow)
	return area.Add(image.Pt(max(0, -area.Min.X), max(0, -area.Min.Y)))
}

// Focused returns the ID of the focused window, or "" when all are closed.
func (d *Desktop) Focused() string {
	if window := d.top(); window != nil {
		return window.ID
	}
	return ""
}

func (d *Desktop) top() *Window {
	for _, window := range slices.Backward(d.windows) {
		if !window.closed {
			return window
		}
	}
	return nil
}

func (d *Desktop) Focus(id string) {
	i := slices.IndexFunc(d.windows, func(w *Window) bool { return w.ID == id })
	if i < 0 {
		return
	}
	window := d.windows[i]
	d.windows = append(slices.Delete(d.windows, i, i+1), window)
}

// Open brings a window to the top, even if it was closed or minimized.
func (d *Desktop) Open(id string) {
	d.Focus(id)
	if i := slices.IndexFunc(d.windows, func(w *Window) bool { return w.ID == id }); i >= 0 {
		d.windows[i].closed, d.windows[i].minimized = false, false
	}
}

// FocusNext brings the window at the bottom to the top.
func (d *Desktop) FocusNext() {
	for _, window := range d.windows {
		if !window.closed {
			d.Focus(window.ID)
			return
		}
	}
}

func (d *Desktop) Minimize() {
	if window := d.top(); window != nil {
		window.minimized = !window.minimized
	}
}

func (d *Desktop) Maximize() {
	if window := d.top(); window != nil {
		window.maximized = !window.maximized
		window.minimized = false
	}
}

func (d *Desktop) Close() {
	if window := d.top(); window != nil {
		window.closed = true
	}
}

// Restore opens every window again in its original size.
func (d *Desktop) Restore() {
	for _, window := range d.windows {
		window.minimized, window.maximized, window.closed = false, false, false
	}
}

// Click focuses the window at a point. It handles the title bar and returns any
// other target, which belongs to the content of the window.
func (d *Desktop) Click(palette theme.Palette, point image.Point) (target widget.Target, hit bool) {
	for _, window := range slices.Backward(d.windows) {
		if window.closed {
			continue
		}
		block, area := d.draw(palette, window)
		if !point.In(area) {
			continue
		}
		d.Focus(window.ID)
		target, hit = block.TargetAt(point.Sub(area.Min))
		return target, hit && !d.control(target.ID)
	}
	return widget.Target{}, false
}

func (d *Desktop) control(target string) (handled bool) {
	actions := map[string]func(){
		widget.TitleBar:       func() {},
		widget.MinimizeButton: d.Minimize,
		widget.MaximizeButton: d.Maximize,
		widget.CloseButton:    d.Close,
	}
	action, handled := actions[target]
	if handled {
		action()
	}
	return handled
}

// Layers returns the open windows, ready to be placed over the background.
func (d *Desktop) Layers(palette theme.Palette) []*lipgloss.Layer {
	var layers []*lipgloss.Layer
	for _, window := range d.windows {
		if window.closed {
			continue
		}
		block, area := d.draw(palette, window)
		layers = append(layers, lipgloss.NewLayer(block.Text).X(area.Min.X).Y(area.Min.Y))
	}
	return layers
}

func (d *Desktop) draw(palette theme.Palette, window *Window) (widget.Block, image.Rectangle) {
	area := window.Area
	if window.maximized {
		area = image.Rectangle{Max: d.size}
	}
	focused := window == d.top()
	frame := widget.Window{Title: window.Title, Size: area.Size(), Focused: focused, Minimized: window.minimized}

	var content widget.Block
	if !window.minimized {
		content = window.Content(palette, frame.ContentSize(), focused)
	}
	block := frame.Draw(palette, content)
	area.Max.Y = area.Min.Y + lipgloss.Height(block.Text)
	return block, area
}
