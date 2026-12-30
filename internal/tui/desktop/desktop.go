// Package desktop arranges windows and routes the mouse to them.
package desktop

import (
	"image"
	"slices"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// Content draws the inside of a window.
type Content func(palette theme.Palette, size image.Point, focused bool) widget.Block

type state int

const (
	closed state = iota
	open
	minimized
)

type Window struct {
	ID    string
	Title string
	// HasTip is optional and may change with the focus inside the window.
	HasTip  func() bool
	Area    image.Rectangle
	Content Content
	// Footer is optional, as the one of a widget.Window.
	Footer func(width int) string
	// Header is optional, and draws what is part of the title bar. It may be empty.
	Header func(palette theme.Palette, width int) widget.Block
	// IsTall is optional, as the one of a widget.Window.
	IsTall func() bool

	state     state
	maximized bool
	arranged  *placement // by the user, so a new size of the terminal keeps it
	origin    placement  // where it grows from and returns to
	motion    motion.Area
}

// A window that is closing or minimizing is still drawn until it arrives.
func (w *Window) isVisible() bool { return w.state == open || w.motion.IsMoving() }

// Desktop keeps its windows from the bottom to the top. The top one has the focus.
type Desktop struct {
	size     image.Point
	windows  []*Window
	animated bool
	drag     *drag
	// Dock is where a minimized window goes. Without it, that is the taskbar.
	Dock func(id string) image.Rectangle
}

// New returns a desktop with every window closed.
func New(animated bool, windows ...*Window) *Desktop {
	return &Desktop{animated: animated, windows: windows}
}

// Animate turns the animations on or off.
func (d *Desktop) Animate(isOn bool) { d.animated = isOn }

func (d *Desktop) Resize(size image.Point) { d.size = size }

// Place suggests an area for a window. One that the user arranged keeps its part of the
// desktop, unless the suggestion is the whole desktop, where no space can be wasted.
func (d *Desktop) Place(id string, area image.Rectangle) {
	window := d.find(id)
	if window == nil {
		return
	}
	if window.arranged != nil && area != (image.Rectangle{Max: d.size}) {
		area = window.arranged.on(d.size)
	}
	d.place(window, area)
}

func (d *Desktop) place(window *Window, area image.Rectangle) {
	window.Area = inside(area, d.size)
	if window.state == open {
		window.motion.JumpTo(d.fullArea(window))
	}
}

func inside(area image.Rectangle, size image.Point) image.Rectangle {
	area.Max.X = min(area.Max.X, area.Min.X+size.X)
	area.Max.Y = min(area.Max.Y, area.Min.Y+size.Y)
	overflow := image.Pt(max(0, area.Max.X-size.X), max(0, area.Max.Y-size.Y))
	area = area.Sub(overflow)
	return area.Add(image.Pt(max(0, -area.Min.X), max(0, -area.Min.Y)))
}

func (d *Desktop) find(id string) *Window {
	i := slices.IndexFunc(d.windows, func(w *Window) bool { return w.ID == id })
	if i < 0 {
		return nil
	}
	return d.windows[i]
}

func (d *Desktop) fullArea(window *Window) image.Rectangle {
	if window.maximized {
		return image.Rectangle{Max: d.size}
	}
	return window.Area
}

// Focused returns the ID of the window that takes the input, or "" when none is
// open.
func (d *Desktop) Focused() string {
	if window := d.top(); window != nil {
		return window.ID
	}
	return ""
}

// IsRunning tells whether a window is open or minimized.
func (d *Desktop) IsRunning(id string) bool {
	window := d.find(id)
	return window != nil && window.state != closed
}

func (d *Desktop) top() *Window {
	for _, window := range slices.Backward(d.windows) {
		if window.state == open {
			return window
		}
	}
	return nil
}

func (d *Desktop) raise(window *Window) {
	i := slices.Index(d.windows, window)
	d.windows = append(slices.Delete(d.windows, i, i+1), window)
}

// Open brings a window to the top. A closed one grows from the origin.
func (d *Desktop) Open(id string, origin image.Rectangle) {
	window := d.find(id)
	if window == nil {
		return
	}
	if window.state == closed {
		window.origin = placement{origin, d.size}
		window.motion.JumpTo(origin)
	}
	d.show(window)
}

func (d *Desktop) show(window *Window) {
	d.raise(window)
	window.state = open
	d.move(window, d.fullArea(window))
}

func (d *Desktop) move(window *Window, area image.Rectangle) {
	if !d.animated {
		window.motion.JumpTo(area)
		return
	}
	window.motion.MoveTo(area)
}

// FocusNext brings the window at the bottom to the top, even a minimized one.
func (d *Desktop) FocusNext() {
	for _, window := range d.windows {
		if window.state != closed {
			d.show(window)
			return
		}
	}
}

// IsEmpty tells whether no window is open or minimized.
func (d *Desktop) IsEmpty() bool {
	return !slices.ContainsFunc(d.windows, func(window *Window) bool { return window.state != closed })
}

// IsCovered tells whether a window hides everything behind it.
func (d *Desktop) IsCovered() bool {
	window := d.top()
	return window != nil && !window.motion.IsMoving() && d.fullArea(window) == image.Rectangle{Max: d.size}
}

func (d *Desktop) Minimize() {
	window := d.top()
	if window == nil {
		return
	}
	window.state = minimized
	dock := image.Rect(0, d.size.Y, window.Area.Dx()/4, d.size.Y+1)
	if d.Dock != nil {
		dock = d.Dock(window.ID)
	}
	d.leave(window, dock)
}

func (d *Desktop) Maximize() {
	if window := d.top(); window != nil {
		window.maximized = !window.maximized
		d.move(window, d.fullArea(window))
	}
}

func (d *Desktop) Close() {
	if window := d.top(); window != nil {
		window.state, window.maximized = closed, false
		d.leave(window, window.origin.on(d.size))
	}
}

func (d *Desktop) leave(window *Window, area image.Rectangle) {
	if !d.animated {
		window.motion.JumpTo(area)
		return
	}
	window.motion.LeaveTo(area)
}

// Rename changes the title of a window.
func (d *Desktop) Rename(id, title string) {
	if window := d.find(id); window != nil {
		window.Title = title
	}
}

// Dismiss closes a window whose content does not exist anymore.
func (d *Desktop) Dismiss(id string) {
	if window := d.find(id); window != nil && window.state != closed {
		window.state, window.maximized = closed, false
		window.motion.JumpTo(window.origin.on(d.size))
	}
}

func (d *Desktop) IsMoving() bool {
	return slices.ContainsFunc(d.windows, func(w *Window) bool { return w.motion.IsMoving() })
}

// Step advances the animations by one frame, and tells whether there is something new to see.
func (d *Desktop) Step() (hasMoved bool) {
	for _, window := range d.windows {
		hasMoved = window.motion.Step() || hasMoved
	}
	return hasMoved
}

// Click focuses the window at a point and handles its frame. The target is empty
// unless it belongs to the content of the window.
func (d *Desktop) Click(palette theme.Palette, point image.Point, double bool) (target widget.Target, hit bool) {
	for _, window := range slices.Backward(d.windows) {
		if window.state != open {
			continue
		}
		block, area := d.draw(palette, window, false)
		if !point.In(area) {
			continue
		}
		d.raise(window)
		target, _ = widget.Placed{Block: block, Area: area}.TargetAt(point)
		if target.ID == widget.TitleBar && double {
			d.Maximize()
			return widget.Target{}, true
		}
		if d.control(target.ID) || d.startDrag(target.ID, point) {
			return widget.Target{}, true
		}
		return target, true
	}
	return widget.Target{}, false
}

// Find returns a target of the window under a point, even one below others.
func (d *Desktop) Find(palette theme.Palette, id string, point image.Point) (widget.Target, bool) {
	for _, window := range slices.Backward(d.windows) {
		if window.state != open {
			continue
		}
		block, area := d.draw(palette, window, false)
		if point.In(area) {
			return widget.Placed{Block: block, Area: area}.Find(id, point)
		}
	}
	return widget.Target{}, false
}

func (d *Desktop) control(target string) (handled bool) {
	actions := map[string]func(){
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

// Draw returns the visible windows from the bottom to the top. None looks focused
// when the desktop is not active, such as behind a dialog.
func (d *Desktop) Draw(palette theme.Palette, active bool) []widget.Placed {
	var drawn []widget.Placed
	for _, window := range d.windows {
		if !window.isVisible() {
			continue
		}
		block, area := d.draw(palette, window, active && window == d.top())
		drawn = append(drawn, widget.Placed{Block: block, Area: area})
	}
	return drawn
}

func (d *Desktop) draw(palette theme.Palette, window *Window, focused bool) (widget.Block, image.Rectangle) {
	area := window.motion.Current()
	frame := widget.Window{
		Title: window.Title, Size: area.Size(), Focused: focused, HasTip: window.HasTip != nil && window.HasTip(), Footer: window.Footer,
	}

	// Drawn for the full size and then cut, so the text does not move around while
	// the window grows.
	full := widget.Window{Size: d.fullArea(window).Size(), Footer: window.Footer, IsTall: window.IsTall != nil && window.IsTall()}
	if window.Header != nil {
		full.Header = window.Header(palette, full.HeaderWidth())
	}
	frame.Header, frame.IsTall = full.Header, full.IsTall
	content := window.Content(palette, full.ContentSize(), focused)
	if window.motion.IsMoving() {
		content = widget.CutColumns(content, frame.ContentSize().X)
	}
	block := frame.Draw(palette, content)
	area.Max.Y = area.Min.Y + lipgloss.Height(block.Text)
	return block, area
}
