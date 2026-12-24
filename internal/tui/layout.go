package tui

import "image"

// programWindow is the window where all the pages are.
const programWindow = "elo"

// windowArea puts the window in the middle with a margin that grows with the screen. Where
// every column counts, there is none.
func windowArea(desktop image.Point) image.Rectangle {
	const cramped, margins = 100, 10
	if desktop.X < cramped {
		return image.Rectangle{Max: desktop}
	}
	return centered(desktop, desktop.Sub(image.Pt(desktop.X/margins, desktop.Y/margins)))
}

func centered(space, size image.Point) image.Rectangle {
	corner := space.Sub(size).Div(2)
	return image.Rectangle{Min: corner, Max: corner.Add(size)}
}
