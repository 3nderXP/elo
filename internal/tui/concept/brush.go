package concept

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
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
//   - areas are told apart by color and space, never by a frame inside another.
type brush struct {
	theme.Palette
	raised, sunken color.Color
	focus          spot
}

func newBrush(palette theme.Palette, focus spot) brush {
	return brush{
		Palette: palette, focus: focus,
		raised: mix(palette.Panel, palette.Stone, 45), sunken: mix(palette.Panel, palette.Ink, 35),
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

type weight int

const (
	secondary weight = iota
	primary
)

type button struct {
	id     string
	index  int
	symbol string
	label  string
	weight weight
	shape  widget.Shape
	width  int
}

// button marks the focus with arrows too, because the terminal may have no colors.
func (b brush) button(drawn button) widget.Block {
	face, style := b.Stone, ink(b.Text).Background(b.Stone)
	if drawn.weight == primary {
		face, style = b.Accent, ink(b.Ink).Background(b.Accent).Bold(true)
	}
	const ends = 4
	name := strings.TrimSpace(drawn.symbol + " " + drawn.label)
	name = lipgloss.PlaceHorizontal(drawn.width-ends, lipgloss.Center, name)
	label := "  " + name + "  "
	if b.has(drawn.id, drawn.index) {
		face, style = b.Selection, ink(b.Ink).Background(b.Selection).Bold(true)
		label = "▸ " + name + " ◂"
	}
	width := lipgloss.Width(label)
	lines := []string{style.Render(label), ink(b.StoneDark).Render(strings.Repeat("▀", width))}
	if drawn.shape == widget.Tall {
		half := strings.Repeat("▄", width)
		lines = []string{ink(face).Render(half), style.Render(label), ink(face).Background(b.StoneDark).Render(strings.Repeat("▀", width))}
	}
	return widget.Block{
		Text:    strings.Join(lines, "\n"),
		Targets: []widget.Target{{ID: drawn.id, Index: drawn.index, Area: image.Rect(0, 0, width, len(lines))}},
	}
}

// Distances between everything. A row is as tall as two columns are wide.
const (
	gapX = 2
	gapY = 1
)

// box is a surface with the same margin on every side, and no border.
func (b brush) box(content widget.Block, size image.Point, surface color.Color) widget.Block {
	inside := widget.Stack(widget.Text(""), widget.Row(0, widget.Text(strings.Repeat(" ", gapX)), content))
	inside.Text = paint(inside.Text, size, b.Text, surface)
	inside.Targets = visible(inside.Targets, size)
	return inside
}

func insideBox(size image.Point) image.Point { return size.Sub(image.Pt(2*gapX, 2*gapY)) }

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
	space := width - lipgloss.Width(right) - 1
	return fit(left, space) + " " + right
}

func fit(line string, width int) string {
	missing := width - lipgloss.Width(line)
	if missing >= 0 {
		return line + strings.Repeat(" ", missing)
	}
	line = ansi.Truncate(line, max(0, width), "…")
	return line + strings.Repeat(" ", max(0, width-lipgloss.Width(line)))
}

func wrap(text string, width, height int) string {
	lines := strings.Split(ansi.Wrap(text, max(1, width), ""), "\n")
	if len(lines) <= height || height < 1 {
		return strings.Join(lines, "\n")
	}
	lines[height-1] = ansi.Truncate(lines[height-1], max(1, width-1), "") + "…"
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
	return image.Pt(lipgloss.Width(block.Text), lipgloss.Height(block.Text))
}

func placeAt(block widget.Block, corner image.Point) widget.Placed {
	return widget.Placed{Block: block, Area: image.Rectangle{Min: corner, Max: corner.Add(sizeOf(block))}}
}
