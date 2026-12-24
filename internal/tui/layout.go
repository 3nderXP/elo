package tui

import "image"

const (
	instancesWindow = "instances"
	instanceWindow  = "instance"
	browserWindow   = "browser"
	statusWindow    = "status"
)

// windows lists the windows in the order of the taskbar.
var windows = []string{instancesWindow, instanceWindow, browserWindow, statusWindow}

// layout puts the windows in the middle, each a little apart from the others so
// that all of them can be reached with the mouse. Windows to work in cover almost
// everything.
func layout(desktop image.Point) map[string]image.Rectangle {
	return map[string]image.Rectangle{
		instancesWindow: centered(desktop, image.Pt(78, 20)).Add(image.Pt(-1, 0)),
		statusWindow:    centered(desktop, image.Pt(74, 19)).Add(image.Pt(3, 2)),
		instanceWindow:  centered(desktop, almostAll(desktop)),
		browserWindow:   centered(desktop, almostAll(desktop)).Add(image.Pt(2, 1)),
	}
}

// almostAll leaves a margin that grows with the screen, and a small one where every
// column counts.
func almostAll(desktop image.Point) image.Point {
	const cramped = 100
	if desktop.X < cramped {
		return desktop.Sub(image.Pt(4, 2))
	}
	return desktop.Sub(image.Pt(desktop.X/6, desktop.Y/6))
}

func centered(space, size image.Point) image.Rectangle {
	corner := space.Sub(size).Div(2)
	return image.Rectangle{Min: corner, Max: corner.Add(size)}
}
