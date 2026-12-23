package tui

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/assets/branding"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// panel is the content of a window of the desktop.
type panel interface {
	draw(palette theme.Palette, size image.Point, focused bool) widget.Block
	press(key string) response
	click(target widget.Target) response
	show(data loaded)
}

const menuList = "menu"

type menuItem struct {
	title  string
	detail func() string
	choose func() response
}

type menuPanel struct {
	tagline string
	items   []menuItem
	cursor  widget.Cursor
}

func (m *menuPanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	list := widget.List{ID: menuList, Cursor: m.cursor}
	for _, item := range m.items {
		list.Items = append(list.Items, widget.Item{Title: item.title, Detail: item.detail()})
	}
	logo := lipgloss.NewStyle().Foreground(palette.Selection).Bold(true).Render(strings.TrimRight(branding.Wordmark, " \n"))
	tagline := lipgloss.NewStyle().Foreground(palette.Structure).Render(m.tagline)
	return widget.Stack(
		widget.Centered(size.X, widget.Text(logo)),
		widget.Centered(size.X, widget.Text(tagline)),
		widget.Text(""),
		list.Draw(palette, image.Pt(size.X, len(m.items)), focused),
	)
}

func (m *menuPanel) press(key string) response {
	switch key {
	case "up":
		m.cursor.MoveBy(-1, len(m.items), len(m.items))
	case "down":
		m.cursor.MoveBy(1, len(m.items), len(m.items))
	case "enter":
		return m.items[m.cursor.Position()].choose()
	}
	return response{}
}

func (m *menuPanel) click(target widget.Target) response {
	if target.ID != menuList {
		return response{}
	}
	m.cursor.MoveTo(target.Index, len(m.items), len(m.items))
	return m.items[target.Index].choose()
}

func (m *menuPanel) show(loaded) {}
