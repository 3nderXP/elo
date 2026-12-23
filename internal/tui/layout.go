package tui

import "image"

const (
	menuWindow      = "menu"
	instancesWindow = "instances"
	statusWindow    = "status"
)

var (
	menuArea = image.Rect(2, 1, 44, 19)
	// From this size on, every window fits side by side.
	spacious = image.Pt(104, 29)
	// Wider tables only add empty space between the columns.
	widestWindow = 92
)

func layout(size image.Point) map[string]image.Rectangle {
	if size.X < spacious.X || size.Y < spacious.Y {
		over := image.Rect(6, 2, min(size.X-2, 6+widestWindow), size.Y-1)
		return map[string]image.Rectangle{menuWindow: menuArea, instancesWindow: over, statusWindow: over}
	}
	left, right := menuArea.Max.X+2, min(size.X-2, menuArea.Max.X+2+widestWindow)
	middle := size.Y / 2
	return map[string]image.Rectangle{
		menuWindow:      menuArea,
		instancesWindow: image.Rect(left, 1, right, middle),
		statusWindow:    image.Rect(left, middle+1, right, size.Y-1),
	}
}
