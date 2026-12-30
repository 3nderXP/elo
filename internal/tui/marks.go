package tui

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"golang.org/x/image/draw"

	"github.com/3nderXP/elo/internal/tui/picture"
)

// Marks are private characters, as the placeholders of Kitty. The first one is where the user
// writes, and each of the others is one cell of a picture.
const (
	cursorMark rune = 0xF0000
	firstMark  rune = 0xF0001
	lastMark   rune = 0xFFFFD
)

// gallery shows pictures with all of their pixels, in the terminals that can. The text has marks
// where a picture goes, which move and get covered as any other text. What is left of them on the
// screen is what is visible, so no widget has to know that there are pictures. A large picture in
// blocks uses marks too, because its colors would make the text slow.
type gallery struct {
	// cell is the size of a cell in pixels, or zero where the terminal shows no pictures.
	cell     image.Point
	exhibits []exhibit
	places   map[exhibitKey]int
	next     rune
	// stored are hidden in the next frame, and the terminal does not forget them.
	stored []int
}

type exhibitKey struct {
	name  string
	cells image.Point
}

type exhibit struct {
	first rune
	cells image.Point
	art   image.Image
	// blocks has what replaces the marks where there are no pictures.
	blocks *lipgloss.Canvas
	text   string
}

// painter draws a picture for a box of pixels.
type painter func(box image.Point) image.Image

func newGallery(cell image.Point) *gallery {
	return &gallery{cell: cell, places: map[exhibitKey]int{}, next: firstMark}
}

func (g *gallery) isOpen() bool { return g.cell != image.Point{} }

// tidy starts again before the marks end. It is only for the start of a screen, because the text
// that is already drawn would show other pictures.
func (g *gallery) tidy() (isEmptied bool) {
	const enough = (lastMark - firstMark) / 2
	if g.next <= firstMark+enough {
		return false
	}
	*g = *newGallery(g.cell)
	return true
}

// hang returns the text that keeps the place of a picture.
func (g *gallery) hang(name string, cells image.Point, paint painter) string {
	return g.place(exhibitKey{name, cells}, func(shown *exhibit) {
		shown.art = paint(image.Pt(cells.X*g.cell.X, cells.Y*g.cell.Y))
	})
}

// store keeps a picture that was already shown ready to come back.
func (g *gallery) store(name string, cells image.Point) {
	if place, isThere := g.places[exhibitKey{name, cells}]; isThere {
		g.stored = append(g.stored, place)
	}
}

// hangBlocks is for who shows no pictures.
func (g *gallery) hangBlocks(name string, cells image.Point, source func() image.Image) string {
	return g.place(exhibitKey{name, cells}, func(shown *exhibit) {
		shown.blocks = lipgloss.NewCanvas(cells.X, cells.Y)
		uv.NewStyledString(picture.Draw(source(), cells, color.Black)).Draw(shown.blocks, shown.blocks.Bounds())
	})
}

// place draws what is not there yet, and keeps some marks for it.
func (g *gallery) place(key exhibitKey, draw func(shown *exhibit)) string {
	if place, isThere := g.places[key]; isThere {
		return g.exhibits[place].text
	}
	cells := key.cells
	if g.next+rune(cells.X*cells.Y) > lastMark {
		return ""
	}
	shown := exhibit{first: g.next, cells: cells}
	draw(&shown)
	lines := make([]string, cells.Y)
	for y := range lines {
		var line strings.Builder
		for range cells.X {
			line.WriteRune(g.next)
			g.next++
		}
		lines[y] = line.String()
	}
	shown.text = strings.Join(lines, "\n")
	g.places[key] = len(g.exhibits)
	g.exhibits = append(g.exhibits, shown)
	return shown.text
}

// placement is one picture at one place, because the same one may be there twice.
type placement struct {
	exhibit int
	corner  image.Point
}

// take leaves blank cells where the marks were, and returns what goes there.
func (g *gallery) take(canvas *lipgloss.Canvas) (pictures []tea.Image, cursor *image.Point) {
	var order []placement
	visible := map[placement][]image.Rectangle{}
	bounds := canvas.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			mark, isMark := markIn(canvas.CellAt(x, y))
			if !isMark {
				continue
			}
			canvas.CellAt(x, y).Content = " "
			at := image.Pt(x, y)
			if mark == cursorMark {
				cursor = &at
				continue
			}
			place := g.placeOf(mark, at)
			if blocks := g.exhibits[place.exhibit].blocks; blocks != nil {
				inside := at.Sub(place.corner)
				canvas.SetCell(x, y, blocks.CellAt(inside.X, inside.Y))
				continue
			}
			if len(visible[place]) == 0 {
				order = append(order, place)
			}
			visible[place] = cover(visible[place], at)
		}
	}
	for _, place := range order {
		shown := g.exhibits[place.exhibit]
		for _, part := range joined(visible[place]) {
			pictures = append(pictures, tea.Image{
				Image: shown.art, X: place.corner.X, Y: place.corner.Y, Width: shown.cells.X, Height: shown.cells.Y, Clip: &part,
			})
		}
	}
	return append(pictures, g.hidden(order)...), cursor
}

func (g *gallery) hidden(visible []placement) (pictures []tea.Image) {
	for _, place := range g.stored {
		isVisible := slices.ContainsFunc(visible, func(other placement) bool { return other.exhibit == place })
		if shown := g.exhibits[place]; !isVisible && shown.art != nil {
			pictures = append(pictures, tea.Image{Image: shown.art, Width: shown.cells.X, Height: shown.cells.Y, Clip: &image.Rectangle{}})
		}
	}
	g.stored = nil
	return pictures
}

func markIn(cell *uv.Cell) (mark rune, isMark bool) {
	if cell == nil || len(cell.Content) != utf8.UTFMax {
		return 0, false
	}
	mark, _ = utf8.DecodeRuneInString(cell.Content)
	return mark, mark >= cursorMark && mark <= lastMark
}

func (g *gallery) placeOf(mark rune, at image.Point) placement {
	after := slices.IndexFunc(g.exhibits, func(shown exhibit) bool { return shown.first > mark })
	if after < 0 {
		after = len(g.exhibits)
	}
	shown := g.exhibits[after-1]
	position := int(mark - shown.first)
	return placement{after - 1, at.Sub(image.Pt(position%shown.cells.X, position/shown.cells.X))}
}

// cover adds a cell to the visible rows. The cells come in reading order.
func cover(rows []image.Rectangle, at image.Point) []image.Rectangle {
	if last := len(rows) - 1; last >= 0 && rows[last].Max == at.Add(image.Pt(0, 1)) {
		rows[last].Max.X++
		return rows
	}
	return append(rows, image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))})
}

// joined makes one part of the rows that continue the one above.
func joined(rows []image.Rectangle) []image.Rectangle {
	var parts []image.Rectangle
	for _, row := range rows {
		above := slices.IndexFunc(parts, func(part image.Rectangle) bool {
			return part.Max.Y == row.Min.Y && part.Min.X == row.Min.X && part.Max.X == row.Max.X
		})
		if above < 0 {
			parts = append(parts, row)
			continue
		}
		parts[above].Max.Y = row.Max.Y
	}
	return parts
}

// Pixels on each side of an image that was not made for Elo.
const (
	// texturePixels is what an item has in the game.
	texturePixels = 16
	// photoPixels is enough to recognize somebody.
	photoPixels = 32
)

// pixelated makes every pixel of an icon as large as the others, whatever the shape of a cell is. An
// image with more detail than the art of Elo becomes art with about as many pixels as it asks for.
func pixelated(source func() image.Image, pixels int) painter {
	return func(box image.Point) image.Image {
		art, side := source(), min(box.X, box.Y)
		count := iconSide
		pixel := max(1, side/count)
		if art.Bounds().Dx() > iconSide {
			pixel = max(1, (side+pixels-1)/pixels)
			count = max(1, side/pixel)
			art = textured(art, count)
		}
		drawn, side := image.NewRGBA(image.Rectangle{Max: box}), pixel*count
		corner := box.Sub(image.Pt(side, side)).Div(2)
		draw.NearestNeighbor.Scale(drawn, image.Rectangle{Min: corner, Max: corner.Add(image.Pt(side, side))}, art, art.Bounds(), draw.Src, nil)
		return drawn
	}
}

// textured has hard edges, because a texture has no pixel that is only half there.
func textured(art image.Image, side int) image.Image {
	const half = 0x80
	reduced := image.NewNRGBA(image.Rect(0, 0, side, side))
	draw.CatmullRom.Scale(reduced, reduced.Bounds(), art, art.Bounds(), draw.Src, nil)
	for i := 3; i < len(reduced.Pix); i += 4 {
		if reduced.Pix[i] < half {
			reduced.Pix[i] = 0
			continue
		}
		reduced.Pix[i] = 0xff
	}
	return reduced
}

// sketched has fewer pixels and colors than its place, and still shows everything. Bubble Tea compresses
// and sends all the pixels of a picture before it draws anything else, and at full detail that takes longer
// than half a second.
func sketched(source func() image.Image) painter {
	const finest, widest = 2, 640
	return func(box image.Point) image.Image {
		pixel := max(finest, (box.X+widest-1)/widest)
		size := image.Pt((box.X+pixel-1)/pixel, (box.Y+pixel-1)/pixel)
		small, art := image.NewRGBA(image.Rectangle{Max: size}), source()
		draw.CatmullRom.Scale(small, small.Bounds(), art, art.Bounds(), draw.Src, nil)
		for i := range small.Pix {
			small.Pix[i] = fewerTones(small.Pix[i])
		}
		drawn := image.NewRGBA(image.Rectangle{Max: box})
		draw.NearestNeighbor.Scale(drawn, image.Rectangle{Max: size.Mul(pixel)}, small, small.Bounds(), draw.Src, nil)
		return drawn
	}
}

// fewerTones keeps black and white as they are.
func fewerTones(tone uint8) uint8 {
	const steps, brightest = 31, 255
	return uint8((int(tone)*steps + brightest/2) / brightest * brightest / steps)
}
