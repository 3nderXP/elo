package tui

import (
	"image"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// panel is the content of a window of the desktop.
type panel interface {
	draw(palette theme.Palette, size image.Point, focused bool) widget.Block
	press(key string) response
	click(target widget.Target) response
	show(data loaded)
}
