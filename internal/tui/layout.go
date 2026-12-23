package tui

import "image"

const (
	instancesWindow = "instances"
	statusWindow    = "status"
)

// windows lists the windows in the order of the taskbar.
var windows = []string{instancesWindow, statusWindow}

// layout puts the windows in the middle, each a little apart from the others so
// that all of them can be reached with the mouse.
func layout(desktop image.Point) map[string]image.Rectangle {
	return map[string]image.Rectangle{
		instancesWindow: centered(desktop, image.Pt(78, 20)).Add(image.Pt(-1, 0)),
		statusWindow:    centered(desktop, image.Pt(74, 19)).Add(image.Pt(3, 2)),
	}
}

func centered(space, size image.Point) image.Rectangle {
	corner := space.Sub(size).Div(2)
	return image.Rectangle{Min: corner, Max: corner.Add(size)}
}
