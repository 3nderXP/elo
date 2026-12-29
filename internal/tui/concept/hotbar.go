package concept

import (
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/picture"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const slotTarget = "slot"

// slot is a section of Elo.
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
	// isShort names only the chosen slot, in the narrowest terminals.
	isShort bool
}

type hotbarStyle int

const (
	named     hotbarStyle = iota // an icon with its name below
	iconsOnly                    // as in the game, with the name of the chosen one above
	inARow                       // where there is no space for icons
	inALine                      // the smallest terminals
)

func (s hotbarStyle) height() int {
	return map[hotbarStyle]int{named: 7, iconsOnly: 6, inARow: 3, inALine: 1}[s]
}

// slotWidth is the same for every slot with an icon, as in the game.
func (h hotbar) slotWidth(position int) int {
	const margins = 2
	if h.style == iconsOnly {
		return iconSide + margins
	}
	if h.style == inARow || h.style == inALine {
		return lipgloss.Width(h.name(position, h.slots[position])) + margins
	}
	widest := iconSide
	for i, item := range h.slots {
		widest = max(widest, lipgloss.Width(h.name(i, item)))
	}
	return widest + margins
}

func (h hotbar) width() int {
	total := 1
	for i := range h.slots {
		total += h.slotWidth(i) + 1
	}
	return total
}

func (h hotbar) name(position int, item slot) string {
	number := strconv.Itoa(position + 1)
	if h.isShort && position != h.chosen {
		return number + " " + item.symbol
	}
	if h.style == inARow || h.style == inALine {
		return number + " " + item.symbol + " " + item.label
	}
	return number + " " + item.label
}

func (h hotbar) draw(b brush) widget.Block {
	var lines []string
	if h.style != inALine {
		lines = append(lines, h.rule(b, b.Ink, nil))
	}
	for row := range max(1, h.style.height()-2) {
		lines = append(lines, h.row(b, row))
	}
	if h.style != inALine {
		lines = append(lines, h.rule(b, nil, b.Ink))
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

func (h hotbar) isMarked(b brush, position int) bool {
	return b.has(slotTarget, position) || position == h.chosen
}

// edge is the color around a slot. The chosen one has a light frame, as in the game.
func (h hotbar) edge(b brush, position int) color.Color {
	if b.has(slotTarget, position) {
		return b.Selection
	}
	if position == h.chosen {
		return b.Text
	}
	return b.Stone
}

// side is the column on the left of a slot, which it shares with the one before.
func (h hotbar) side(b brush, position int) color.Color {
	for _, marked := range []int{position - 1, position} {
		if b.has(slotTarget, marked) {
			return b.Selection
		}
	}
	if slices.Contains([]int{position - 1, position}, h.chosen) {
		return b.Text
	}
	return b.Stone
}

// rule is the row above or below the slots: half of it is their edge.
func (h hotbar) rule(b brush, upper, lower color.Color) string {
	half := func(edge color.Color, width int) string {
		style := ink(upper).Background(edge)
		if upper == nil {
			style = ink(edge).Background(lower)
		}
		return style.Render(strings.Repeat("▀", width))
	}
	var line strings.Builder
	for i := range h.slots {
		line.WriteString(half(h.side(b, i), 1) + half(h.edge(b, i), h.slotWidth(i)))
	}
	return line.String() + half(h.side(b, len(h.slots)), 1)
}

func (h hotbar) row(b brush, row int) string {
	column := func(edge color.Color) string { return lipgloss.NewStyle().Background(edge).Render(" ") }
	var line strings.Builder
	for i, item := range h.slots {
		line.WriteString(column(h.side(b, i)) + h.inside(b, i, item, row))
	}
	return line.String() + column(h.side(b, len(h.slots)))
}

func (h hotbar) inside(b brush, position int, item slot, row int) string {
	face := b.StoneDark
	name := ink(b.Muted)
	if h.isMarked(b, position) {
		face, name = b.Stone, ink(b.Text).Bold(true)
	}
	if b.has(slotTarget, position) {
		name = name.Foreground(b.Selection)
	}
	width := h.slotWidth(position)
	hasIcon := h.style == named || h.style == iconsOnly
	if hasIcon && row < iconSide/2 {
		left := (width - iconSide) / 2
		drawn := strings.Split(item.icon.over(face), "\n")[row]
		after := strings.Repeat(" ", width-left-iconSide)
		if h.style == iconsOnly && row == iconSide/2-1 {
			after = strconv.Itoa(position + 1)
		}
		plain := name.Background(face)
		return plain.Render(strings.Repeat(" ", left)) + drawn + plain.Render(after)
	}
	label := h.name(position, item)
	if b.has(slotTarget, position) && h.style != named {
		label = "▸" + label[1:]
	}
	return name.Background(face).Render(lipgloss.PlaceHorizontal(width, lipgloss.Center, label))
}

const iconSide = 8

func iconOf(kind addon.Type) bitmap { return copyOf(picture.ForAddon(kind), 1) }

func rgb(hex string) color.Color { return lipgloss.Color(hex) }

// The art is original, one letter for each pixel.
var (
	house = paintArt([]string{
		"...rr...",
		"..rrrr..",
		".rrddrr.",
		"rrddddrr",
		".wwwwww.",
		".wgwbbw.",
		".wwwbbw.",
		".wwwbbw.",
	}, map[rune]color.Color{'r': rgb("#B5483A"), 'd': rgb("#96382D"), 'w': rgb("#E3D2AE"), 'g': rgb("#7FB8DC"), 'b': rgb("#6B4628")})

	gear = paintArt([]string{
		"...ll...",
		".l.ll.s.",
		"..llss..",
		"lll..sss",
		"lls..sss",
		"..ssss..",
		".s.ss.s.",
		"...ss...",
	}, map[rune]color.Color{'l': rgb("#D8DCDD"), 's': rgb("#9BA3A6")})

	book = paintArt([]string{
		".pppppp.",
		"ppyyyppw",
		"pyppypdw",
		"ppppypdw",
		"pppyppdw",
		"ppppppdw",
		"pppyppww",
		".wwwwww.",
	}, map[rune]color.Color{'p': rgb("#7A4FB0"), 'd': rgb("#5F3B8E"), 'y': rgb("#F4D35E"), 'w': rgb("#EDE6D3")})
)
