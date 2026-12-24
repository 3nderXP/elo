package tui

import (
	"image"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	helpButton     = "help"
	projectAddress = "https://github.com/3nderXP/elo"
)

// aboutPage tells what Elo is and where its things are.
type aboutPage struct {
	text  i18n.Messages
	facts widget.Facts
}

func newAboutPage(text i18n.Messages, run operations, version string) *aboutPage {
	labels := text.Settings
	return &aboutPage{text: text, facts: widget.Facts{
		{Label: labels.VersionLabel, Value: version},
		{Label: labels.DataLabel, Value: string(run.core.Home)},
		{Label: labels.ProjectLabel, Value: projectAddress},
	}}
}

func (p *aboutPage) show(loaded) {}

func (p *aboutPage) tip() tip {
	return tip{title: p.text.Interface.Help, text: p.text.Interface.HelpText}
}

func (p *aboutPage) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focusedButton := -1
	if focused {
		focusedButton = 0
	}
	content := widget.Stack(
		widget.Text(lipgloss.NewStyle().Width(size.X).Render(p.text.Settings.AboutText)),
		widget.Text(""),
		p.facts.Draw(palette, size.X),
	)
	help := widget.Button{ID: helpButton, Symbol: helpSymbol, Label: p.text.Interface.Help}
	return aboveButtons(content, widget.Buttons(palette, widget.ShapeFor(size.Y), focusedButton, help), size.Y)
}

func (p *aboutPage) press(key string) response {
	if key == "enter" {
		return p.tip().open(p.text)
	}
	return response{}
}

func (p *aboutPage) click(target widget.Target) response {
	if target.ID == helpButton {
		return p.tip().open(p.text)
	}
	return response{}
}
