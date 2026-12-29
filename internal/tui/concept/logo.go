package concept

import (
	"image"
	"image/color"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
)

// sign is the logo in blocks: the chest with Tux inside, and Tux behind the first letter. It is
// made by hand for each size, because a picture that is made smaller loses its shapes.
type sign struct {
	art      bitmap
	captions []caption
}

// caption is what a pixel is too large for: words, and eyes with half of a pixel.
type caption struct {
	at   image.Point // in cells
	text string
	tone rune
}

var signInks = map[rune]color.Color{
	'K': rgb("#0C0907"),                                                                // outline
	'H': rgb("#CD9E6C"), 'L': rgb("#AA7A4A"), 'D': rgb("#7A5632"), 'S': rgb("#423124"), // letters, from the light to the shadow
	'V': rgb("#604228"), 'P': rgb("#463426"), 'Q': rgb("#3A2B20"), // corners and planks
	'A': rgb("#9E8F84"), 'G': rgb("#7A6B62"), 'B': rgb("#584C45"), // stone
	'E': rgb("#BE843A"), 'C': rgb("#9E6722"), 'F': rgb("#764B19"), 'T': rgb("#58402C"), // chest
	'I': rgb("#A8A49E"), 'J': rgb("#787470"), 'Z': rgb("#7A5634"), 'R': rgb("#CE1812"), 'M': rgb("#8C1E22"), // what is in it
	'N': rgb("#282934"), 'W': rgb("#F0F0EC"), 'Y': rgb("#F8BE14"), // Tux
}

// signs go from the largest to the smallest.
var signs = sync.OnceValue(func() []sign {
	return []sign{
		newSign(largeSign, caption{image.Pt(29, 6), "█▜  ▛█", 'W'}, caption{image.Pt(31, 14), "M O D P A C K   M A N A G E R", 'H'}),
		newSign(mediumSign, caption{image.Pt(25, 6), "█▜ ▛█", 'W'}, caption{image.Pt(26, 11), "MODPACK MANAGER", 'H'}),
		newSign(largeLetters, caption{image.Pt(4, 5), "█▜ ▛█", 'W'}),
		newSign(smallLetters),
	}
})

func newSign(art string, captions ...caption) sign {
	return sign{paintArt(strings.Split(strings.TrimSpace(art), "\n"), signInks), captions}
}

// signFor is the largest one that fits, or none.
func (c *Concept) signFor(space image.Point) (fitting sign, found bool) {
	if c.profile < colorprofile.ANSI {
		return sign{}, false
	}
	for _, one := range signs() {
		if size := one.art.cells(); size.X <= space.X && size.Y <= space.Y {
			return one, true
		}
	}
	return sign{}, false
}

// stamp draws on a landscape, which shows through what is transparent.
func (s sign) stamp(canvas *lipgloss.Canvas, corner image.Point) {
	size := s.art.cells()
	for i := range size.X * size.Y {
		at := image.Pt(i%size.X, i/size.X)
		s.stampCell(canvas, at, corner.Add(at))
	}
	for _, one := range s.captions {
		for i, letter := range []rune(one.text) {
			place := corner.Add(one.at).Add(image.Pt(i, 0))
			canvas.SetCell(place.X, place.Y, &uv.Cell{
				Content: string(letter), Width: 1, Style: uv.Style{Fg: signInks[one.tone], Bg: signInks['K'], Attrs: uv.AttrBold},
			})
		}
	}
}

func (s sign) stampCell(canvas *lipgloss.Canvas, at, place image.Point) {
	upper, hasUpper := s.art.pixels[image.Pt(at.X, 2*at.Y)]
	lower, hasLower := s.art.pixels[image.Pt(at.X, 2*at.Y+1)]
	if !place.In(canvas.Bounds()) || (!hasUpper && !hasLower) {
		return
	}
	drawn := &uv.Cell{Content: "▀", Width: 1, Style: uv.Style{Fg: upper, Bg: lower}}
	behind := canvas.CellAt(place.X, place.Y)
	switch {
	case !hasUpper:
		drawn.Content, drawn.Style = "▄", uv.Style{Fg: lower}
		if behind != nil {
			drawn.Style.Bg = behind.Style.Fg
		}
	case !hasLower && behind != nil:
		drawn.Style.Bg = behind.Style.Bg
	}
	canvas.SetCell(place.X, place.Y, drawn)
}
