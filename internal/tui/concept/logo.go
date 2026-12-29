package concept

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"golang.org/x/image/draw"

	"github.com/3nderXP/elo/assets/branding"
	"github.com/3nderXP/elo/internal/tui/picture"
)

// The sign is the one of the project: the chest with Tux inside, and Tux behind the first letter.
// Where it would be too small to be recognized, there are only the letters.
var (
	signArt    = sync.OnceValue(func() image.Image { return trimmed(branding.Sign) })
	lettersArt = sync.OnceValue(func() image.Image { return trimmed(branding.Logo) })
)

// trimmed leaves out the transparent margins.
func trimmed(file []byte) image.Image {
	art, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	var used image.Rectangle
	bounds := art.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, alpha := art.At(x, y).RGBA(); alpha > 0 {
				used = used.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	cut := image.NewRGBA(image.Rectangle{Max: used.Size()})
	draw.Draw(cut, cut.Bounds(), art, used.Min, draw.Src)
	return cut
}

// plainSign has no words below the letters, which are only noise in few pixels.
var plainSign = sync.OnceValue(func() image.Image {
	plain := image.NewRGBA(signArt().Bounds())
	draw.Draw(plain, plain.Bounds(), signArt(), image.Point{}, draw.Src)
	size := plain.Bounds().Size()
	words := image.Rect(size.X*345/1000, size.Y*770/1000, size.X*905/1000, size.Y*895/1000)
	for x := words.Min.X; x < words.Max.X; x++ {
		// The plank at the left of the words goes on below them.
		for y := words.Min.Y; y < words.Max.Y; y++ {
			plain.Set(x, y, plain.At(words.Min.X-1-(x-words.Min.X)%8, y))
		}
	}
	return plain
})

// logo is the art for a height, with the cells that it takes.
type logo struct {
	name  string
	art   image.Image
	cells image.Point
}

const (
	leastSign    = 14 // rows of the sign in blocks, below which nobody recognizes it
	leastWords   = 17 // and below which nobody can read its words
	leastLetters = 6
	mostLogo     = 18
)

// logoFor is empty where there is no space for any.
func (c *Concept) logoFor(space image.Point) logo {
	sign, letters := logo{name: "sign", art: signArt()}, logo{name: "letters", art: lettersArt()}
	least := leastSign
	if c.gallery.isOpen() {
		least = leastLetters
	}
	fitted := sign.in(space)
	if !c.gallery.isOpen() && fitted.cells.Y < leastWords {
		fitted.name, fitted.art = "plain", plainSign()
	}
	if fitted.cells.Y >= least {
		return fitted
	}
	if fitted := letters.in(space); fitted.cells.Y >= leastLetters {
		return fitted
	}
	return logo{}
}

// in fits the logo in a space. A cell is twice as tall as it is wide.
func (l logo) in(space image.Point) logo {
	size := l.art.Bounds().Size()
	rows := min(space.Y, mostLogo, space.X*size.Y/(2*size.X))
	l.cells = image.Pt(2*rows*size.X/size.Y, rows)
	return l
}

// mosaic is a picture in quarters of a cell, for the terminals that show none.
type mosaic struct {
	cells  image.Point
	pixels *image.NRGBA
}

func newMosaic(art image.Image, cells image.Point) mosaic {
	size := image.Rect(0, 0, 2*cells.X, 2*cells.Y)
	scaled := image.NewRGBA(size)
	draw.CatmullRom.Scale(scaled, size, art, art.Bounds(), draw.Src, nil)
	pixels := image.NewNRGBA(size)
	draw.Draw(pixels, size, scaled, image.Point{}, draw.Src)
	return mosaic{cells, sharpened(pixels)}
}

// sharpened brings back the outlines, which get lost when the art becomes this small.
func sharpened(source *image.NRGBA) *image.NRGBA {
	const strength = 60 // of one hundred
	drawn := image.NewNRGBA(source.Bounds())
	for y := range source.Bounds().Dy() {
		for x := range source.Bounds().Dx() {
			own := source.NRGBAAt(x, y)
			if own.A < 128 {
				continue
			}
			around := averageAround(source, x, y)
			lift := func(channel, average uint8) uint8 {
				return uint8(max(0, min(255, int(channel)+(int(channel)-int(average))*strength/100)))
			}
			drawn.SetNRGBA(x, y, color.NRGBA{lift(own.R, around.R), lift(own.G, around.G), lift(own.B, around.B), 255})
		}
	}
	return drawn
}

func averageAround(source *image.NRGBA, x, y int) color.NRGBA {
	var red, green, blue, count int
	for _, step := range []image.Point{{0, 0}, {-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		near := source.NRGBAAt(x+step.X, y+step.Y)
		if near.A < 128 {
			continue
		}
		red, green, blue, count = red+int(near.R), green+int(near.G), blue+int(near.B), count+1
	}
	return color.NRGBA{uint8(red / count), uint8(green / count), uint8(blue / count), 255}
}

// cell has the two colors that are closest to the pixels, over what is behind.
func (m mosaic) cell(at image.Point, upper, lower color.Color) (block string, lit, unlit color.RGBA, isEmpty bool) {
	var pixels [picture.Corners]color.RGBA
	isEmpty = true
	for i := range pixels {
		x, y := i%2, i/2
		pixels[i] = opaque([]color.Color{upper, lower}[y])
		if own := m.pixels.NRGBAAt(2*at.X+x, 2*at.Y+y); own.A > 0 {
			pixels[i], isEmpty = color.RGBA(own), false
		}
	}
	block, lit, unlit = picture.Cell(pixels)
	return block, lit, unlit, isEmpty
}

func opaque(from color.Color) color.RGBA {
	if from == nil {
		return color.RGBA{A: 255}
	}
	return color.RGBAModel.Convert(from).(color.RGBA)
}

func (m mosaic) over(surface color.Color) string {
	lines := make([]string, m.cells.Y)
	for y := range lines {
		var line strings.Builder
		for x := range m.cells.X {
			block, lit, unlit, _ := m.cell(image.Pt(x, y), surface, surface)
			line.WriteString(lipgloss.NewStyle().Foreground(lit).Background(unlit).Render(block))
		}
		lines[y] = line.String()
	}
	return strings.Join(lines, "\n")
}

// stamp draws on the landscape, which shows through what is transparent.
func (m mosaic) stamp(canvas *lipgloss.Canvas, corner image.Point) {
	for y := range m.cells.Y {
		for x := range m.cells.X {
			place := corner.Add(image.Pt(x, y))
			if !place.In(canvas.Bounds()) {
				continue
			}
			behind := canvas.CellAt(place.X, place.Y).Style
			block, lit, unlit, isEmpty := m.cell(image.Pt(x, y), behind.Fg, behind.Bg)
			if isEmpty {
				continue
			}
			canvas.SetCell(place.X, place.Y, &uv.Cell{Content: block, Width: 1, Style: uv.Style{Fg: lit, Bg: unlit}})
		}
	}
}
