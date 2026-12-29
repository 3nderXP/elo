package widget

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Material tells what a frame is made of, so each kind of window is recognized at once.
type Material int

const (
	// Banner follows assets/branding/banner-frame.png: thin stone, with an outline, held by
	// blocks of wood that are larger than it.
	Banner Material = iota
	Wood            // dialogs
	Stone           // notices
)

const (
	cornerWidth  = 4
	cornerHeight = 2

	// tallFrame is the height from which the stone below is as thick as the one above. Usual
	// terminals, with up to 32 rows, need that row for the content.
	tallFrame = 32
	// wideFrame is the width from which corners leave space for the title.
	wideFrame = 24
)

// carving has the tones of a corner, one letter for each half of a cell. The light comes
// from above and from the left, and falls on the other side of what is carved.
var carving = [cornerWidth]string{
	"LLLW",
	"LDDW",
	"LDLW",
	"WWWD",
}

// lowCarving is a whole corner where there is only one row for it.
var lowCarving = [2]string{"LLLW", "WWWD"}

type frame struct {
	palette  theme.Palette
	material Material
	focused  bool
	width    int
	height   int
}

// bottomOf returns the rows of the frame below the content of a window.
func bottomOf(height int) int {
	if height < tallFrame {
		return 1
	}
	return cornerHeight
}

func (f frame) hasCorners() bool { return f.material == Banner && f.width >= wideFrame }

// lit is the color of the side that gets the light.
func (f frame) lit() color.Color {
	switch {
	case f.material == Wood:
		return f.wood('L')
	case f.focused:
		return f.palette.StoneLit
	}
	return f.palette.StoneDark
}

// face is the color of the front, where the title is.
func (f frame) face() color.Color {
	if f.material == Wood {
		return f.palette.WoodDark
	}
	return f.palette.Stone
}

func (f frame) wood(tone byte) color.Color {
	tones := map[byte]color.Color{'L': f.palette.WoodLit, 'W': f.palette.Wood, 'D': f.palette.WoodDark}
	if !f.focused {
		tones['L'] = f.palette.Wood
	}
	return tones[tone]
}

// corner draws one row of a block of wood, which has two halves.
func (f frame) corner(upper, lower string) string {
	var drawn strings.Builder
	for i := range cornerWidth {
		drawn.WriteString(lipgloss.NewStyle().Foreground(f.wood(upper[i])).Background(f.wood(lower[i])).Render("▀"))
	}
	return drawn.String()
}

// edge puts something between two corners, or between the ends of the outline.
func (f frame) edge(corner, leftEnd, rightEnd string, between func(width int) string) Block {
	if f.hasCorners() {
		return Text(corner + between(f.width-2*cornerWidth) + corner)
	}
	end := lipgloss.NewStyle().Foreground(f.lit()).Background(f.palette.Ink)
	return Text(end.Render(leftEnd) + between(max(0, f.width-2*frameWidth)) + end.Render(rightEnd))
}

// halves fills a row with two colors, one above the other.
func halves(upper, lower color.Color) func(width int) string {
	style := lipgloss.NewStyle().Foreground(upper).Background(lower)
	return func(width int) string { return style.Render(strings.Repeat("▀", max(0, width))) }
}

// top goes up around the controls, as the stone of the banner does around the l.
func (f frame) top(controls []control) Block {
	straight := halves(f.palette.Ink, f.lit())
	return f.edge(f.corner(carving[0], carving[1]), "▗", "▖", func(width int) string {
		return straight(width-controlsWidth(controls)-padding) + eachControl(controls, func(face color.Color) (upper, lower color.Color) { return f.lit(), face }) +
			straight(min(width, padding))
	})
}

// bottomOfBar is half of a row below the title. The controls have a shadow below them, as every
// other button.
func (f frame) bottomOfBar(controls []control, behind color.Color) Block {
	left, right := f.sides(1)
	beside := padding
	if f.hasCorners() {
		beside += cornerWidth - frameWidth
	}
	bar := halves(f.face(), behind)
	return Row(0, left, Text(bar(f.width-2*frameWidth-controlsWidth(controls)-beside)+
		eachControl(controls, func(face color.Color) (upper, lower color.Color) { return face, f.palette.StoneDark })+bar(beside)), right)
}

func eachControl(controls []control, colors func(face color.Color) (upper, lower color.Color)) string {
	var drawn strings.Builder
	for _, one := range controls {
		drawn.WriteString(halves(colors(one.face))(one.width))
	}
	return drawn.String()
}

func (f frame) bottom() Block {
	if bottomOf(f.height) == 1 {
		return f.edge(f.corner(lowCarving[0], lowCarving[1]), "▝", "▘", halves(f.lit(), f.palette.Ink))
	}
	return Stack(f.edge(f.corner(carving[0], carving[1]), "▐", "▌", halves(f.lit(), f.face())), f.lastRow())
}

func (f frame) lastRow() Block {
	return f.edge(f.corner(carving[2], carving[3]), "▝", "▘", halves(f.lit(), f.palette.Ink))
}

// sides are thinner than the corners, so the wood stands out.
func (f frame) sides(height int) (left, right Block) {
	style := lipgloss.NewStyle().Foreground(f.lit()).Background(f.palette.Ink)
	column := func(half string) Block {
		return Text(style.Render(strings.TrimSuffix(strings.Repeat(half+"\n", height), "\n")))
	}
	return column("▐"), column("▌")
}

// besideTitle returns what is on each side of the title bar.
func (f frame) besideTitle() (left, right Block) { return f.beside(carving[2], carving[3]) }

func (f frame) besideFooter() (left, right Block) { return f.beside(carving[0], carving[1]) }

func (f frame) beside(upper, lower string) (left, right Block) {
	if !f.hasCorners() {
		return f.sides(1)
	}
	corner := Text(f.corner(upper, lower))
	return corner, corner
}

// body puts the content between the sides.
func (f frame) body(content Block, height int) Block {
	left, right := f.sides(height)
	inside := image.Pt(max(0, f.width-2*frameWidth), height)
	return Row(0,
		left,
		Block{
			Text:    paint(indent(content.Text, padding), inside, f.palette.Text, f.palette.Panel),
			Targets: content.targetsMovedBy(image.Pt(padding, 0)),
		},
		right,
	)
}
