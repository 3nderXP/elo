package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

type Item struct {
	Title  string
	Detail string
	// HasTip adds a button to the row that explains it.
	HasTip bool
}

// RowTip is the target of that button. Its index tells which row.
const RowTip = "row:tip"

const tipLabel = " i "

// List lets the user choose one item. The detail is aligned to the right.
type List struct {
	ID     string
	Items  []Item
	Cursor *Cursor
}

func (l List) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	rows := make([]string, len(l.Items))
	for i, item := range l.Items {
		if item.HasTip {
			item.Detail = tipLabel
		}
		const markerAndScrollBar = 3
		space := size.X - markerAndScrollBar - lipgloss.Width(item.Title) - lipgloss.Width(item.Detail)
		rows[i] = item.Title + strings.Repeat(" ", max(2, space)) + item.Detail
	}
	block := drawRows(palette, l.ID, rows, l.Cursor, size, focused)
	for _, row := range block.Targets {
		if row.ID == l.ID && l.Items[row.Index].HasTip {
			left := row.Area.Max.X - lipgloss.Width(tipLabel)
			block.Targets = append(block.Targets, Target{ID: RowTip, Index: row.Index, Area: image.Rect(left, row.Area.Min.Y, row.Area.Max.X, row.Area.Max.Y)})
		}
	}
	return block
}
