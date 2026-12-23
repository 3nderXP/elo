package tui

import (
	"cmp"
	"image"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const statusTable = "status"

type statusPanel struct {
	text    i18n.Messages
	heading string
	problem string
	table   widget.Table
}

func newStatusPanel(text i18n.Messages) *statusPanel {
	columns := text.Status
	return &statusPanel{text: text, table: widget.Table{
		ID:      statusTable,
		Columns: []string{columns.FolderColumn, columns.LinkColumn, columns.OriginalColumn, columns.StateColumn},
	}}
}

func (p *statusPanel) show(data loaded) {
	p.heading, p.problem, p.table.Rows = "", "", nil
	if data.problem != nil {
		p.problem = explain.Error(data.problem, p.text)
		return
	}
	text := p.text.Status
	p.heading = text.Minecraft(data.status.Minecraft) + "\n" +
		text.ActiveInstance(cmp.Or(string(data.status.Active), "-"))
	if !data.status.IsConsistent() {
		p.problem = p.text.Errors.Inconsistent
	}
	for _, listed := range data.status.Paths {
		p.table.Rows = append(p.table.Rows, []string{
			string(listed.Path),
			cmp.Or(string(listed.Instance), "-"),
			explain.Original(listed.Original, text.Originals),
			explain.State(listed.State, text.States),
		})
	}
	p.moveBy(0)
}

func (p *statusPanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	heading := lipgloss.NewStyle().MaxWidth(size.X).Render(p.heading)
	blocks := []widget.Block{widget.Text(heading)}
	if p.problem != "" {
		problem := lipgloss.NewStyle().Foreground(palette.Alert).Width(size.X).Render(p.problem)
		blocks = append(blocks, widget.Text(problem))
	}
	blocks = append(blocks, widget.Text(""))
	above := lipgloss.Height(widget.Stack(blocks...).Text)
	space := image.Pt(size.X, max(0, size.Y-above))
	p.table.Cursor.MoveTo(p.table.Cursor.Position(), len(p.table.Rows), p.table.VisibleRows(space.Y))
	return widget.Stack(append(blocks, p.table.Draw(palette, space, focused))...)
}

func (p *statusPanel) press(key string) response {
	switch key {
	case "up":
		p.moveBy(-1)
	case "down":
		p.moveBy(1)
	}
	return response{}
}

func (p *statusPanel) moveBy(rows int) {
	p.table.Cursor.MoveBy(rows, len(p.table.Rows), len(p.table.Rows))
}

func (p *statusPanel) click(target widget.Target) response {
	if target.ID == statusTable {
		p.table.Cursor.MoveTo(target.Index, len(p.table.Rows), len(p.table.Rows))
	}
	return response{}
}
