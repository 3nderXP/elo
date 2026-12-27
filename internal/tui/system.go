package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

const (
	guideButton     = "guide"
	updateButton    = "update"
	uninstallButton = "uninstall"
)

// systemPage has how Elo works on this computer: when it closes, how it opens, and the program
// itself. Its choices come first, and what it can do is in the buttons below them.
type systemPage struct {
	text    i18n.Messages
	run     operations
	version string
	// newer returns a version that waits to be installed, or nothing.
	newer     func() update.Version
	choices   *preferencesPage
	onButtons bool
	button    int
}

func newSystemPage(text i18n.Messages, run operations, version string, newer func() update.Version, current func() settings.Preferences) *systemPage {
	choices := []preference{afterPlayPreference(text.Settings)}
	if run.core.Program.IsInstalled {
		choices = append(choices, shortcutPreference(text, run), titleBarPreference(text.Settings))
	}
	return &systemPage{
		text: text, run: run, version: version, newer: newer,
		choices: &preferencesPage{current: current, preferences: choices},
	}
}

func (p *systemPage) buttons() []widget.Button {
	guide := widget.Button{ID: guideButton, Symbol: openSymbol, Label: p.text.Guide.Title}
	if !p.run.core.Program.IsInstalled {
		return []widget.Button{guide}
	}
	update := widget.Button{ID: updateButton, Symbol: repeatSymbol, Label: p.text.Program.LookForUpdate}
	if newer := p.newer(); newer != "" {
		update.Label = p.text.Program.UpdateTo(string(newer))
	}
	return []widget.Button{update, guide, {ID: uninstallButton, Symbol: closeSymbol, Label: p.text.Program.Uninstall}}
}

func (p *systemPage) show(data loaded) { p.choices.show(data) }

func (p *systemPage) tip() tip { return tip{} }

func (p *systemPage) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focusedButton := -1
	if focused && p.onButtons {
		focusedButton = p.button
	}
	const gap = 1
	buttons := p.drawButtons(palette, image.Pt(size.X, size.Y-gap-p.choices.height()), focusedButton)
	space := image.Pt(size.X, max(0, size.Y-gap-lipgloss.Height(buttons.Text)))
	return aboveButtons(p.choices.draw(palette, space, focused && !p.onButtons), buttons, size.Y)
}

// drawButtons leaves the choices the room that they need: the buttons get lower, and then only the
// focused one keeps its name.
func (p *systemPage) drawButtons(palette theme.Palette, size image.Point, focused int) widget.Block {
	buttons := p.buttons()
	for _, shape := range []widget.Shape{widget.Tall, widget.Flat} {
		drawn := actionButtons(palette, shape, size.X, focused, buttons...)
		if lipgloss.Height(drawn.Text) <= size.Y {
			return drawn
		}
	}
	for i := range buttons {
		if i != focused {
			buttons[i].Label = ""
		}
	}
	row := widget.Buttons(palette, widget.Flat, focused, buttons...)
	if focused < 0 || lipgloss.Width(row.Text) <= size.X {
		return row
	}
	buttons[focused].Label = ""
	return widget.Buttons(palette, widget.Flat, focused, buttons...)
}

func (p *systemPage) press(key string) response {
	if p.onButtons {
		return p.pressButton(key)
	}
	if rows, isVertical := rowsOf(key); isVertical && rows > 0 && p.choices.isAtTheEnd() {
		p.onButtons = true
		return response{}
	}
	return p.choices.press(key)
}

func (p *systemPage) pressButton(key string) response {
	rows, _ := rowsOf(key)
	if rows < 0 && p.button == 0 {
		p.onButtons = false
		return response{}
	}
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

func (p *systemPage) focusButton(position int) {
	p.button = max(0, min(position, len(p.buttons())-1))
}

func (p *systemPage) click(target widget.Target) response {
	if answer := p.choose(target.ID); answer.effect != nil || answer.operation != nil {
		return answer
	}
	p.onButtons = false
	return p.choices.click(target)
}

func (p *systemPage) choose(button string) response {
	switch button {
	case guideButton:
		return response{effect: func() tea.Msg { return guideRequested{} }}
	case updateButton:
		return response{operation: p.run.updateProgram(p.version)}
	case uninstallButton:
		return response{operation: p.run.uninstallProgram}
	}
	return response{}
}
