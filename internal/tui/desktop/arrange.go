package desktop

import (
	"image"

	"github.com/3nderXP/elo/internal/tui/widget"
)

// smallest is the size at which a window still shows its controls and some content.
var smallest = image.Pt(32, 9)

// placement is an area of a desktop, with the size that the desktop had. The original is kept,
// so a terminal that shrinks and grows again gives back exactly the same area.
type placement struct {
	area    image.Rectangle
	desktop image.Point
}

// on returns the same part of a desktop of another size, where a window still shows its controls.
func (p placement) on(size image.Point) image.Rectangle {
	if p.desktop.X == 0 || p.desktop.Y == 0 {
		return p.area
	}
	scaled := func(point image.Point) image.Point {
		return image.Pt(point.X*size.X/p.desktop.X, point.Y*size.Y/p.desktop.Y)
	}
	area := image.Rectangle{Min: scaled(p.area.Min), Max: scaled(p.area.Max)}
	area.Max.X = max(area.Max.X, area.Min.X+min(smallest.X, p.area.Dx()))
	area.Max.Y = max(area.Max.Y, area.Min.Y+min(smallest.Y, p.area.Dy()))
	return area
}

// edges tells which sides of a window follow the mouse. All of them move it.
type edges struct {
	left, top, right, bottom bool
}

func edgesAt(area image.Rectangle, point image.Point) edges {
	return edges{
		left:   point.X == area.Min.X,
		top:    point.Y == area.Min.Y,
		right:  point.X == area.Max.X-1,
		bottom: point.Y == area.Max.Y-1,
	}
}

type drag struct {
	window *Window
	edges  edges
	start  image.Point
	area   image.Rectangle // before the drag
}

func (d *Desktop) startDrag(target string, point image.Point) (started bool) {
	window := d.top()
	if window.maximized {
		return false
	}
	taken := edgesAt(window.Area, point)
	if target == widget.TitleBar {
		taken = edges{left: true, top: true, right: true, bottom: true}
	}
	if taken == (edges{}) {
		return false
	}
	d.drag = &drag{window: window, edges: taken, start: point, area: window.Area}
	return true
}

// Drag moves or resizes the window taken by the last click, until Drop.
func (d *Desktop) Drag(point image.Point) {
	if d.drag != nil {
		d.arrange(d.drag.window, stretch(d.drag.area, d.drag.edges, point.Sub(d.drag.start)))
	}
}

// IsDragging tells whether the mouse holds a window.
func (d *Desktop) IsDragging() bool { return d.drag != nil }

func (d *Desktop) Drop() { d.drag = nil }

// Move and Resize are what the keyboard does instead of dragging.
func (d *Desktop) Move(offset image.Point) {
	if window := d.top(); window != nil && !window.maximized {
		d.arrange(window, window.Area.Add(offset))
	}
}

func (d *Desktop) ResizeWindow(offset image.Point) {
	if window := d.top(); window != nil && !window.maximized {
		d.arrange(window, stretch(window.Area, edges{right: true, bottom: true}, offset))
	}
}

func (d *Desktop) arrange(window *Window, area image.Rectangle) {
	d.place(window, area)
	window.arranged = &placement{window.Area, d.size}
}

func stretch(area image.Rectangle, taken edges, offset image.Point) image.Rectangle {
	if taken == (edges{left: true, top: true, right: true, bottom: true}) {
		return area.Add(offset)
	}
	if taken.left {
		area.Min.X = min(area.Min.X+offset.X, area.Max.X-smallest.X)
	}
	if taken.right {
		area.Max.X = max(area.Max.X+offset.X, area.Min.X+smallest.X)
	}
	if taken.top {
		area.Min.Y = min(area.Min.Y+offset.Y, area.Max.Y-smallest.Y)
	}
	if taken.bottom {
		area.Max.Y = max(area.Max.Y+offset.Y, area.Min.Y+smallest.Y)
	}
	return area
}
