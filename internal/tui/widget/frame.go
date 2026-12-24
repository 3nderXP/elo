package widget

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// The frame follows assets/branding/banner-frame.png: thin stone, with an outline, held by
// blocks of wood that are larger than it.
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

type frame struct {
	palette theme.Palette
	focused bool
	width   int
	height  int
}

// bottomOf returns the rows of the frame below the content of a window.
func bottomOf(height int) int {
	if height < tallFrame {
		return 1
	}
	return cornerHeight
}

func (f frame) hasCorners() bool { return f.width >= wideFrame }

func (f frame) stone() color.Color {
	if f.focused {
		return f.palette.StoneLit
	}
	return f.palette.StoneDark
}

func (f frame) wood(tone byte) color.Color {
	tones := map[byte]color.Color{'L': f.palette.WoodLit, 'W': f.palette.Wood, 'D': f.palette.WoodDark}
	if !f.focused {
		tones['L'] = f.palette.Wood
	}
	return tones[tone]
}

// corner draws one row of a block of wood.
func (f frame) corner(row int) string {
	var drawn strings.Builder
	upper, lower := carving[2*row], carving[2*row+1]
	for i := range cornerWidth {
		drawn.WriteString(lipgloss.NewStyle().Foreground(f.wood(upper[i])).Background(f.wood(lower[i])).Render("▀"))
	}
	return drawn.String()
}

// edge fills a row between two corners with half stone and half of another color.
func (f frame) edge(row int, half string, stone, other color.Color) string {
	style := lipgloss.NewStyle().Foreground(stone).Background(other)
	if !f.hasCorners() {
		return style.Render(strings.Repeat(half, max(0, f.width)))
	}
	return f.corner(row) + style.Render(strings.Repeat(half, f.width-2*cornerWidth)) + f.corner(row)
}

func (f frame) top() Block { return Text(f.edge(0, "▄", f.stone(), f.palette.Ink)) }

func (f frame) bottom() Block {
	last := cornerHeight - 1
	outline := f.edge(last, "▀", f.stone(), f.palette.Ink)
	if bottomOf(f.height) == 1 {
		return Text(outline)
	}
	return Text(f.edge(0, "▄", f.palette.Stone, f.stone()) + "\n" + outline)
}

// sides are thinner than the corners, so the wood stands out.
func (f frame) sides(height int) (left, right Block) {
	style := lipgloss.NewStyle().Foreground(f.stone()).Background(f.palette.Ink)
	column := func(half string) Block {
		return Text(style.Render(strings.TrimSuffix(strings.Repeat(half+"\n", height), "\n")))
	}
	return column("▐"), column("▌")
}

// besideTitle returns what is on each side of the title bar.
func (f frame) besideTitle() (left, right Block) {
	if !f.hasCorners() {
		return f.sides(1)
	}
	return Text(f.corner(1)), Text(f.corner(1))
}
