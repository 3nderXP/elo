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
	statusTable    = "status"
	restoreButton  = "restore"
	folderButton   = "folder"
	launcherButton = "launcher"
)

// statusPage tells which files the game uses, and lets the user change that.
type statusPage struct {
	text    i18n.Messages
	heading string
	problem string
	table   widget.Table
	run     operations
	managed bool // Elo has something to restore
	waits   bool // for the user to have Minecraft
	button  int
}

func newStatusPage(text i18n.Messages, run operations) *statusPage {
	columns := text.Status
	return &statusPage{text: text, run: run, table: widget.Table{Cursor: &widget.Cursor{},
		ID:      statusTable,
		Columns: []string{columns.FolderColumn, columns.LinkColumn, columns.OriginalColumn, columns.StateColumn},
	}}
}

func (p *statusPage) show(data loaded) {
	p.heading, p.problem, p.table.Rows = "", "", nil
	p.managed, p.waits = data.status.Active != "", data.waitsForMinecraft
	launcher := p.text.Launchers.Current(cmp.Or(data.launcher.Name, p.text.Launchers.NotChosen))
	if p.waits {
		p.heading = p.text.Folders.Waiting + "\n" + launcher + "\n\n" + p.text.Folders.WaitingPurpose
		return
	}
	if data.statusProblem != nil {
		p.problem = explain.Error(data.statusProblem, p.text)
		return
	}
	text := p.text.Status
	p.heading = text.Minecraft(data.status.Minecraft) + "\n" +
		text.ActiveInstance(cmp.Or(string(data.status.Active), "-")) + "\n" +
		launcher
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

func (p *statusPage) buttons() []widget.Button {
	folder := p.text.Settings.ChangeDirectory
	if p.waits {
		folder = p.text.Folders.Choose
	}
	choices := []widget.Button{
		{ID: folderButton, Symbol: folderSymbol, Label: folder},
		{ID: launcherButton, Symbol: playSymbol, Label: p.text.Launchers.Change},
	}
	if !p.managed {
		return choices
	}
	return append([]widget.Button{{ID: restoreButton, Symbol: restoreSymbol, Label: p.text.Interface.RestoreOriginals}}, choices...)
}

func (p *statusPage) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	above := lipgloss.NewStyle().Width(size.X).Render(p.heading)
	if p.problem != "" {
		above += "\n" + lipgloss.NewStyle().Foreground(palette.Alert).Width(size.X).Render(p.problem)
	}
	focusedButton := -1
	if focused {
		p.focusButton(p.button)
		focusedButton = p.button
	}
	buttons := actionButtons(palette, widget.ShapeFor(size.Y), size.X, focusedButton, p.buttons()...)
	if p.waits {
		return aboveButtons(widget.Text(above), buttons, size.Y)
	}
	const gaps = 2
	space := image.Pt(size.X, max(0, size.Y-lipgloss.Height(above)-lipgloss.Height(buttons.Text)-gaps))
	table := p.table.Draw(palette, space, focused)
	return aboveButtons(widget.Stack(widget.Text(above), widget.Text(""), table), buttons, size.Y)
}

func (p *statusPage) tip() tip {
	return tip{title: p.text.Settings.Minecraft, text: p.text.Tips.StatusTable}
}

func (p *statusPage) press(key string) response {
	if rows, vertical := rowsOf(key); vertical {
		p.moveBy(rows)
		return response{}
	}
	switch key {
	case "left":
		p.focusButton(p.button - 1)
	case "right":
		p.focusButton(p.button + 1)
	case "enter":
		return p.choose(p.buttons()[p.button].ID)
	}
	return response{}
}

func (p *statusPage) focusButton(position int) {
	p.button = max(0, min(position, len(p.buttons())-1))
}

func (p *statusPage) moveBy(rows int) {
	p.table.Cursor.MoveBy(rows, len(p.table.Rows))
}

func (p *statusPage) click(target widget.Target) response {
	if target.ID == statusTable {
		p.table.Cursor.MoveTo(target.Index, len(p.table.Rows))
		return response{}
	}
	return p.choose(target.ID)
}

func (p *statusPage) choose(button string) response {
	switch button {
	case restoreButton:
		return response{operation: p.run.deactivate}
	case folderButton:
		return response{operation: p.run.changeFolder}
	case launcherButton:
		return response{operation: p.run.changeLauncher}
	}
	return response{}
}
