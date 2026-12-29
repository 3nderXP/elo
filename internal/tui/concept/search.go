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
	filters := c.drawFilters(b, size.X)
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

// drawFilters has fields that look like the wells, because they receive something, and how the results
// are sorted.
func (c *Concept) drawFilters(b brush, width int) widget.Block {
	const targetWidth, providerWidth, leastSearch = 34, 26, 48
	text := c.text.Browser
	if width < narrow {
		return c.drawQuery(b, width)
	}
	target := b.choiceField(targetField, text.Target, c.targetName(c.target), targetWidth)
	if c.kind() != addon.Modpack || width < leastSearch+targetWidth+providerWidth+2*gutter {
		return widget.Row(gutter, c.drawQuery(b, width-targetWidth-gutter), target)
	}
	provider := b.choiceField(providerField, text.Provider, providers[c.values[providerField]], providerWidth)
	return widget.Row(gutter, c.drawQuery(b, width-targetWidth-providerWidth-2*gutter), provider, target)
}

// targetName marks the instance that the game is using.
func (c *Concept) targetName(index int) string {
	name := c.instances[index].name
	if name == c.active {
		return "● " + name
	}
	return name
}

// drawQuery is the search, with the button that sorts what it finds.
func (c *Concept) drawQuery(b brush, width int) widget.Block {
	const leastField = 40
	sorter := sortButtonFor(resultOrder, c.wayOfResults().label)
	if width-sorter.natural()-buttonGap < leastField {
		sorter.label = ""
	}
	order := b.button(sorter)
	return widget.Row(buttonGap, c.drawField(b, width-sizeOf(order).X-buttonGap), order)
}

func (c *Concept) drawField(b brush, width int) widget.Block {
	typed, isFocused := ink(b.Text).Render(c.query), b.has(searchField, 0)
	if isFocused {
		typed += b.cursor()
	}
	if c.query == "" {
		typed += b.quiet(c.text.Concept.SearchHere)
	}
	const around = 2 * padding
	typed, found := "⌕ "+typed, b.quiet(c.text.Concept.Found(len(c.results())))
	if widget.WidthOf(typed)+widget.WidthOf(found)+around > width {
		found = ""
	}
	return b.field(searchField, typed, found, width)
}

// cursor marks where the cursor of the terminal goes.
func (b brush) cursor() string { return string(cursorMark) }

// field is four pixels tall, with a line of gold below while it has the focus.
func (b brush) field(id, left, right string, width int) widget.Block {
	line, marker := b.Panel, "  "
	if b.has(id, 0) {
		line, marker = b.Selection, "▸ "
	}
	content := between(ink(b.Selection).Render(marker)+left, right, width-padding)
	return widget.Block{
		Text:    b.edge("▄", width, b.well, b.Panel) + "\n" + paint(content, image.Pt(width, 1), b.Text, b.well) + "\n" + b.edge("▀", width, b.well, line),
		Targets: []widget.Target{{ID: id, Area: image.Rect(0, 0, width, 1+edges)}},
	}
}

// choiceField opens a menu, as its caret tells.
func (b brush) choiceField(id, label, value string, width int) widget.Block {
	return b.field(id, b.quiet(label), b.title(value)+" "+b.caret(id), width)
}

func (b brush) caret(id string) string {
	style := ink(b.Structure)
	if b.has(id, 0) {
		style = ink(b.Selection).Bold(true)
	}
	return style.Render("▾")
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

// installAction is the main one of a result, for who does not have it yet.
func (c *Concept) installAction(shown sampleAddon) (install button, canInstall bool) {
	install = button{id: installButton, symbol: "↓", label: c.text.Browser.Install, weight: primary}
	if shown.kind == addon.Modpack {
		install.symbol, install.label = "+", c.text.Browser.NewInstance
	}
	return install, !c.has(shown)
}

func (c *Concept) foundSubject(b brush, shown sampleAddon, space image.Point) subject {
	text := c.text.Browser
	lines := []string{b.quiet(shown.version + " · " + c.kindName(shown.kind)), b.quiet(text.Downloads(downloadsOf(shown.downloads)))}
	if c.has(shown) {
		lines = append(lines, ink(b.Accent).Render("✓ "+text.AlreadyInstalled))
	}
	install, canInstall := c.installAction(shown)
	actions := b.row(space.X, c.withPictures(shown, install)...)
	switch {
	case shown.kind == addon.Modpack:
		add := button{id: addHereButton, symbol: "↓", label: text.AddHere}
		actions = widget.Stack(b.row(space.X, install), b.row(space.X, c.withPictures(shown, add)...))
		const enough = 11
		if space.Y < enough {
			actions = b.row(space.X, c.withPictures(shown, install, add)...)
		}
	case !canInstall:
		actions = b.row(space.X, c.withPictures(shown, button{id: seeButton, symbol: "→", label: c.text.Concept.SeeInstance})...)
	}
	return subject{
		addon: shown, about: shown.about, lines: lines, actions: actions,
		relations: c.text.Concept.ComesWith, branches: needsOf(shown, 0, map[string]bool{shown.name: true}), alone: c.text.Concept.NeedsNothing,
	}
}
