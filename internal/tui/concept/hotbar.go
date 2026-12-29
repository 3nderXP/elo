package concept

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/picture"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const slotTarget = "slot"

// slot is a section of Elo, or a part of a page.
type slot struct {
	symbol string
	label  string
	icon   bitmap
}

// hotbar goes to every section, as the one of the game goes to every item.
type hotbar struct {
	slots  []slot
	chosen int
	style  hotbarStyle
	// icon is the size of the icons, and drawIcon returns one as rows.
	icon     image.Point
	drawIcon func(position int, face color.Color) []string
	// isSunk leaves only one row, for a window.
	isSunk bool
	// waiting is the slot with a minimized window, or -1.
	waiting int
	// percent of a download fills the border above, as the experience of the game.
	percent int
	// isShort names only the chosen slot, in the narrowest terminals.
	isShort bool
}

type hotbarStyle int

const (
	named     hotbarStyle = iota // an icon with its name below
	iconsOnly                    // as in the game, with the name of the chosen one above
	inALine                      // where there is no space for icons, or no colors
)

const (
	iconSide = 8
	borders  = 2 // rows of the hotbar beside its slots
)

func (h hotbar) canRise() bool { return h.style != inALine }

// slotSize is square: a row is as tall as two columns are wide, and the borders above and below
// take half of a row each.
func (h hotbar) slotSize() image.Point {
	if h.style == iconsOnly {
		return image.Pt(h.icon.X+2, h.icon.Y)
	}
	const widestName = 12
	return image.Pt(widestName, h.icon.Y+1)
}

func (h hotbar) height() int {
	if !h.canRise() {
		return strip
	}
	return h.slotSize().Y + borders
}

func (h hotbar) slotWidth(position int) int {
	if !h.canRise() {
		const margins = 2
		return widget.WidthOf(h.name(position)) + margins
	}
	return h.slotSize().X
}

func (h hotbar) width() int {
	total := 1
	for i := range h.slots {
		total += h.slotWidth(i) + 1
	}
	return total
}

func (h hotbar) name(position int) string {
	item, number := h.slots[position], strconv.Itoa(position+1)
	if h.isShort && position != h.chosen {
		return number + " " + item.symbol
	}
	return number + " " + item.symbol + " " + item.label
}

func (h hotbar) draw(b brush) widget.Block {
	var lines []string
	switch {
	case !h.canRise():
		lines = []string{h.line(b, h.nameIn)}
	case h.isSunk:
		lines = []string{h.strip(b)}
	default:
		lines = append(lines, h.border(b, "▀"))
		for row := range h.slotSize().Y {
			lines = append(lines, h.line(b, func(b brush, position int) string { return h.inside(b, position, row) }))
		}
		lines = append(lines, h.border(b, "▄"))
	}
	block := widget.Text(strings.Join(lines, "\n"))
	left := 0
	for i := range h.slots {
		end := left + h.slotWidth(i) + 1
		block.Targets = append(block.Targets, widget.Target{ID: slotTarget, Index: i, Area: image.Rect(left, 0, end+1, len(lines))})
		left = end
	}
	return block
}

// strip has the names at the same columns of the slots. A download fills it, as the experience of
// the game does.
func (h hotbar) strip(b brush) string {
	var line strings.Builder
	filled, column := h.width()*h.percent/100, 0
	write := func(text string, style lipgloss.Style) {
		width := widget.WidthOf(text)
		done := max(0, min(filled-column, width))
		line.WriteString(ink(b.Ink).Background(b.Accent).Bold(true).Render(ansi.Cut(text, 0, done)))
		line.WriteString(style.Render(ansi.Cut(text, done, width)))
		column += width
	}
	edge := lipgloss.NewStyle().Background(b.Stone)
	for i, item := range h.slots {
		width := h.slotWidth(i)
		label := strconv.Itoa(i+1) + " " + item.label
		if widget.WidthOf(label) > width {
			label = item.label
		}
		if h.style == iconsOnly {
			label = strconv.Itoa(i+1) + " " + item.symbol
		}
		if i == h.waiting && widget.WidthOf(label)+2 <= width {
			label += " •"
		}
		write(" ", edge)
		write(centered(label, width), h.nameStyle(b, i))
	}
	write(" ", edge)
	return line.String()
}

func (h hotbar) line(b brush, inside func(b brush, position int) string) string {
	var line strings.Builder
	column := func(edge color.Color) string { return lipgloss.NewStyle().Background(edge).Render(" ") }
	for i := range h.slots {
		line.WriteString(column(h.side(b, i)) + inside(b, i))
	}
	return line.String() + column(h.side(b, len(h.slots)))
}

// edge is the color around a slot. The chosen one has a light frame, as in the game.
func (h hotbar) edge(b brush, position int) color.Color {
	switch {
	case b.has(slotTarget, position):
		return b.Selection
	case position == h.chosen:
		return b.Text
	}
	return b.Stone
}

// side is the column on the left of a slot, which it shares with the one before.
func (h hotbar) side(b brush, position int) color.Color {
	for _, marked := range []color.Color{b.Selection, b.Text} {
		if h.edge(b, position-1) == marked || h.edge(b, position) == marked {
			return marked
		}
	}
	return b.Stone
}

func (h hotbar) face(b brush, position int) color.Color {
	if position == h.chosen || b.has(slotTarget, position) {
		return b.Stone
	}
	return b.StoneDark
}

// border is half of a row, and the slots have the other half.
func (h hotbar) border(b brush, half string) string {
	filled := 0
	if half == "▀" {
		filled = h.width() * h.percent / 100
	}
	var line strings.Builder
	column := 0
	write := func(edge, face color.Color, width int) {
		done := max(0, min(filled-column, width))
		line.WriteString(ink(b.Accent).Background(face).Render(strings.Repeat(half, done)))
		line.WriteString(ink(edge).Background(face).Render(strings.Repeat(half, width-done)))
		column += width
	}
	for i := range h.slots {
		write(h.side(b, i), h.side(b, i), 1)
		write(h.edge(b, i), h.face(b, i), h.slotWidth(i))
	}
	write(h.side(b, len(h.slots)), h.side(b, len(h.slots)), 1)
	return line.String()
}

func (h hotbar) nameStyle(b brush, position int) lipgloss.Style {
	style := ink(b.Muted)
	if position == h.chosen {
		style = ink(b.Text).Bold(true)
	}
	if b.has(slotTarget, position) {
		style = ink(b.Selection).Bold(true)
	}
	return style.Background(h.face(b, position))
}

func (h hotbar) nameIn(b brush, position int) string {
	label := h.name(position)
	if b.has(slotTarget, position) {
		label = "▸" + label[1:]
	}
	return h.nameStyle(b, position).Render(" " + label + " ")
}

func (h hotbar) inside(b brush, position, row int) string {
	style, width := h.nameStyle(b, position), h.slotWidth(position)
	if row >= h.icon.Y {
		return style.Render(centered(h.slots[position].label, width))
	}
	margin := (width - h.icon.X) / 2
	before, after := strings.Repeat(" ", margin), strings.Repeat(" ", width-margin-h.icon.X)
	if row == 0 {
		before = strconv.Itoa(position+1) + before[1:]
	}
	if row == 0 && position == h.waiting {
		after = after[1:] + "•"
	}
	return style.Render(before) + style.Render(h.drawIcon(position, h.face(b, position))[row]) + style.Render(after)
}

func iconOf(kind addon.Type) bitmap { return copyOf(picture.ForAddon(kind), 1) }

func rgb(hex string) color.Color { return lipgloss.Color(hex) }

// The art of the slots is original, one letter for each pixel.
func house() bitmap {
	return paintArt([]string{
		"...rr...",
		"..rrrr..",
		".rrddrr.",
		"rrddddrr",
		".wwwwww.",
		".wgwbbw.",
		".wwwbbw.",
		".wwwbbw.",
	}, map[rune]color.Color{'r': rgb("#B5483A"), 'd': rgb("#96382D"), 'w': rgb("#E3D2AE"), 'g': rgb("#7FB8DC"), 'b': rgb("#6B4628")})
}

func gear() bitmap {
	return paintArt([]string{
		"...ll...",
		".l.ll.s.",
		"..llss..",
		"lll..sss",
		"lls..sss",
		"..ssss..",
		".s.ss.s.",
		"...ss...",
	}, map[rune]color.Color{'l': rgb("#D8DCDD"), 's': rgb("#9BA3A6")})
}

func book() bitmap {
	return paintArt([]string{
		".pppppp.",
		"ppyyyppw",
		"pyppypdw",
		"ppppypdw",
		"pppyppdw",
		"ppppppdw",
		"pppyppww",
		".wwwwww.",
	}, map[rune]color.Color{'p': rgb("#7A4FB0"), 'd': rgb("#5F3B8E"), 'y': rgb("#F4D35E"), 'w': rgb("#EDE6D3")})
}
