package cli

import (
	"fmt"
	"io"
	"strings"
)

// column cuts longer values, so the rows stay aligned.
type column struct {
	title string
	width int
}

type table []column

func (t table) writeHeader(output io.Writer) {
	titles := make([]string, len(t))
	for i, column := range t {
		titles[i] = column.title
	}
	t.writeRow(output, titles...)
}

func (t table) writeRule(output io.Writer) {
	width := len(t) - 1
	for _, column := range t {
		width += column.width
	}
	fmt.Fprintln(output, strings.Repeat("-", width))
}

func (t table) writeRow(output io.Writer, values ...string) {
	cells := make([]string, len(values))
	for i, value := range values {
		cells[i] = fmt.Sprintf("%-*s", t[i].width, cut(value, t[i].width))
	}
	fmt.Fprintln(output, strings.TrimRight(strings.Join(cells, " "), " "))
}

func cut(value string, width int) string {
	characters := []rune(value)
	if len(characters) <= width {
		return value
	}
	return string(characters[:width-3]) + "..."
}
