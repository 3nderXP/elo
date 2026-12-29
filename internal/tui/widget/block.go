// Package widget draws the pieces of the interactive interface. Widgets hold no
// colors or text of their own: both come from the caller.
package widget

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Block is drawn text plus the areas of it that react to the mouse.
type Block struct {
	Text    string
	Targets []Target
}

// Target is an area that reacts to the mouse. Index tells rows of a list apart.
type Target struct {
	ID    string
	Index int
	Area  image.Rectangle
	// Scroll is what a scroll bar or a scroll area moves.
	Scroll *Scroll
}

// MovedBy puts a target where its block is.
func (t Target) MovedBy(offset image.Point) Target {
	t.Area = t.Area.Add(offset)
	return t
}

func Text(text string) Block {
	return Block{Text: text}
}

// TargetAt returns the topmost target at a point that a click can use.
func (b Block) TargetAt(point image.Point) (Target, bool) {
	for i := len(b.Targets) - 1; i >= 0; i-- {
		if b.Targets[i].ID != ScrollArea && point.In(b.Targets[i].Area) {
			return b.Targets[i], true
		}
	}
	return Target{}, false
}

// Find returns the target with an identity at a point, even one below others.
func (b Block) Find(id string, point image.Point) (Target, bool) {
	at := slices.IndexFunc(b.Targets, func(target Target) bool { return target.ID == id && point.In(target.Area) })
	if at < 0 {
		return Target{}, false
	}
	return b.Targets[at], true
}

func (b Block) targetsMovedBy(offset image.Point) []Target {
	moved := make([]Target, len(b.Targets))
	for i, target := range b.Targets {
		moved[i] = target.MovedBy(offset)
	}
	return moved
}

// Stack places blocks from top to bottom.
func Stack(blocks ...Block) Block {
	var stacked Block
	texts := make([]string, len(blocks))
	y := 0
	for i, block := range blocks {
		texts[i] = block.Text
		stacked.Targets = append(stacked.Targets, block.targetsMovedBy(image.Pt(0, y))...)
		y += lipgloss.Height(block.Text)
	}
	stacked.Text = strings.Join(texts, "\n")
	return stacked
}

// Row places blocks from left to right, with a gap between them.
func Row(gap int, blocks ...Block) Block {
	var row Block
	var lines rowLines
	x := 0
	for _, block := range blocks {
		if x > 0 {
			x += gap
		}
		row.Targets = append(row.Targets, block.targetsMovedBy(image.Pt(x, 0))...)
		x = lines.add(x, block.Text)
	}
	row.Text = strings.Join(lines.texts, "\n")
	return row
}

// rowLines remembers the width of each line, because measuring text takes most of the
// time of a frame.
type rowLines struct {
	texts  []string
	widths []int
}

// add puts a text at a column, and returns the width of the result.
func (r *rowLines) add(column int, text string) int {
	widest := column
	i := 0
	for line := range strings.SplitSeq(text, "\n") {
		if i == len(r.texts) {
			r.texts, r.widths = append(r.texts, ""), append(r.widths, 0)
		}
		width := column + WidthOf(line)
		r.texts[i] += strings.Repeat(" ", column-r.widths[i]) + line
		r.widths[i] = width
		widest = max(widest, width)
		i++
	}
	return widest
}

// Reveal keeps only the middle lines of a block, for a window that is opening.
func Reveal(block Block, height int) Block {
	lines := strings.Split(block.Text, "\n")
	hidden := max(0, len(lines)-max(1, height))
	first := hidden / 2
	return Block{Text: strings.Join(lines[first:len(lines)-(hidden-first)], "\n")}
}

// CutColumns leaves out what is beyond a width, without a sign of it, for a window that is growing.
func CutColumns(block Block, width int) Block {
	lines := strings.Split(block.Text, "\n")
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, max(0, width), "")
	}
	block.Text = strings.Join(lines, "\n")
	return block
}

func indent(text string, width int) string {
	margin := strings.Repeat(" ", width)
	return margin + strings.ReplaceAll(text, "\n", "\n"+margin)
}

// Centered places a block in the middle of a wider line.
func Centered(width int, block Block) Block {
	margin := max(0, (width-WidthOf(block.Text))/2)
	return Block{
		Text:    indent(block.Text, margin),
		Targets: block.targetsMovedBy(image.Pt(margin, 0)),
	}
}

// lineAt returns an empty line beyond the last one.
func lineAt(lines []string, i int) string {
	if i < 0 || i >= len(lines) {
		return ""
	}
	return lines[i]
}

// fit makes one line exactly this wide.
func fit(line string, width int) string {
	missing := width - WidthOf(line)
	if missing >= 0 {
		return line + strings.Repeat(" ", missing)
	}
	line = ansi.Truncate(line, max(0, width), "…")
	return line + strings.Repeat(" ", max(0, width-WidthOf(line)))
}

// paint cuts or extends text to a size and gives the colors to everything that has
// none. Inner styles end with a reset, so the colors start again after each one.
func paint(text string, size image.Point, foreground, background color.Color) string {
	colors, reset, _ := strings.Cut(lipgloss.NewStyle().Foreground(foreground).Background(background).Render(" "), " ")
	source := strings.Split(text, "\n")
	lines := make([]string, size.Y)
	for i := range lines {
		line := ""
		if i < len(source) {
			line = source[i]
		}
		line = fit(line, size.X)
		if colors != "" {
			line = colors + strings.ReplaceAll(line, reset, reset+colors) + reset
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}
