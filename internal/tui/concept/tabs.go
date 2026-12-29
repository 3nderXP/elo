package concept

import (
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// pageTabs are the parts of the open page, if it has any.
func (c *Concept) pageTabs() (id string, parts []slot) {
	switch c.section {
	case addonsSection:
		text := c.text.Browser
		return kindTab, []slot{
			{symbol: "◈", label: text.Mods}, {symbol: "▧", label: text.ResourcePacks}, {symbol: "☼", label: text.Shaders}, {symbol: "▣", label: text.Modpacks},
		}
	case settingsSection:
		text := c.text.Settings
		return groupTab, []slot{
			{symbol: "◐", label: text.Appearance}, {symbol: "◈", label: c.text.Interface.Addons}, {symbol: "▣", label: text.Files},
			{symbol: "▤", label: text.Minecraft}, {symbol: "◫", label: text.System}, {symbol: "?", label: text.About},
		}
	}
	return "", nil
}

// drawTabs is part of the title bar of the window. The chosen tab has the color of the inside of the
// window and opens into it.
func (c *Concept) drawTabs(palette theme.Palette, width int) widget.Block {
	id, parts := c.pageTabs()
	if len(parts) == 0 {
		return widget.Text("")
	}
	b, l, height := newBrush(palette, c.focused(), c.profile), c.list(id), c.tabHeight()
	l.show(len(parts), 1, len(parts))
	pieces, left := [][]string{b.bar(tabGap, height)}, tabGap
	var block widget.Block
	for i, label := range tabNames(parts, l.chosen(), width-2*tabGap) {
		end := left + lipgloss.Width(label)
		block.Targets = append(block.Targets, widget.Target{ID: id, Index: i, Area: image.Rect(left, 0, end, height)})
		pieces = append(pieces, b.tab(spot{id, i}, label, i == l.chosen(), height), b.bar(tabGap, height))
		left = end + tabGap
	}
	pieces = append(pieces, b.bar(max(0, width-left), height))
	rows := make([]string, height)
	for i := range rows {
		for _, piece := range pieces {
			rows[i] += piece[i]
		}
	}
	block.Text = strings.Join(rows, "\n")
	return block
}

const tabGap = 1

// tabHeight leaves the rows to the content of the smallest terminals.
func (c *Concept) tabHeight() int {
	const enough = 22
	switch {
	case c.hasTallBars():
		return 3
	case c.size.Y >= enough:
		return 2
	}
	return 1
}

// tabNames has less space around the names where they would not fit, and then only the symbols of
// the tabs that are not chosen.
func tabNames(parts []slot, chosen, width int) []string {
	named := func(margin string) []string {
		labels := make([]string, len(parts))
		for i, part := range parts {
			labels[i] = margin + part.symbol + " " + part.label + margin
		}
		return labels
	}
	for _, margin := range []string{"  ", " "} {
		labels := named(margin)
		if lipgloss.Width(strings.Join(labels, strings.Repeat(" ", tabGap))) <= width {
			return labels
		}
	}
	labels := named(" ")
	for i, part := range parts {
		if i != chosen {
			labels[i] = " " + part.symbol + " "
		}
	}
	return labels
}

// tabLook has a light above only for the chosen tab, which makes it one pixel taller.
type tabLook struct {
	face, light color.Color
	style       lipgloss.Style
}

func (b brush) tab(at spot, label string, isChosen bool, height int) []string {
	look, marker := tabLook{face: b.StoneDark, style: ink(b.Muted)}, ""
	if isChosen {
		look = tabLook{face: b.Panel, light: b.StoneLit, style: ink(b.Accent).Bold(true)}
	}
	if isChosen && !b.hasColor {
		marker = "•"
	}
	if b.focus == at {
		look.face, look.style, marker = b.Selection, ink(b.Ink).Bold(true), "▸"
	}
	if marker != "" {
		label = marker + strings.TrimPrefix(label, " ")
	}
	return b.tabRows(label, height, look)
}

// bar is the stone around the tabs. It ends in the middle of the last row, as they do.
func (b brush) bar(width, height int) []string {
	return b.tabRows(strings.Repeat(" ", width), height, tabLook{face: b.Stone, style: ink(b.Text)})
}

func (b brush) tabRows(label string, height int, look tabLook) []string {
	width := lipgloss.Width(label)
	name := look.style.Background(look.face).Render(label)
	above := b.edge("▄", width, look.face, b.Stone)
	if look.light != nil {
		above = b.edge("▀", width, look.light, look.face)
	}
	return [][]string{{name}, {above, name}, {above, name, b.edge("▀", width, look.face, b.Panel)}}[height-1]
}
