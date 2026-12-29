package concept

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	narrow = 66  // below this there is only one column
	wide   = 108 // from this on there are three
)

// sideWidth is the column with the details of what is chosen.
func sideWidth(width int) int {
	const least, most, share = 34, 52, 36
	return max(least, min(width*share/100, most))
}

func (c *Concept) drawInstances(b brush, size image.Point) widget.Block {
	shape := widget.Tall
	if size.Y < 16 {
		shape = widget.Flat
	}
	text := c.text.Interface
	tools := []button{
		{id: createButton, symbol: "+", label: text.Create, shape: shape},
		{id: packButton, symbol: "⌕", label: text.FindModpack, shape: shape},
		{id: captureButton, symbol: "⧉", label: c.text.Replicas.FromMinecraft, shape: shape},
		{id: importButton, symbol: "↓", label: text.Import, shape: shape},
	}
	short := c.text.Concept
	toolbar := b.toolbar(size.X, tools, []string{short.ShortCreate, short.ShortPack, short.ShortCapture, short.ShortImport})
	height := size.Y - sizeOf(toolbar).Y
	if size.X < narrow {
		return widget.Stack(toolbar, c.drawLibrary(b, image.Pt(size.X, height)))
	}
	side := sideWidth(size.X)
	return widget.Stack(toolbar, widget.Row(gutter,
		c.drawLibrary(b, image.Pt(size.X-side-gutter, height)),
		c.drawInstance(b, c.selected(), image.Pt(side, height),
			button{id: openButton, symbol: "→", label: text.Open},
			c.activation(),
			button{id: moreButton, symbol: "⋯", label: short.More},
		),
	))
}

const (
	tileHeight = iconSide/2 + 2 + edges
	leastTile  = 20
)

// drawLibrary has tiles with large icons, or rows where fewer than two rows of tiles would fit.
func (c *Concept) drawLibrary(b brush, size image.Point) widget.Block {
	space := inside(size)
	heading := b.headed(c.text.Interface.Library(len(c.instances)), c.wayOfInstances().label, spot{sortButton, instanceOrder}, space.X)
	space.Y -= sizeOf(heading).Y
	if space.Y < 2*tileHeight {
		return b.wellOf(widget.Stack(heading, c.rows(b, instanceTile, space, len(c.instances), rowIcon.Y, c.instanceRow(b))), size)
	}
	columns := max(1, (space.X+gutter)/(leastTile+gutter))
	width := (space.X - gutter*(columns-1)) / columns
	l, fitting := c.list(instanceTile), space.Y/tileHeight
	first, end := l.show(len(c.instances), fitting, columns)
	var rows []widget.Block
	for row := first; row < end; row++ {
		var tiles []widget.Block
		for i := row * columns; i < min((row+1)*columns, len(c.instances)); i++ {
			tiles = append(tiles, c.tile(b, i, width))
		}
		rows = append(rows, widget.Row(gutter, tiles...))
	}
	return b.wellOf(widget.Stack(heading, c.scrolled(b, l, widget.Stack(rows...), space, fitting)), size)
}

func (c *Concept) tile(b brush, index, width int) widget.Block {
	shown, face, name := c.instances[index], b.card, ink(b.Text).Bold(true)
	label := shown.name
	if shown.name == c.active {
		label = "● " + label
	}
	if index == c.list(instanceTile).chosen() {
		face, name = b.lifted, ink(b.Selection).Bold(true)
	}
	if b.has(instanceTile, index) {
		name, label = ink(b.Ink).Background(b.Selection).Bold(true), "▸ "+label+" ◂"
	}
	lines := widget.Stack(
		widget.Centered(width, c.icon(shown.name, 1, face, shown.picture)),
		widget.Text(name.Render(centered(label, width))),
		widget.Text(centered(b.quiet(shown.version+" · "+shown.loader), width)),
	)
	return widget.Block{
		Text: b.edge("▄", width, face, b.well) + "\n" + paint(lines.Text, image.Pt(width, tileHeight-edges), b.Text, face) +
			"\n" + b.edge("▀", width, face, b.well),
		Targets: []widget.Target{{ID: instanceTile, Index: index, Area: image.Rect(0, 0, width, tileHeight)}},
	}
}

func (c *Concept) instanceRow(b brush) rowDrawing {
	return func(index, width int, isChosen bool) []string {
		shown, face, name := c.instances[index], b.well, b.title
		if isChosen {
			face, name = b.lifted, b.subject
		}
		icon := c.smallIcon(shown.name, face, shown.picture)
		space := width - sizeOf(icon).X - gutter
		words := widget.Text(strings.Join([]string{
			fit(name(shown.name), space), fit(b.quiet(shown.version+" · "+shown.loader), space), fit(c.situation(b, shown), space),
		}, "\n"))
		return strings.Split(widget.Row(gutter, icon, words).Text, "\n")
	}
}

func (c *Concept) situation(b brush, shown instance) string {
	if shown.name == c.active {
		return ink(b.Accent).Render("● " + c.text.Interface.Active)
	}
	return b.quiet("○ " + c.text.Interface.Inactive)
}

func (c *Concept) describe(b brush, shown instance) []string {
	return []string{
		b.subject(shown.name),
		b.quiet(shown.version + " · " + shown.loader),
		c.situation(b, shown),
		b.quiet(c.text.Concept.Played(shown.days)),
	}
}

func (c *Concept) contentsOf(shown instance) string {
	return fmt.Sprintf("%s · %d %s", c.text.Concept.Addons(len(c.installed[shown.name])), shown.worlds, strings.ToLower(c.text.Interface.WorldsLabel))
}

func (c *Concept) counts(b brush, shown instance, width int) widget.Block {
	of := func(kind addon.Type) string {
		count := 0
		for _, one := range c.installed[shown.name] {
			if one.kind == kind {
				count++
			}
		}
		return fmt.Sprint(count)
	}
	text := c.text.Interface
	return b.cardOf(b.facts(width-2*padding,
		[2]string{text.ModsLabel, of(addon.Mod)}, [2]string{text.ResourcePacksLabel, of(addon.ResourcePack)},
		[2]string{text.ShadersLabel, of(addon.Shader)}, [2]string{text.WorldsLabel, fmt.Sprint(shown.worlds)},
	), width)
}

// drawInstance is the same in the list and in the page of the instance: who it is, what it has,
// and at the bottom what can be done, with Play first.
func (c *Concept) drawInstance(b brush, shown instance, size image.Point, others ...button) widget.Block {
	space := inside(size)
	play := button{id: playButton, symbol: "▷", label: c.text.Interface.Play, weight: primary, width: space.X}
	actions := widget.Stack(b.button(play), b.row(space.X, flat(others)...))
	words, inner := c.describe(b, shown), space.X-2*padding

	above := func(scale int) func() widget.Block {
		return func() widget.Block {
			blocks := []widget.Block{widget.Centered(inner, c.icon(shown.name, scale, b.card, shown.picture))}
			if scale > 1 {
				blocks = append(blocks, widget.Text(""))
			}
			for _, line := range words {
				blocks = append(blocks, widget.Text(centered(line, inner)))
			}
			return b.cardOf(widget.Stack(blocks...), space.X)
		}
	}
	beside := func() widget.Block {
		icon := c.icon(shown.name, 1, b.card, shown.picture)
		return b.cardOf(widget.Row(gutter, icon, widget.Text(strings.Join(words, "\n"))), space.X)
	}
	only := func() widget.Block { return b.cardOf(widget.Text(strings.Join(words[:3], "\n")), space.X) }
	with := func(card func() widget.Block) func() widget.Block {
		return func() widget.Block { return widget.Stack(card(), c.counts(b, shown, space.X)) }
	}
	const enoughForBeside, enoughForLarge = 30, 32
	small := beside
	if space.X < enoughForBeside {
		small = above(1)
	}
	variants := []func() widget.Block{with(small), small, only}
	if space.X >= enoughForLarge {
		variants = append([]func() widget.Block{with(above(2))}, variants...)
	}
	return b.wellOf(apart(largest(space.Y-sizeOf(actions).Y, variants...), actions, space.Y), size)
}

func flat(buttons []button) []button {
	for i := range buttons {
		buttons[i].shape = widget.Flat
	}
	return buttons
}

func (c *Concept) activation() button {
	if c.selected().name == c.active {
		return button{id: activateButton, symbol: "○", label: c.text.Concept.Deactivate}
	}
	return button{id: activateButton, symbol: "●", label: c.text.Concept.Activate}
}

// icon is empty where there are no colors, or when the user turned the icons off.
func (c *Concept) icon(name string, scale int, surface color.Color, source func() image.Image) widget.Block {
	if !c.hasIcons() {
		return widget.Text("")
	}
	return c.icons.sharp(name, scale, surface, source)
}

func (c *Concept) smallIcon(name string, surface color.Color, source func() image.Image) widget.Block {
	if !c.hasIcons() {
		return widget.Text("")
	}
	return c.icons.small(name, rowIcon, surface, source)
}

// drawWorkshop goes from the instance to its addons, and from them to the chosen one. Each
// column has the actions of its subject at the bottom.
func (c *Concept) drawWorkshop(b brush, size image.Point) widget.Block {
	shown, text := c.selected(), c.text.Concept
	more := button{id: moreButton, symbol: "⋯", label: text.More}
	if size.X >= wide {
		const least, most, share = 30, 38, 25
		first, side := max(least, min(size.X*share/100, most)), sideWidth(size.X)
		return widget.Row(gutter,
			c.drawInstance(b, shown, image.Pt(first, size.Y), c.activation(), more),
			c.drawAddons(b, image.Pt(size.X-first-side-2*gutter, size.Y), true),
			c.drawAddon(b, image.Pt(side, size.Y)),
		)
	}
	if size.X < narrow {
		banner := c.drawBanner(b, shown, size.X, button{id: addButton, symbol: "+", label: c.text.Workshop.AddAddons}, more)
		return widget.Stack(banner, c.drawAddons(b, image.Pt(size.X, size.Y-sizeOf(banner).Y), false))
	}
	banner, side := c.drawBanner(b, shown, size.X, c.activation(), more), sideWidth(size.X)
	height := size.Y - sizeOf(banner).Y
	return widget.Stack(banner, widget.Row(gutter,
		c.drawAddons(b, image.Pt(size.X-side-gutter, height), true),
		c.drawAddon(b, image.Pt(side, height)),
	))
}

// drawBanner is the instance in one line, where there is no space for its column.
func (c *Concept) drawBanner(b brush, shown instance, width int, others ...button) widget.Block {
	const height, leastWords = 3, 14
	space := width - 2*padding
	icon := c.smallIcon(shown.name, b.well, shown.picture)
	if width < narrow {
		icon = widget.Text("")
	}
	buttons := append([]button{{id: playButton, symbol: "▷", label: c.text.Interface.Play, weight: primary}}, others...)
	left := sizeOf(icon).X
	if left > 0 {
		left += gutter
	}
	actions := b.row(min(naturalWidth(buttons)+4, space-left-leastWords-gutter), buttons...)
	words := c.describe(b, shown)
	lines := []string{words[0], words[1], words[2]}
	for i := range lines {
		lines[i] = fit(lines[i], space-left-sizeOf(actions).X-gutter)
	}
	content := widget.Row(gutter, widget.Text(strings.Join(lines, "\n")), actions)
	if left > 0 {
		content = widget.Row(gutter, icon, content)
	}
	return b.wellOf(content, image.Pt(width, height+edges))
}

func (c *Concept) drawAddons(b brush, size image.Point, canAdd bool) widget.Block {
	space, installed := inside(size), c.addons()
	heading := b.headed(c.text.Workshop.Addons(len(installed)), c.wayOfAddons().label, spot{sortButton, addonOrder}, space.X)
	if space.Y < 6 {
		heading = widget.Text("")
	}
	add := b.button(button{id: addButton, symbol: "+", label: c.text.Workshop.AddAddons, shape: widget.Flat, width: space.X})
	if !canAdd || space.Y < 9 {
		add = widget.Text("")
	}
	rows := image.Pt(space.X, space.Y-heightOf(heading)-heightOf(add))
	content := c.rows(b, addonRow, rows, len(installed), rowIcon.Y, c.addonRow(b, installed))
	if len(installed) == 0 {
		content = widget.Text("\n" + b.quiet(wrap(c.text.Workshop.NoAddons, space.X, rows.Y-1)))
	}
	if heading.Text != "" {
		content = widget.Stack(heading, content)
	}
	if add.Text != "" {
		content = apart(content, add, space.Y)
	}
	return b.wellOf(content, size)
}

func heightOf(block widget.Block) int {
	if block.Text == "" {
		return 0
	}
	return lipgloss.Height(block.Text)
}

// addonRow shows at the right only what is unusual, so it stands out.
func (c *Concept) addonRow(b brush, among []sampleAddon) rowDrawing {
	return func(index, width int, isChosen bool) []string {
		shown, face, name := among[index], b.well, b.title
		if isChosen {
			face, name = b.lifted, b.subject
		}
		icon := c.smallIcon(shown.name, face, shown.icon)
		space := width - sizeOf(icon).X - gutter
		words := widget.Text(strings.Join([]string{
			fit(name(shown.name), space),
			fit(b.quiet(shown.version+" · "+c.kindName(shown.kind)), space),
			fit(cmp.Or(c.badge(b, shown), b.quiet(c.origin(shown))), space),
		}, "\n"))
		return strings.Split(widget.Row(gutter, icon, words).Text, "\n")
	}
}
