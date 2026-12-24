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

const (
	statusTable   = "status"
	restoreButton = "restore"
)

type statusPanel struct {
	text    i18n.Messages
	heading string
	problem string
	table   widget.Table
	run     operations
	managed bool // Elo has something to restore
}

func newStatusPanel(text i18n.Messages, run operations) *statusPanel {
	columns := text.Status
	return &statusPanel{text: text, run: run, table: widget.Table{
		ID:      statusTable,
		Columns: []string{columns.FolderColumn, columns.LinkColumn, columns.OriginalColumn, columns.StateColumn},
	}}
}

func (p *statusPanel) show(data loaded) {
	p.heading, p.problem, p.table.Rows = "", "", nil
	p.managed = data.status.Active != ""
	if data.statusProblem != nil {
		p.problem = explain.Error(data.statusProblem, p.text)
		return
	}
	text := p.text.Status
	p.heading = text.Minecraft(data.status.Minecraft) + "\n" +
		text.ActiveInstance(cmp.Or(string(data.status.Active), "-"))
	if !data.status.IsConsistent() {
		p.problem = p.text.Errors.Inconsistent
	}
	for _, listed := range data.status.Paths {
		p.managed = p.managed || listed.Instance != ""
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
	used := lipgloss.Height(widget.Stack(blocks...).Text)
	var below []widget.Block
	if p.managed {
		restore := widget.Button{ID: restoreButton, Label: p.text.Interface.RestoreOriginals, Focused: focused, Shape: widget.ShapeFor(size.Y)}.Draw(palette)
		used += lipgloss.Height(restore.Text) + 1
		below = []widget.Block{widget.Text(""), restore}
	}
	space := image.Pt(size.X, max(0, size.Y-used))
	p.table.Cursor.MoveTo(p.table.Cursor.Position(), len(p.table.Rows), p.table.VisibleRows(space.Y))
	table := p.table.Draw(palette, space, focused)
	table.Text = lipgloss.NewStyle().Height(space.Y).Render(table.Text)
	return widget.Stack(append(append(blocks, table), below...)...)
}

func (p *statusPanel) tip() tip {
	return tip{title: p.text.Interface.Status, text: p.text.Tips.StatusTable}
}

func (p *statusPanel) press(key string) response {
	switch key {
	case "up":
		p.moveBy(-1)
	case "down":
		p.moveBy(1)
	case "enter":
		return p.restore()
	}
	return response{}
}

func (p *statusPanel) restore() response {
	if !p.managed {
		return response{}
	}
	return response{operation: p.run.deactivate}
}

func (p *statusPanel) moveBy(rows int) {
	p.table.Cursor.MoveBy(rows, len(p.table.Rows), len(p.table.Rows))
}

func (p *statusPanel) click(target widget.Target) response {
	switch target.ID {
	case statusTable:
		p.table.Cursor.MoveTo(target.Index, len(p.table.Rows), len(p.table.Rows))
	case restoreButton:
		return p.restore()
	}
	return response{}
}
