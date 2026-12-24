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
}

func Text(text string) Block {
	return Block{Text: text}
}

// TargetAt returns the topmost target at a point.
func (b Block) TargetAt(point image.Point) (Target, bool) {
	for i := len(b.Targets) - 1; i >= 0; i-- {
		if point.In(b.Targets[i].Area) {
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
		target.Area = target.Area.Add(offset)
		moved[i] = target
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
	x := 0
	for i, block := range blocks {
		if i > 0 {
			row.Text = lipgloss.JoinHorizontal(lipgloss.Top, row.Text, strings.Repeat(" ", gap))
			x += gap
		}
		row.Text = lipgloss.JoinHorizontal(lipgloss.Top, row.Text, block.Text)
		row.Targets = append(row.Targets, block.targetsMovedBy(image.Pt(x, 0))...)
		x += lipgloss.Width(block.Text)
	}
	return row
}

// Reveal keeps only the middle lines of a block, for a window that is opening.
func Reveal(block Block, height int) Block {
	lines := strings.Split(block.Text, "\n")
	hidden := max(0, len(lines)-max(1, height))
	first := hidden / 2
	return Block{Text: strings.Join(lines[first:len(lines)-(hidden-first)], "\n")}
}

// Centered places a block in the middle of a wider line.
func Centered(width int, block Block) Block {
	margin := max(0, (width-lipgloss.Width(block.Text))/2)
	return Block{
		Text:    lipgloss.NewStyle().MarginLeft(margin).Render(block.Text),
		Targets: block.targetsMovedBy(image.Pt(margin, 0)),
	}
}

// fit makes one line exactly this wide.
func fit(line string, width int) string {
	line = ansi.Truncate(line, max(0, width), "…")
	return line + strings.Repeat(" ", max(0, width-lipgloss.Width(line)))
}

// paint cuts or extends text to a size and gives the colors to every cell that
// has none. Coloring the text directly would leave holes after inner styles.
func paint(text string, size image.Point, foreground, background color.Color) string {
	canvas := lipgloss.NewCanvas(size.X, size.Y)
	canvas.Compose(lipgloss.NewLayer(text))
	for y := range size.Y {
		for x := range size.X {
			cell := canvas.CellAt(x, y)
			if cell.Style.Bg == nil {
				cell.Style.Bg = background
			}
			if cell.Style.Fg == nil {
				cell.Style.Fg = foreground
			}
		}
	}
	return canvas.Render()
}
