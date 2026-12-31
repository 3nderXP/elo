package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// column has the width that programs get. The columns of a terminal are as wide as their content.
type column struct {
	title string
	width int
}

type table struct {
	columns []column
	// hasRule tells whether programs get a line below the titles.
	hasRule bool
	// keepsLonger tells whether programs get the values that do not fit whole.
	keepsLonger bool
	rows        [][]cell
}

type cell struct {
	text  string
	tone  tone
	isTag bool
}

const (
	nothing = "-"
	// betweenColumns also goes before the first one.
	betweenColumns = "  "
	narrowest      = 8
)

func plain(text string) cell { return cell{text: text} }

// tag is a value that comes from a short list, such as a state.
func tag(text string, chosen tone) cell { return cell{text: text, tone: chosen, isTag: true} }

func (t *table) add(cells ...cell) { t.rows = append(t.rows, cells) }

func (o Output) show(t table) {
	if o.IsTerminal {
		t.draw(o)
		return
	}
	t.write(o)
}

func (t table) titles() []cell {
	titles := make([]cell, len(t.columns))
	for i, column := range t.columns {
		titles[i] = cell{text: column.title, tone: heading}
	}
	return titles
}

func (t table) write(output Output) {
	t.writeRow(output, t.titles())
	if t.hasRule {
		width := len(t.columns) - 1
		for _, column := range t.columns {
			width += column.width
		}
		fmt.Fprintln(output, strings.Repeat("-", width))
	}
	for _, row := range t.rows {
		t.writeRow(output, row)
	}
}

func (t table) writeRow(output Output, row []cell) {
	texts := make([]string, len(row))
	for i, cell := range row {
		width := t.columns[i].width
		text := cell.text
		if !t.keepsLonger {
			text = cut(text, width)
		}
		texts[i] = fmt.Sprintf("%-*s", width, text)
	}
	fmt.Fprintln(output, strings.TrimRight(strings.Join(texts, " "), " "))
}

func cut(value string, width int) string {
	characters := []rune(value)
	if len(characters) <= width {
		return value
	}
	return string(characters[:width-3]) + "..."
}

func (t table) draw(output Output) {
	widths := t.widths(output.Width)
	rules := make([]cell, len(widths))
	for i, width := range widths {
		rules[i] = cell{text: strings.Repeat("─", width), tone: faint}
	}
	for _, row := range slices.Concat([][]cell{t.titles(), rules}, t.rows) {
		drawRow(output, row, widths)
	}
}

func drawRow(output Output, row []cell, widths []int) {
	var line strings.Builder
	for i, cell := range row {
		text := cell.fitted(widths[i])
		line.WriteString(betweenColumns + output.paint(text, cell.shownTone()))
		if i < len(row)-1 {
			line.WriteString(strings.Repeat(" ", widths[i]-ansi.StringWidth(text)))
		}
	}
	fmt.Fprintln(output, line.String())
}

// widths takes from the widest columns when the window is narrow.
func (t table) widths(window int) []int {
	widths := make([]int, len(t.columns))
	total := len(widths) * len(betweenColumns)
	for i := range widths {
		for _, row := range append(t.rows, t.titles()) {
			widths[i] = max(widths[i], row[i].width())
		}
		total += widths[i]
	}
	for ; window > 0 && total > window; total-- {
		widest := slices.Index(widths, slices.Max(widths))
		if widths[widest] <= narrowest {
			break
		}
		widths[widest]--
	}
	return widths
}

func (c cell) shownTone() tone {
	if c.text == nothing {
		return faint
	}
	return c.tone
}

func (c cell) width() int { return ansi.StringWidth(c.drawn(c.text)) }

func (c cell) fitted(width int) string {
	outside := c.width() - ansi.StringWidth(c.text)
	return c.drawn(ansi.Truncate(c.text, width-outside, "…"))
}

func (c cell) drawn(text string) string {
	if !c.isTag || c.text == nothing || c.text == "" {
		return text
	}
	return "[" + text + "]"
}
