package tui

import (
	"cmp"
	"image"
	"slices"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	instanceTable = "instances"

	activateButton   = "activate"
	createButton     = "create"
	deactivateButton = "deactivate"
	removeButton     = "remove"
)

type instancesPanel struct {
	text      i18n.Messages
	run       operations
	instances []instance.Instance
	table     widget.Table
	buttons   []widget.Button
	button    int
}

func newInstancesPanel(text i18n.Messages, run operations) *instancesPanel {
	columns := text.Instances
	return &instancesPanel{
		text: text,
		run:  run,
		table: widget.Table{
			ID:      instanceTable,
			Columns: []string{columns.NameColumn, columns.VersionColumn, columns.LoaderColumn, columns.StatusColumn},
		},
		buttons: []widget.Button{
			{ID: activateButton, Label: text.Interface.Activate},
			{ID: createButton, Label: text.Interface.Create},
			{ID: deactivateButton, Label: text.Interface.Deactivate},
			{ID: removeButton, Label: text.Interface.Remove},
		},
	}
}

func (p *instancesPanel) show(data loaded) {
	p.instances = data.instances
	p.table.Rows = nil
	for _, listed := range data.instances {
		status := "-"
		if listed.Active {
			status = p.text.Instances.Active
		}
		p.table.Rows = append(p.table.Rows, []string{
			string(listed.Name),
			string(cmp.Or(listed.MinecraftVersion, "-")),
			string(cmp.Or(listed.Loader, "-")),
			status,
		})
	}
	p.moveBy(0)
}

func (p *instancesPanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focusedButton := -1
	if focused {
		focusedButton = p.button
	}
	buttons := widget.Buttons(palette, focusedButton, p.buttons...)
	above := image.Pt(size.X, max(0, size.Y-lipgloss.Height(buttons.Text)-1))
	return widget.Stack(p.drawTable(palette, above, focused), widget.Text(""), buttons)
}

func (p *instancesPanel) drawTable(palette theme.Palette, size image.Point, focused bool) widget.Block {
	filling := lipgloss.NewStyle().Height(size.Y)
	if len(p.instances) == 0 {
		empty := filling.Foreground(palette.Muted).Width(size.X)
		return widget.Text(empty.Render(p.text.Interface.EmptyLibrary))
	}
	// Only here is it known how many rows fit, so the scroll is settled here.
	p.table.Cursor.MoveTo(p.table.Cursor.Position(), len(p.table.Rows), p.table.VisibleRows(size.Y))
	table := p.table.Draw(palette, size, focused)
	table.Text = filling.Render(table.Text)
	return table
}

func (p *instancesPanel) press(key string) response {
	switch key {
	case "up":
		p.moveBy(-1)
	case "down":
		p.moveBy(1)
	case "left":
		p.button = max(0, p.button-1)
	case "right":
		p.button = min(len(p.buttons)-1, p.button+1)
	case "enter":
		return p.choose(p.buttons[p.button].ID)
	}
	return response{}
}

func (p *instancesPanel) moveBy(rows int) {
	p.table.Cursor.MoveBy(rows, len(p.table.Rows), len(p.table.Rows))
}

func (p *instancesPanel) click(target widget.Target) response {
	if target.ID == instanceTable {
		p.table.Cursor.MoveTo(target.Index, len(p.table.Rows), len(p.table.Rows))
		return response{}
	}
	p.button = max(0, slices.IndexFunc(p.buttons, func(button widget.Button) bool { return button.ID == target.ID }))
	return p.choose(target.ID)
}

func (p *instancesPanel) choose(button string) response {
	switch button {
	case createButton:
		return response{overlay: newInstanceForm(p.text.Interface, p.run)}
	case deactivateButton:
		return response{operation: p.run.deactivate}
	}
	if len(p.instances) == 0 {
		return response{}
	}
	selected := p.instances[p.table.Cursor.Position()].Name
	switch button {
	case activateButton:
		return response{operation: p.run.activate(selected)}
	case removeButton:
		return response{operation: p.run.remove(selected)}
	}
	return response{}
}
