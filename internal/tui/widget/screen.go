package widget

import (
	"image"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// Placed is a block at its place on the screen.
type Placed struct {
	Block Block
	Area  image.Rectangle
}

// Compose draws blocks over a background, the last one on top. The background is
// already made of cells, because reading its text again for every frame would take
// longer than the frame. A layer of Lip Gloss would also measure each text for nothing.
func Compose(size image.Point, background *lipgloss.Canvas, blocks ...Placed) string {
	canvas := lipgloss.NewCanvas(size.X, size.Y)
	if background != nil {
		background.Draw(canvas, canvas.Bounds())
	}
	for _, placed := range blocks {
		uv.NewStyledString(placed.Block.Text).Draw(canvas, placed.Area)
	}
	return canvas.Render()
}
