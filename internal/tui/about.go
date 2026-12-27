package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

const (
	guideButton     = "guide"
	shortcutButton  = "shortcut"
	updateButton    = "update"
	uninstallButton = "uninstall"
	projectAddress  = "https://github.com/3nderXP/elo"
)

// aboutPage tells what Elo is and where its things are.
type aboutPage struct {
	text    i18n.Messages
	run     operations
	version string
	// newer returns a version that waits to be installed, or nothing.
	newer  func() update.Version
	facts  widget.Facts
	button int
}

func newAboutPage(text i18n.Messages, run operations, version string, newer func() update.Version) *aboutPage {
	labels := text.Settings
	return &aboutPage{text: text, run: run, version: version, newer: newer, facts: widget.Facts{
		{Label: labels.VersionLabel, Value: version},
		{Label: labels.DataLabel, Value: string(run.core.Home)},
		{Label: labels.ProjectLabel, Value: projectAddress},
	}}
}

func (p *aboutPage) buttons() []widget.Button {
	guide := widget.Button{ID: guideButton, Symbol: openSymbol, Label: p.text.Guide.Title}
	if !p.run.core.Program.IsInstalled {
		return []widget.Button{guide}
	}
	update := widget.Button{ID: updateButton, Symbol: repeatSymbol, Label: p.text.Program.LookForUpdate}
	if newer := p.newer(); newer != "" {
		update.Label = p.text.Program.UpdateTo(string(newer))
	}
	shortcut := widget.Button{ID: shortcutButton, Symbol: openSymbol, Label: p.text.Shortcut.Title}
	return []widget.Button{update, guide, shortcut, {ID: uninstallButton, Symbol: closeSymbol, Label: p.text.Program.Uninstall}}
}

func (p *aboutPage) show(loaded) {}

func (p *aboutPage) tip() tip {
	return tip{}
}

func (p *aboutPage) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focusedButton := -1
	if focused {
		focusedButton = p.button
	}
	content := widget.Stack(
		widget.Text(lipgloss.NewStyle().Width(size.X).Render(p.text.Settings.AboutText)),
		widget.Text(""),
		p.facts.Draw(palette, size.X),
	)
	return aboveButtons(content, actionButtons(palette, widget.ShapeFor(size.Y), size.X, focusedButton, p.buttons()...), size.Y)
}

func (p *aboutPage) press(key string) response {
	switch key {
	case "left", "up":
		p.focusButton(p.button - 1)
	case "right", "down":
		p.focusButton(p.button + 1)
	case "enter":
		return p.choose(p.buttons()[p.button].ID)
	}
	return response{}
}

func (p *aboutPage) focusButton(position int) {
	p.button = max(0, min(position, len(p.buttons())-1))
}

func (p *aboutPage) click(target widget.Target) response { return p.choose(target.ID) }

func (p *aboutPage) choose(button string) response {
	switch button {
	case guideButton:
		return response{effect: func() tea.Msg { return guideRequested{} }}
	case shortcutButton:
		return response{operation: p.run.changeShortcut}
	case updateButton:
		return response{operation: p.run.updateProgram(p.version)}
	case uninstallButton:
		return response{operation: p.run.uninstallProgram}
	}
	return response{}
}
