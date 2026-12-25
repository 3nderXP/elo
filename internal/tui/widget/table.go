package widget

import (
	"image"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

type Table struct {
	ID      string
	Columns []string
	Rows    [][]string
	Cursor  *Cursor
}

// TableHeaderHeight is the space above the rows.
const TableHeaderHeight = 2

const (
	columnGap          = 2
	narrowestColumn    = 12
	markerAndScrollBar = 3
)

func (t Table) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	widths := columnsThatFit(t.columnWidths(), size.X)
	header := lipgloss.NewStyle().Foreground(palette.Structure).Bold(true).Render(fit("  "+align(t.Columns, widths), size.X))
	line := lipgloss.NewStyle().Foreground(palette.Stone).Render(strings.Repeat("─", max(0, size.X)))

	rows := make([]string, len(t.Rows))
	for i, row := range t.Rows {
		rows[i] = align(row, widths)
	}
	body := drawRows(palette, t.ID, rows, t.Cursor, image.Pt(size.X, max(0, size.Y-TableHeaderHeight)), focused)
	return Stack(Text(header), Text(line), body)
}

func (t Table) columnWidths() []int {
	widths := make([]int, len(t.Columns))
	for _, row := range append([][]string{t.Columns}, t.Rows...) {
		for i, cell := range row {
			widths[i] = max(widths[i], lipgloss.Width(cell))
		}
	}
	return widths
}

// columnsThatFit shortens the widest columns. The last ones give their space when that is
// not enough, because a column with only an ellipsis says nothing.
func columnsThatFit(widths []int, available int) []int {
	for len(widths) > 1 && widthOfRow(narrowed(widths, 0)) > available {
		widths = widths[:len(widths)-1]
	}
	return narrowed(widths, available)
}

func narrowed(widths []int, available int) []int {
	widths = slices.Clone(widths)
	for excess := widthOfRow(widths) - available; excess > 0; excess-- {
		widest := slices.Index(widths, slices.Max(widths))
		if widths[widest] <= narrowestColumn {
			break
		}
		widths[widest]--
	}
	return widths
}

func widthOfRow(widths []int) int {
	total := markerAndScrollBar + columnGap*(len(widths)-1)
	for _, width := range widths {
		total += width
	}
	return total
}

func align(cells []string, widths []int) string {
	aligned := make([]string, len(widths))
	for i, width := range widths {
		aligned[i] = fit(cells[i], width)
	}
	return strings.Join(aligned, strings.Repeat(" ", columnGap))
}
