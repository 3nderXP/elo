package tui

import (
	"cmp"
	"image"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// drawMinecraft tells which files the game uses, and lets the user change that.
func (p *settingsPage) drawMinecraft(b brush, size image.Point) widget.Block {
	space := inside(size)
	actions := p.minecraftActions(b, space.X)
	height := space.Y - sizeOf(actions).Y
	if p.data.waitsForMinecraft {
		words := p.text.Folders.Waiting + "\n" + p.launcherInUse() + "\n\n" + p.text.Folders.WaitingPurpose
		return b.wellOf(apart(b.cardOf(widget.Text(wrap(words, space.X-2*padding, height-edges)), space.X), actions, space.Y), size)
	}
	problem, table := p.drawFolderProblem(b, space.X, height), p.drawFolders(b, space.X)
	facts := func() widget.Block { return p.drawStatus(b, space.X) }
	above := largest(height,
		func() widget.Block { return stacked(problem, facts(), table) },
		func() widget.Block { return stacked(problem, table) },
		func() widget.Block { return stacked(problem) },
	)
	if problem.Text == "" {
		above = largest(height, func() widget.Block { return widget.Stack(facts(), table) }, func() widget.Block { return table })
	}
	return b.wellOf(apart(above, actions, space.Y), size)
}

// stacked leaves out what is empty.
func stacked(blocks ...widget.Block) widget.Block {
	var kept []widget.Block
	for _, block := range blocks {
		if block.Text != "" {
			kept = append(kept, block)
		}
	}
	if len(kept) == 0 {
		return widget.Text("")
	}
	return widget.Stack(kept...)
}

// isManaged tells whether Elo has something to give back.
func (p *settingsPage) isManaged() bool {
	if p.data.status.Active != "" {
		return true
	}
	for _, listed := range p.data.status.Paths {
		if listed.Instance != "" {
			return true
		}
	}
	return false
}

func (p *settingsPage) minecraftActions(b brush, width int) widget.Block {
	folder := button{id: folderButton, symbol: folderSymbol, label: p.text.Settings.ChangeDirectory}
	if p.data.waitsForMinecraft {
		folder.label, folder.weight = p.text.Folders.Choose, primary
	}
	buttons := []button{folder, {id: launcherButton, symbol: playSymbol, label: p.text.Launchers.Change}}
	short := []string{folder.label, p.text.Launchers.Change}
	if p.isManaged() {
		buttons = append(buttons, button{id: giveBackButton, symbol: restoreSymbol, label: p.text.Interface.RestoreOriginals})
		short = append(short, p.text.Pages.ShortGiveBack)
	}
	return b.actions(width, short, buttons...)
}

func (p *settingsPage) launcherInUse() string {
	return p.text.Launchers.Current(cmp.Or(p.data.launcher.Name, p.text.Launchers.NotChosen))
}

func (p *settingsPage) drawFolderProblem(b brush, width, height int) widget.Block {
	problem := ""
	switch {
	case p.data.statusProblem != nil:
		problem = explain.Error(p.data.statusProblem, p.text)
	case !p.data.status.IsConsistent():
		problem = p.text.Errors.Inconsistent
	}
	if problem == "" {
		return widget.Text("")
	}
	return b.cardOf(widget.Text(ink(b.Alert).Render(wrap(problem, width-2*padding, max(1, height/2)))), width)
}

func (p *settingsPage) drawStatus(b brush, width int) widget.Block {
	if p.data.statusProblem != nil {
		return widget.Text("")
	}
	inner, text := width-2*padding, p.text.Status
	return b.cardOf(widget.Text(strings.Join([]string{
		fit(text.Minecraft(p.data.status.Minecraft), inner), fit(text.ActiveInstance(cmp.Or(string(p.data.status.Active), "-")), inner), fit(p.launcherInUse(), inner),
	}, "\n")), width)
}

// drawFolders tells where Minecraft gets each folder from. The last column is the first one to go.
func (p *settingsPage) drawFolders(b brush, width int) widget.Block {
	const least, leastWidth, most = 14, 9, 3
	if len(p.data.status.Paths) == 0 {
		return widget.Text("")
	}
	text, inner, folderWidth := p.text.Status, width-2*padding, least
	for _, listed := range p.data.status.Paths {
		folderWidth = min(max(folderWidth, widget.WidthOf(string(listed.Path))+1), inner/2)
	}
	columns := min(most, max(1, (inner-folderWidth)/leastWidth))
	columnWidth := (inner - folderWidth) / columns
	row := func(style lipgloss.Style, cells ...string) string {
		var line strings.Builder
		line.WriteString(fit(cells[0], folderWidth))
		for _, cell := range cells[1 : 1+columns] {
			line.WriteString(fit(ansi.Truncate(cell, columnWidth-1, "…"), columnWidth))
		}
		return style.Render(line.String())
	}
	lines := []string{row(ink(b.Structure).Bold(true), text.FolderColumn, text.LinkColumn, text.StateColumn, text.OriginalColumn)}
	for _, listed := range p.data.status.Paths {
		lines = append(lines, row(ink(b.Text), string(listed.Path), cmp.Or(string(listed.Instance), "-"),
			explain.State(listed.State, text.States), explain.Original(listed.Original, text.Originals)))
	}
	return b.cardOf(widget.Text(strings.Join(lines, "\n")), width)
}
