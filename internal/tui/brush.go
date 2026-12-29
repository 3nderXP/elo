package tui

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// spot is what has the focus: a target, and which of its rows.
type spot struct {
	id    string
	index int
}

// brush draws every page with the same rules:
//   - green is the main action, only one on each screen, and what is active;
//   - gold is where the user is;
//   - a well holds what belongs together, and the cards inside of it hold one subject each;
//   - the main action of a well is at its bottom, always in the same place.
type brush struct {
	theme.Palette
	well, card, lifted color.Color
	focus              spot
	hasColor           bool
	// board has the lists and the pictures, for dialogs, which are made without them.
	board *board
}

func newBrush(palette theme.Palette, focus spot, profile colorprofile.Profile) brush {
	return brush{
		Palette: palette, focus: focus, hasColor: profile >= colorprofile.ANSI,
		well:   mix(palette.Panel, palette.Ink, 40),
		card:   mix(palette.Panel, palette.Stone, 22),
		lifted: mix(palette.Panel, palette.Stone, 70),
	}
}

// mix keeps the first color where the terminal has too few of them.
func mix(from, to color.Color, share int) color.Color {
	a, isMixable := from.(color.RGBA)
	b, isAlsoMixable := to.(color.RGBA)
	if !isMixable || !isAlsoMixable {
		return from
	}
	blend := func(x, y uint8) uint8 { return uint8((int(x)*(100-share) + int(y)*share) / 100) }
	return color.RGBA{R: blend(a.R, b.R), G: blend(a.G, b.G), B: blend(a.B, b.B), A: a.A}
}

func (b brush) has(id string, index int) bool { return b.focus == spot{id, index} }

func ink(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

func (b brush) title(text string) string   { return ink(b.Text).Bold(true).Render(text) }
func (b brush) quiet(text string) string   { return ink(b.Muted).Render(text) }
func (b brush) heading(text string) string { return ink(b.Structure).Bold(true).Render(text) }
func (b brush) done(text string) string    { return ink(b.Accent).Render(acceptSymbol + " " + text) }
func (b brush) subject(text string) string { return ink(b.Selection).Bold(true).Render(text) }

// Distances. A row is as tall as two columns are wide, so half of a row is as much as a column.
const (
	gutter    = 2 // columns between areas, and a row between cards
	padding   = 2 // columns inside of an area
	edges     = 2 // rows that an area has beside its content, each one half inside of it
	buttonGap = 1
)

func inside(size image.Point) image.Point {
	return image.Pt(max(0, size.X-2*padding), max(0, size.Y-edges))
}

// edge is half of a row of an area. The other half belongs to what is behind it.
func (b brush) edge(half string, width int, face, behind color.Color) string {
	if !b.hasColor {
		return strings.Repeat(" ", width)
	}
	style := ink(face)
	if behind != nil {
		style = style.Background(behind)
	}
	return style.Render(strings.Repeat(half, width))
}

// area is a surface inside of another one, with the same margin on every side.
func (b brush) area(content widget.Block, size image.Point, face, behind color.Color) widget.Block {
	space := image.Pt(size.X, max(0, size.Y-edges))
	content = widget.Row(0, widget.Text(strings.Repeat(" ", padding)), content)
	return widget.Stack(
		widget.Text(b.edge("▄", size.X, face, behind)),
		widget.Block{Text: paint(content.Text, space, b.Text, face), Targets: visible(content.Targets, space)},
		widget.Text(b.edge("▀", size.X, face, behind)),
	)
}

func (b brush) wellOf(content widget.Block, size image.Point) widget.Block {
	return b.area(content, size, b.well, b.Panel)
}

// boxOf is a well as tall as its content.
func (b brush) boxOf(content widget.Block, width int) widget.Block {
	return b.wellOf(content, image.Pt(width, sizeOf(content).Y+edges))
}

// cardOf is inside of a well, and as tall as its content.
func (b brush) cardOf(content widget.Block, width int) widget.Block {
	return b.area(content, image.Pt(width, sizeOf(content).Y+edges), b.card, b.well)
}

// facts are names with their values at the other side.
func (b brush) facts(width int, pairs ...[2]string) widget.Block {
	lines := make([]string, len(pairs))
	for i, pair := range pairs {
		lines[i] = between(b.quiet(pair[0]), pair[1], width)
	}
	return widget.Text(strings.Join(lines, "\n"))
}

type weight int

const (
	secondary weight = iota
	primary
	danger
)

type button struct {
	id     string
	index  int
	symbol string
	label  string
	weight weight
	width  int
	// takesSpare is the button that fills what the others of its row leave, as a primary one does.
	takesSpare bool
	// isExtra loses its name before the others.
	isExtra bool
	// isTight has one column at each side, for where the names would not fit.
	isTight bool
}

func (b button) ends() int {
	if b.isTight {
		return 1
	}
	return padding
}

func (b button) name() string { return strings.TrimSpace(b.symbol + " " + b.label) }

func (b button) natural() int { return widget.WidthOf(b.name()) + 2*b.ends() }

const buttonHeight = 3

// button marks the focus with arrows too, because the terminal may have no colors. Every button has
// three rows, or it would be hard to click.
func (b brush) button(drawn button) widget.Block {
	face, style := b.Stone, ink(b.Text).Background(b.Stone)
	switch drawn.weight {
	case primary:
		face, style = b.Accent, ink(b.Ink).Background(b.Accent).Bold(true)
	case danger:
		style = style.Foreground(b.Alert)
	}
	width := max(drawn.width, drawn.natural())
	if drawn.width > 0 {
		width = drawn.width
	}
	space, blank := width-2*drawn.ends(), strings.Repeat(" ", drawn.ends()-1)
	name := blank + lipgloss.PlaceHorizontal(space, lipgloss.Center, ansi.Truncate(drawn.name(), max(1, space), "…")) + blank
	label := " " + name + " "
	if b.has(drawn.id, drawn.index) {
		face, style = b.Selection, ink(b.Ink).Background(b.Selection).Bold(true)
		label = "▸" + name + "◂"
	}
	return widget.Block{
		Text: strings.Join([]string{
			ink(face).Render(strings.Repeat("▄", width)), style.Render(label), ink(face).Background(b.StoneDark).Render(strings.Repeat("▀", width)),
		}, "\n"),
		Targets: []widget.Target{{ID: drawn.id, Index: drawn.index, Area: image.Rect(0, 0, width, buttonHeight)}},
	}
}

// fitting makes the buttons tighter, and then the last ones keep only their symbols.
func fitting(buttons []button, width int) []button {
	if naturalWidth(buttons) <= width {
		return buttons
	}
	for i := range buttons {
		buttons[i].isTight = true
	}
	for i, one := range buttons {
		if one.isExtra && naturalWidth(buttons) > width {
			buttons[i].label = ""
		}
	}
	for i := len(buttons) - 1; i > 0 && naturalWidth(buttons) > width; i-- {
		buttons[i].label = ""
	}
	return buttons
}

// hasAllNames tells whether a row has space for the names of its buttons.
func hasAllNames(buttons []button, width int) bool {
	return !slices.ContainsFunc(fitting(slices.Clone(buttons), width), func(one button) bool { return one.label == "" })
}

func naturalWidth(buttons []button) int {
	total := buttonGap * (len(buttons) - 1)
	for _, one := range buttons {
		total += one.natural()
	}
	return total
}

// row makes the buttons fill the width together, so their ends line up with what is above. The
// main button, which is the first one, takes all that is left.
func (b brush) row(width int, buttons ...button) widget.Block {
	fitted := fitting(slices.Clone(buttons), width)
	spare := max(0, width-naturalWidth(fitted))
	blocks := make([]widget.Block, len(fitted))
	for i, one := range fitted {
		share := spare / (len(fitted) - i)
		if fitted[0].weight == primary || fitted[0].takesSpare {
			share = spare
		}
		spare -= share
		one.width = one.natural() + share
		if len(fitted) == 1 {
			one.width = width
		}
		blocks[i] = b.button(one)
	}
	return widget.Row(buttonGap, blocks...)
}

// toolbar has buttons with their own widths. The short labels are for where space is short.
func (b brush) toolbar(width int, buttons []button, short []string) widget.Block {
	fitted := slices.Clone(buttons)
	if naturalWidth(fitted) > width {
		for i := range fitted {
			fitted[i].label = short[i]
		}
	}
	fitted = fitting(fitted, width)
	blocks := make([]widget.Block, len(fitted))
	for i, one := range fitted {
		blocks[i] = b.button(one)
	}
	return widget.Row(buttonGap, blocks...)
}

// actions are at the bottom of a well. Where their names do not fit in a line, the last one, which
// is the most dangerous, has its own.
func (b brush) actions(width int, short []string, buttons ...button) widget.Block {
	if naturalWidth(buttons) <= width {
		return b.row(width, buttons...)
	}
	named := slices.Clone(buttons)
	for i := range named {
		named[i].label = short[i]
	}
	if naturalWidth(named) <= width {
		return b.row(width, named...)
	}
	last := len(buttons) - 1
	return widget.Stack(b.row(width, named[:last]...), b.row(width, buttons[last]))
}

// apart keeps something at the bottom of a height.
func apart(above, below widget.Block, height int) widget.Block {
	space := max(0, height-sizeOf(below).Y)
	above = cut(above, space)
	missing := space - sizeOf(above).Y
	if above.Text == "" {
		missing = space
	}
	if missing <= 0 {
		return widget.Stack(above, below)
	}
	blank := widget.Text(strings.Repeat("\n", missing-1))
	if above.Text == "" {
		return widget.Stack(blank, below)
	}
	return widget.Stack(above, blank, below)
}

func cut(block widget.Block, height int) widget.Block {
	lines := strings.Split(block.Text, "\n")
	if len(lines) <= height {
		return block
	}
	block.Text = strings.Join(lines[:height], "\n")
	block.Targets = visible(block.Targets, image.Pt(sizeOf(block).X, height))
	return block
}

// largest returns the first block that fits in a height, or the last one.
func largest(height int, blocks ...func() widget.Block) widget.Block {
	var drawn widget.Block
	for _, draw := range blocks {
		drawn = draw()
		if sizeOf(drawn).Y <= height {
			return drawn
		}
	}
	return cut(drawn, max(1, height))
}

// visible leaves out what was cut, so nothing hidden takes the focus.
func visible(targets []widget.Target, size image.Point) []widget.Target {
	var kept []widget.Target
	for _, target := range targets {
		target.Area = target.Area.Intersect(image.Rectangle{Max: size})
		if !target.Area.Empty() {
			kept = append(kept, target)
		}
	}
	return kept
}

// between puts one text at each end of a line.
func between(left, right string, width int) string {
	space := width - widget.WidthOf(right) - 1
	return fit(left, space) + " " + right
}

func fit(line string, width int) string {
	missing := width - widget.WidthOf(line)
	if missing >= 0 {
		return line + strings.Repeat(" ", missing)
	}
	line = ansi.Truncate(line, max(0, width), "…")
	return line + strings.Repeat(" ", max(0, width-widget.WidthOf(line)))
}

func centered(line string, width int) string {
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, ansi.Truncate(line, max(0, width), "…"))
}

func wrap(text string, width, height int) string {
	lines := strings.Split(ansi.Wrap(text, max(1, width), ""), "\n")
	if len(lines) <= height || height < 1 {
		return strings.Join(lines, "\n")
	}
	last := ansi.Truncate(lines[height-1], max(1, width-1), "")
	lines[height-1] = strings.TrimSuffix(last, ".") + "…"
	return strings.Join(lines[:height], "\n")
}

// paint gives a size and the colors to everything that has none, as the widgets do.
func paint(text string, size image.Point, foreground, background color.Color) string {
	colors, reset, _ := strings.Cut(ink(foreground).Background(background).Render(" "), " ")
	source := strings.Split(text, "\n")
	lines := make([]string, max(0, size.Y))
	for i := range lines {
		line := ""
		if i < len(source) {
			line = source[i]
		}
		lines[i] = fit(line, size.X)
		if colors != "" {
			lines[i] = colors + strings.ReplaceAll(lines[i], reset, reset+colors) + reset
		}
	}
	return strings.Join(lines, "\n")
}

func sizeOf(block widget.Block) image.Point {
	return image.Pt(widget.WidthOf(block.Text), lipgloss.Height(block.Text))
}

func placeAt(block widget.Block, corner image.Point) widget.Placed {
	return widget.Placed{Block: block, Area: image.Rectangle{Min: corner, Max: corner.Add(sizeOf(block))}}
}

func placeInTheMiddle(block widget.Block, space image.Point) widget.Placed {
	corner := space.Sub(sizeOf(block)).Div(2)
	return placeAt(block, image.Pt(max(0, corner.X), max(0, corner.Y)))
}
