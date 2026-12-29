package widget

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// Placed is a block at its place on the screen.
type Placed struct {
	Block Block
	Area  image.Rectangle
}

// TargetAt returns the topmost target at a point of the screen.
func (p Placed) TargetAt(point image.Point) (Target, bool) {
	target, found := p.Block.TargetAt(point.Sub(p.Area.Min))
	return target.MovedBy(p.Area.Min), found
}

// Find returns the target with an identity at a point of the screen.
func (p Placed) Find(id string, point image.Point) (Target, bool) {
	target, found := p.Block.Find(id, point.Sub(p.Area.Min))
	return target.MovedBy(p.Area.Min), found
}

// Compose draws blocks over a background, the last one on top. The background is
// already made of cells, because reading its text again for every frame would take
// longer than the frame. A layer of Lip Gloss would also measure each text for nothing.
func Compose(size image.Point, background *lipgloss.Canvas, lit image.Rectangle, blocks ...Placed) string {
	return Arrange(size, background, lit, blocks...).Render()
}

// Arrange is a screen that is still made of cells, for who changes something in it.
func Arrange(size image.Point, background *lipgloss.Canvas, lit image.Rectangle, blocks ...Placed) *lipgloss.Canvas {
	canvas := lipgloss.NewCanvas(size.X, size.Y)
	if background != nil {
		background.Draw(canvas, canvas.Bounds())
	}
	for _, placed := range blocks {
		uv.NewStyledString(placed.Block.Text).Draw(canvas, placed.Area)
	}
	light(canvas, lit)
	return canvas
}

// light makes an area brighter, whatever it has. Widgets do not have to know where the
// mouse is.
func light(canvas *lipgloss.Canvas, area image.Rectangle) {
	area = area.Intersect(canvas.Bounds())
	for y := area.Min.Y; y < area.Max.Y; y++ {
		outside := map[int]string{area.Min.Y: "▄", area.Max.Y - 1: "▀"}[y]
		for x := area.Min.X; x < area.Max.X; x++ {
			lightCell(canvas.CellAt(x, y), outside)
		}
	}
}

// lightCell leaves out the other half of an edge, which is what is around the area.
func lightCell(cell *uv.Cell, edge string) {
	if cell == nil {
		return
	}
	if cell.Content != edge {
		cell.Style.Bg = brighter(cell.Style.Bg)
	}
	if isBlock(cell.Content) {
		cell.Style.Fg = brighter(cell.Style.Fg)
	}
}

// isBlock tells whether a cell is a drawing, whose two colors are both its surface.
func isBlock(content string) bool { return content >= "▀" && content <= "▟" }

// brighter keeps the colors of a terminal with few of them, which it cannot mix.
func brighter(original color.Color) color.Color {
	mixed, isMixable := original.(color.RGBA)
	if !isMixable {
		return original
	}
	const share = 7
	mix := func(channel uint8) uint8 { return channel + (255-channel)/share }
	return color.RGBA{R: mix(mixed.R), G: mix(mixed.G), B: mix(mixed.B), A: mixed.A}
}
