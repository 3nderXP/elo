package concept

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/widget"
)

var kinds = []addon.Type{addon.Mod, addon.ResourcePack, addon.Shader, addon.Modpack}

var providers = []string{"Modrinth", "FTB"}

func (c *Concept) kind() addon.Type { return kinds[c.list(kindTab).chosen()] }

func (c *Concept) results() []sampleAddon {
	found := slices.DeleteFunc(slices.Clone(sampleResults), func(one sampleAddon) bool {
		return one.kind != c.kind() || !strings.Contains(strings.ToLower(one.name), strings.ToLower(c.query))
	})
	return sorted(found, c.wayOfResults())
}

func (c *Concept) selectedResult() (sampleAddon, bool) {
	found := c.results()
	if len(found) == 0 {
		return sampleAddon{}, false
	}
	return found[min(c.list(resultRow).chosen(), len(found)-1)], true
}

func downloadsOf(thousands int) string {
	if thousands < 1000 {
		return fmt.Sprintf("%dK", thousands)
	}
	return fmt.Sprintf("%.1fM", float64(thousands)/1000)
}

func (c *Concept) drawSearch(b brush, size image.Point) widget.Block {
	filters := widget.Stack(c.drawKinds(b, size.X, areTabsTall(size.Y)), c.drawFilters(b, size.X))
	height := size.Y - sizeOf(filters).Y
	if size.X < narrow {
		return widget.Stack(filters, c.drawResults(b, image.Pt(size.X, height)))
	}
	side := sideWidth(size.X)
	return widget.Stack(filters, widget.Row(gutter,
		c.drawResults(b, image.Pt(size.X-side-gutter, height)),
		c.drawResult(b, image.Pt(side, height)),
	))
}

func (c *Concept) drawKinds(b brush, width int, isTall bool) widget.Block {
	text := c.text.Browser
	sorter := b.tab(spot{sortButton, resultOrder}, " ↕ "+c.wayOfResults().label+" ", false, isTall)
	tabs := c.tabs(b, kindTab, []slot{
		{symbol: "◈", label: text.Mods}, {symbol: "▧", label: text.ResourcePacks}, {symbol: "☼", label: text.Shaders}, {symbol: "▣", label: text.Modpacks},
	}, max(narrow, width-sizeOf(sorter).X-gutter), isTall)
	free := width - sizeOf(tabs).X - sizeOf(sorter).X
	if free < 1 {
		return tabs
	}
	return widget.Row(free, tabs, sorter)
}

// drawFilters has fields that look like the wells, because they receive something.
func (c *Concept) drawFilters(b brush, width int) widget.Block {
	const targetWidth, providerWidth, leastSearch = 34, 26, 24
	text := c.text.Browser
	if width < narrow {
		return c.drawQuery(b, width)
	}
	chosen := c.instances[c.target]
	name := chosen.name
	if name == c.active {
		name = "● " + name
	}
	target := b.choiceField(targetField, text.Target, name, targetWidth)
	if c.kind() != addon.Modpack || width < leastSearch+targetWidth+providerWidth+2*gutter {
		return widget.Row(gutter, c.drawQuery(b, width-targetWidth-gutter), target)
	}
	provider := b.choiceField(providerField, text.Provider, providers[c.values[providerField]], providerWidth)
	return widget.Row(gutter, c.drawQuery(b, width-targetWidth-providerWidth-2*gutter), provider, target)
}

func (c *Concept) drawQuery(b brush, width int) widget.Block {
	typed, isFocused := ink(b.Text).Render(c.query), b.has(searchField, 0)
	if isFocused {
		typed += b.cursor()
	}
	if c.query == "" {
		typed += b.quiet(c.text.Concept.SearchHere)
	}
	return b.field(searchField, "⌕ "+typed, b.quiet(c.text.Concept.Found(len(c.results()))), width)
}

// cursor marks where the cursor of the terminal goes.
func (b brush) cursor() string { return string(cursorMark) }

// field has a line of gold below while it has the focus.
func (b brush) field(id, left, right string, width int) widget.Block {
	line, marker := b.well, "  "
	if b.has(id, 0) {
		line, marker = b.Selection, "▸ "
	}
	content := between(ink(b.Selection).Render(marker)+left, right, width-padding)
	return widget.Block{
		Text:    b.edge("▄", width, b.well, b.Panel) + "\n" + paint(content, image.Pt(width, 1), b.Text, b.well) + "\n" + b.edge("▀", width, line, b.Panel),
		Targets: []widget.Target{{ID: id, Area: image.Rect(0, 0, width, 1+edges)}},
	}
}

func (b brush) choiceField(id, label, value string, width int) widget.Block {
	arrows := ink(b.Structure)
	if b.has(id, 0) {
		arrows = ink(b.Selection).Bold(true)
	}
	return b.field(id, b.quiet(label), arrows.Render("◂ ")+b.title(value)+arrows.Render(" ▸"), width)
}

func (c *Concept) drawResults(b brush, size image.Point) widget.Block {
	space, found := inside(size), c.results()
	if len(found) == 0 {
		return b.wellOf(widget.Text("\n"+b.quiet(wrap(c.text.Concept.NothingFound, space.X, space.Y-1))), size)
	}
	icon := c.listIcon(space.Y)
	return b.wellOf(c.rows(b, resultRow, space, len(found), icon.Y, c.resultRow(b, found, icon)), size)
}

func (c *Concept) resultRow(b brush, among []sampleAddon, iconSize image.Point) rowDrawing {
	return func(index, width int, isChosen bool) []string {
		shown, face, name := among[index], b.well, b.title
		if isChosen {
			face, name = b.lifted, b.subject
		}
		detail := b.quiet("↓ " + downloadsOf(shown.downloads))
		if c.has(shown) {
			detail = ink(b.Accent).Render("✓ " + c.text.Browser.AlreadyInstalled)
		}
		icon := c.smallIcon(shown.name, iconSize, face, shown.icon)
		space := width - sizeOf(icon).X - gutter
		about := b.quiet(wrap(shown.about, space, iconSize.Y-1))
		words := widget.Text(between(name(shown.name), detail, space) + "\n" + about)
		return strings.Split(widget.Row(gutter, icon, words).Text, "\n")
	}
}

// has tells whether the chosen instance already has a result.
func (c *Concept) has(result sampleAddon) bool {
	return slices.ContainsFunc(c.installed[c.instances[c.target].name], func(one sampleAddon) bool { return one.name == result.name })
}

func (c *Concept) drawResult(b brush, size image.Point) widget.Block {
	shown, found := c.selectedResult()
	if !found {
		return b.wellOf(widget.Text(b.heading(c.text.Workshop.Selected)), size)
	}
	space := inside(size)
	return b.wellOf(c.drawSubject(b, c.foundSubject(b, shown, space), space), size)
}

func (c *Concept) foundSubject(b brush, shown sampleAddon, space image.Point) subject {
	text := c.text.Browser
	lines := []string{b.quiet(shown.version + " · " + c.kindName(shown.kind)), b.quiet(text.Downloads(downloadsOf(shown.downloads)))}
	if c.has(shown) {
		lines = append(lines, ink(b.Accent).Render("✓ "+text.AlreadyInstalled))
	}
	install := button{id: installButton, symbol: "↓", label: text.Install, weight: primary}
	actions := b.row(space.X, install)
	switch {
	case shown.kind == addon.Modpack:
		install.symbol, install.label = "+", text.NewInstance
		add := button{id: addHereButton, symbol: "↓", label: text.AddHere}
		actions = widget.Stack(b.row(space.X, install), b.row(space.X, add))
		const enough = 11
		if space.Y < enough {
			actions = b.row(space.X, install, add)
		}
	case c.has(shown):
		actions = b.row(space.X, button{id: seeButton, symbol: "→", label: c.text.Concept.SeeInstance})
	}
	return subject{
		addon: shown, about: shown.about, lines: lines, actions: actions,
		relations: c.text.Concept.ComesWith, branches: needsOf(shown, 0, map[string]bool{shown.name: true}), alone: c.text.Concept.NeedsNothing,
	}
}
