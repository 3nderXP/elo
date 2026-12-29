package concept

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// bitmap is pixel art. A cell of the terminal shows two pixels, one above the other, which
// makes them almost square. What has no color is transparent.
type bitmap struct {
	size   image.Point
	pixels map[image.Point]color.Color
	// drawn keeps the text for each surface, because making it takes most of a frame.
	drawn map[color.Color]string
}

func newBitmap(size image.Point) bitmap {
	return bitmap{size: size, pixels: map[image.Point]color.Color{}, drawn: map[color.Color]string{}}
}

// paintArt reads one letter for each pixel.
func paintArt(rows []string, colors map[rune]color.Color) bitmap {
	drawn := newBitmap(image.Pt(len(rows[0]), len(rows)))
	for y, row := range rows {
		for x, letter := range row {
			if ink, isInk := colors[letter]; isInk {
				drawn.pixels[image.Pt(x, y)] = ink
			}
		}
	}
	return drawn
}

// copyOf has the pixels of an icon, sharp, each one with the size of the scale. The image may
// be larger than its art.
func copyOf(source image.Image, scale int) bitmap {
	bounds := source.Bounds()
	side := iconSide * scale
	drawn := newBitmap(image.Pt(side, side))
	for y := range side {
		for x := range side {
			ink := source.At(bounds.Min.X+(2*x+1)*bounds.Dx()/(2*side), bounds.Min.Y+(2*y+1)*bounds.Dy()/(2*side))
			if _, _, _, alpha := ink.RGBA(); alpha > 0 {
				drawn.pixels[image.Pt(x, y)] = ink
			}
		}
	}
	return drawn
}

func (b bitmap) cells() image.Point { return image.Pt(b.size.X, (b.size.Y+1)/2) }

func (b bitmap) at(x, y int, behind color.Color) color.Color {
	if ink, isInk := b.pixels[image.Pt(x, y)]; isInk {
		return ink
	}
	return behind
}

// over draws the art on a surface of one color.
func (b bitmap) over(background color.Color) string {
	if text, isDrawn := b.drawn[background]; isDrawn {
		return text
	}
	lines := make([]string, b.cells().Y)
	for y := range lines {
		var line strings.Builder
		for x := range b.size.X {
			upper, lower := b.at(x, 2*y, background), b.at(x, 2*y+1, background)
			line.WriteString(lipgloss.NewStyle().Foreground(upper).Background(lower).Render("▀"))
		}
		lines[y] = line.String()
	}
	b.drawn[background] = strings.Join(lines, "\n")
	return b.drawn[background]
}

// stamp draws the art on the landscape, which shows through what is transparent.
func (b bitmap) stamp(canvas *lipgloss.Canvas, corner image.Point) {
	for y := range b.cells().Y {
		for x := range b.size.X {
			place := corner.Add(image.Pt(x, y))
			if !place.In(canvas.Bounds()) {
				continue
			}
			behind := canvas.CellAt(place.X, place.Y)
			upper, lower := b.at(x, 2*y, behind.Style.Fg), b.at(x, 2*y+1, behind.Style.Bg)
			if upper == behind.Style.Fg && lower == behind.Style.Bg {
				continue
			}
			canvas.SetCell(place.X, place.Y, &uv.Cell{Content: "▀", Width: 1, Style: uv.Style{Fg: upper, Bg: lower}})
		}
	}
}
