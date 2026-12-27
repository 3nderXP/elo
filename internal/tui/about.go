package tui

import (
	"image"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const projectAddress = "https://github.com/3nderXP/elo"

// aboutPage tells what Elo is and where its things are.
type aboutPage struct {
	text  string
	facts widget.Facts
}

func newAboutPage(labels i18n.SettingsMessages, home storage.Home, version string) *aboutPage {
	return &aboutPage{text: labels.AboutText, facts: widget.Facts{
		{Label: labels.VersionLabel, Value: version},
		{Label: labels.DataLabel, Value: string(home)},
		{Label: labels.ProjectLabel, Value: projectAddress},
	}}
}

func (p *aboutPage) show(loaded) {}

func (p *aboutPage) tip() tip { return tip{} }

func (p *aboutPage) draw(palette theme.Palette, size image.Point, _ bool) widget.Block {
	return widget.Stack(
		widget.Text(lipgloss.NewStyle().Width(size.X).Render(p.text)),
		widget.Text(""),
		p.facts.Draw(palette, size.X),
	)
}

func (p *aboutPage) press(string) response { return response{} }

func (p *aboutPage) click(widget.Target) response { return response{} }
