package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

type Table struct {
	ID      string
	Columns []string
	Rows    [][]string
	Cursor  Cursor
}

const (
	tableHeaderHeight = 2
	columnGap         = 2
)

// VisibleRows tells how many rows fit when the table has this height.
func (t Table) VisibleRows(height int) int {
	return max(0, height-tableHeaderHeight)
}

func (t Table) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	widths := t.columnWidths(size.X)
	header := lipgloss.NewStyle().Foreground(palette.Structure).Bold(true).Render(fit("  "+align(t.Columns, widths), size.X))
	line := lipgloss.NewStyle().Foreground(palette.Stone).Render(strings.Repeat("─", max(0, size.X)))

	rows := make([]string, len(t.Rows))
	for i, row := range t.Rows {
		rows[i] = align(row, widths)
	}
	body := drawRows(palette, t.ID, rows, t.Cursor, image.Pt(size.X, t.VisibleRows(size.Y)), focused)
	return Stack(Text(header), Text(line), body)
}

// columnWidths shortens the first column when the others would not fit.
func (t Table) columnWidths(available int) []int {
	widths := make([]int, len(t.Columns))
	for _, row := range append([][]string{t.Columns}, t.Rows...) {
		for i, cell := range row {
			widths[i] = max(widths[i], lipgloss.Width(cell))
		}
	}
	const markerAndScrollBar, narrowest = 3, 12
	excess := markerAndScrollBar + columnGap*(len(widths)-1) - available
	for _, width := range widths {
		excess += width
	}
	if excess > 0 && len(widths) > 0 {
		widths[0] = max(min(widths[0], narrowest), widths[0]-excess)
	}
	return widths
}

func align(cells []string, widths []int) string {
	aligned := make([]string, len(cells))
	for i, cell := range cells {
		aligned[i] = fit(cell, widths[i])
	}
	return strings.Join(aligned, strings.Repeat(" ", columnGap))
}
