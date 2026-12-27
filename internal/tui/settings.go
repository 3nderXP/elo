package tui

import (
	"image"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

// Areas of the settings that take the focus.
const (
	pagesArea = iota
	pageArea
	settingsAreas
)

// page is one of the tabs of the settings.
type page struct {
	tab     widget.TabItem
	content panel
}

// settingsPanel has everything that applies to all of Elo, one page at a time.
type settingsPanel struct {
	pages  []page
	chosen int
	area   int
}

func newSettingsPanel(text i18n.Messages, run operations, themes theme.Catalog, version string, newer func() update.Version, current func() settings.Preferences) *settingsPanel {
	labels := text.Settings
	return &settingsPanel{area: pageArea, pages: []page{
		{widget.TabItem{Symbol: appearanceSymbol, Label: labels.Appearance}, newAppearancePage(labels, themes, run.core.Program.IsInstalled, current)},
		{widget.TabItem{Symbol: addonsSymbol, Label: text.Interface.Addons}, newAddonsPage(text, current)},
		{widget.TabItem{Symbol: blockSymbol, Label: labels.Files}, newFilesPage(text, run)},
		{widget.TabItem{Symbol: folderSymbol, Label: labels.Minecraft}, newStatusPage(text, run)},
		{widget.TabItem{Symbol: systemSymbol, Label: labels.System}, newSystemPage(text, run, version, newer, current)},
		{widget.TabItem{Symbol: helpSymbol, Label: labels.About}, newAboutPage(labels, run.core.Home, version)},
	}}
}

func (p *settingsPanel) content() panel { return p.pages[p.chosen].content }

func (p *settingsPanel) show(data loaded) {
	for _, page := range p.pages {
		page.content.show(data)
	}
}

func (p *settingsPanel) areas() (focused, total int) { return p.area, settingsAreas }

func (p *settingsPanel) focus(area int) { p.area = area }

func (p *settingsPanel) tip() tip { return p.content().tip() }

func (p *settingsPanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	tabs := widget.Tabs{Chosen: p.chosen}
	for _, page := range p.pages {
		tabs.Items = append(tabs.Items, page.tab)
	}
	const gap = 1
	space := image.Pt(size.X, max(0, size.Y-widget.TabsHeight-gap))
	return widget.Stack(
		tabs.Draw(palette, size.X, focused && p.area == pagesArea),
		widget.Text(""),
		p.content().draw(palette, space, focused && p.area == pageArea),
	)
}

func (p *settingsPanel) press(key string) response {
	if p.area == pageArea {
		return p.content().press(key)
	}
	switch key {
	case "left":
		p.open(p.chosen - 1)
	case "right":
		p.open(p.chosen + 1)
	case "down", "enter":
		p.area = pageArea
	}
	return response{}
}

func (p *settingsPanel) open(position int) { p.chosen = max(0, min(position, len(p.pages)-1)) }

func (p *settingsPanel) click(target widget.Target) response {
	if target.ID == widget.Tab {
		p.open(target.Index)
		p.area = pagesArea
		return response{}
	}
	p.area = pageArea
	return p.content().click(target)
}
