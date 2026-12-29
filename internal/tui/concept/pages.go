package concept

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	instanceTile = "instance"
	addonRow     = "addon"
	resultRow    = "result"
	searchField  = "search"
	kindTab      = "kind"
	installHere  = "install"
	pinButton    = "pin"
	removeButton = "remove"
	groupRow     = "group"
	optionRow    = "option"
)

// drawPage has the same parts in every section: content, and what the keys do below it.
func (c *Concept) drawPage(palette theme.Palette, size image.Point, _ bool) widget.Block {
	b := newBrush(palette, c.focus)
	if c.overlay != noOverlay {
		b.focus = c.behind
	}
	const hints = 1
	inside := image.Pt(size.X-2, size.Y-hints-gapY)
	margin := 0
	const enoughForMargin = 16
	if size.Y >= enoughForMargin {
		margin = gapY
		inside.Y -= gapY
	}
	draw := map[int]func(brush, image.Point) widget.Block{
		homeSection:      c.drawInstances,
		instancesSection: c.drawInstances, addonsSection: c.drawAddons,
		settingsSection: c.drawSettings, helpSection: c.drawHelp,
	}[c.section]
	if c.section == instancesSection && c.isInOne {
		draw = c.drawInstance
	}
	page := draw(b, inside)
	page.Text = paint(page.Text, inside, b.Text, b.Panel)
	page.Targets = visible(page.Targets, inside)
	parts := []widget.Block{page, widget.Text(""), widget.Text(b.quiet(fit(c.hints(), inside.X)))}
	if margin > 0 {
		parts = append([]widget.Block{widget.Text("")}, parts...)
	}
	return widget.Row(0, widget.Text(" "), widget.Stack(parts...))
}

func (c *Concept) hints() string {
	text := c.text.Concept
	if c.section == instancesSection {
		return text.PlayHints
	}
	return text.Hints
}

// widthOfDetails is what stays beside a list, or nothing where the list needs the space.
func widthOfDetails(size image.Point) int {
	switch {
	case size.X >= 130:
		return 48
	case size.X >= 90:
		return 40
	case size.X >= 70:
		return 30
	}
	return 0
}

func (c *Concept) drawInstances(b brush, size image.Point) widget.Block {
	text := c.text
	const shortOrder = 4
	tools := b.fitting(widget.Flat, size.X-shortOrder,
		button{id: createButton, symbol: "+", label: text.Interface.Create},
		button{id: packButton, symbol: "⌕", label: text.Interface.FindModpack},
		button{id: captureButton, symbol: "⧉", label: text.Replicas.FromMinecraft},
		button{id: importButton, symbol: "↓", label: text.Interface.Import},
	)
	bar := ends(tools, b.order(text.Sorting.Used.Natural, size.X-sizeOf(tools).X), size.X)
	// The shadow of the buttons is enough of a gap where every row counts.
	const enoughForGap = 20
	if size.Y >= enoughForGap {
		bar = widget.Stack(bar, widget.Text(""))
	}
	rest := image.Pt(size.X, size.Y-sizeOf(bar).Y)
	side := widthOfDetails(size)
	content := c.drawTiles(b, image.Pt(rest.X-side-gapX, rest.Y))
	if side > 0 {
		content = widget.Row(gapX, content, c.drawSummary(b, image.Pt(side, rest.Y)))
	}
	return widget.Stack(bar, content)
}

// fitting keeps every button: where the words do not fit, the last ones have only the symbol.
func (b brush) fitting(shape widget.Shape, width int, buttons ...button) widget.Block {
	row := b.row(shape, buttons)
	for i := len(buttons) - 1; i > 0 && lipgloss.Width(row.Text) > width; i-- {
		buttons[i].label = ""
		row = b.row(shape, buttons)
	}
	return row
}

func (b brush) row(shape widget.Shape, buttons []button) widget.Block {
	blocks := make([]widget.Block, len(buttons))
	for i, option := range buttons {
		option.shape = shape
		blocks[i] = b.button(option)
	}
	return widget.Row(1, blocks...)
}

// order leaves only the symbol where the words do not fit.
func (b brush) order(name string, width int) widget.Block {
	if lipgloss.Width(name)+gapX+2 > width {
		return widget.Text(b.quiet("↕"))
	}
	return widget.Text(b.quiet("↕ " + name))
}

// ends puts a block on the left and another on the right, where both fit.
func ends(left, right widget.Block, width int) widget.Block {
	space := width - lipgloss.Width(left.Text) - lipgloss.Width(right.Text)
	if space < 1 {
		return left
	}
	return widget.Row(0, left, widget.Text(strings.Repeat(" ", space)), right)
}

// firstVisible scrolls only as much as the chosen row needs.
func (c *Concept) firstVisible(id string, row, rows, shown int) int {
	first := c.lists[id].first
	first = min(first, row)
	first = max(first, row-shown+1)
	return max(0, min(first, rows-shown))
}

func (c *Concept) drawTiles(b brush, size image.Point) widget.Block {
	const between = 1
	scale, tile := 2, image.Pt(24, 12)
	if size.Y < 2*tile.Y+between || size.X < 2*tile.X+between {
		scale, tile = 1, image.Pt(20, 8)
	}
	if size.Y < tile.Y*2+between {
		tile.Y--
	}
	columns := max(1, (size.X+between)/(tile.X+between))
	tile.X = (size.X+between)/columns - between
	rows, shown := (len(sampleInstances)+columns-1)/columns, max(1, (size.Y+between)/(tile.Y+between))
	first := c.firstVisible(instanceTile, c.chosen[instanceTile]/columns, rows, shown)
	c.lists[instanceTile] = list{total: len(sampleInstances), columns: columns, first: first}

	var drawn []widget.Block
	for row := first; row < min(rows, first+shown); row++ {
		var tiles []widget.Block
		for i := row * columns; i < min((row+1)*columns, len(sampleInstances)); i++ {
			tiles = append(tiles, c.drawTile(b, i, tile, scale))
		}
		if row > first {
			drawn = append(drawn, widget.Text(""))
		}
		drawn = append(drawn, widget.Row(between, tiles...))
	}
	return widget.Stack(drawn...)
}

func (c *Concept) drawTile(b brush, i int, size image.Point, scale int) widget.Block {
	shown := sampleInstances[i]
	isChosen, isFocused := i == c.chosen[instanceTile], b.has(instanceTile, i)
	surface, name := b.sunken, ink(b.Text)
	if isChosen {
		surface, name = b.raised, ink(b.Selection).Bold(true)
	}
	label := shown.name
	if i == 0 {
		label = "● " + label
	}
	title := lipgloss.PlaceHorizontal(size.X, lipgloss.Center, label)
	if isFocused {
		name = ink(b.Ink).Background(b.Selection).Bold(true)
		title = lipgloss.PlaceHorizontal(size.X, lipgloss.Center, "▸ "+label+" ◂")
	}
	content := widget.Stack(
		widget.Text(""),
		widget.Centered(size.X, c.icons.ofInstance(shown, scale, surface)),
		widget.Text(name.Render(title)),
		widget.Text(b.quiet(lipgloss.PlaceHorizontal(size.X, lipgloss.Center, shown.version+" · "+shown.loader))),
	)
	return widget.Block{
		Text:    paint(content.Text, size, b.Text, surface),
		Targets: []widget.Target{{ID: instanceTile, Index: i, Area: image.Rectangle{Max: size}}},
	}
}

func (c *Concept) selected() instance { return sampleInstances[c.chosen[instanceTile]] }

// drawSummary has one main action, and the others are quiet or one step away.
func (c *Concept) drawSummary(b brush, size image.Point) widget.Block {
	shown, inside := c.selected(), insideBox(size)
	facts := c.factsOf(b, shown, inside.X)
	half := (inside.X - 1) / 2
	buttons := widget.Stack(
		b.button(button{id: playButton, symbol: "▷", label: c.text.Interface.Play, weight: primary, width: inside.X}),
		widget.Row(1,
			b.button(button{id: openButton, symbol: "→", label: c.text.Interface.Open, shape: widget.Flat, width: half}),
			b.button(button{id: moreButton, symbol: "⋯", label: c.text.Concept.More, shape: widget.Flat, width: inside.X - half - 1}),
		),
	)
	free := inside.Y - sizeOf(facts).Y - sizeOf(buttons).Y
	content := facts
	for _, scale := range []int{2, 1} {
		if icon := c.icons.ofInstance(shown, scale, b.raised); free > sizeOf(icon).Y+gapY {
			content = widget.Stack(widget.Centered(inside.X, icon), widget.Text(""), facts)
			break
		}
	}
	return b.box(apart(content, buttons, inside.Y), size, b.raised)
}

// apart puts a block at the top and another at the bottom.
func apart(above, below widget.Block, height int) widget.Block {
	space := height - sizeOf(above).Y - sizeOf(below).Y
	if space < 1 {
		return widget.Stack(above, below)
	}
	return widget.Stack(above, widget.Text(strings.Repeat("\n", space-1)), below)
}

func (c *Concept) factsOf(b brush, shown instance, width int) widget.Block {
	text := c.text.Interface
	state := b.quiet("○ " + text.Inactive)
	if shown == sampleInstances[0] {
		state = ink(b.Accent).Render("● " + text.Active)
	}
	line := func(label, value string) widget.Block { return widget.Text(between(b.quiet(label), value, width)) }
	return widget.Stack(
		widget.Text(ink(b.Selection).Bold(true).Render(fit(shown.name, width))),
		widget.Text(state),
		widget.Text(""),
		line(text.VersionLabel, shown.version),
		line(text.LoaderLabel, shown.loader),
		line(text.Addons, number(shown.addons)),
		line(text.WorldsLabel, number(shown.worlds)),
	)
}

// drawInstance is the page of one instance: who it is and what to do above, its addons below.
func (c *Concept) drawInstance(b brush, size image.Point) widget.Block {
	header := c.drawHeader(b, size)
	rest := image.Pt(size.X, size.Y-sizeOf(header).Y-gapY)
	title := widget.Text(between(b.heading(c.text.Workshop.Addons(c.selected().addons)), b.quiet("↕ "+c.text.Sorting.Name.Natural), rest.X))
	const enoughForGap = 12
	if rest.Y >= enoughForGap {
		title = widget.Stack(title, widget.Text(""))
	}
	rest.Y -= sizeOf(title).Y
	return widget.Stack(header, widget.Text(""), title, c.drawList(b, addonRow, rest, c.drawAddon))
}

func (c *Concept) drawHeader(b brush, size image.Point) widget.Block {
	shown := c.selected()
	name := ink(b.Selection).Bold(true).Render(shown.name)
	if shown == sampleInstances[0] {
		name += "  " + ink(b.Accent).Render("● "+c.text.Interface.Active)
	}
	facts := widget.Stack(widget.Text(name), widget.Text(b.quiet(c.describe(shown))))
	const enoughForLarge = 34
	scale := 1
	if size.Y >= enoughForLarge {
		scale = 2
	}
	icon := c.icons.ofInstance(shown, scale, b.raised)
	width := size.X - 2*gapX - sizeOf(icon).X - gapX - 1
	content := widget.Row(gapX+1, icon, c.besideActions(b, facts, image.Pt(width, sizeOf(icon).Y)))
	return b.box(content, image.Pt(size.X, sizeOf(content).Y+2*gapY), b.raised)
}

// besideActions puts the buttons on the right, or below the words in a narrow window.
func (c *Concept) besideActions(b brush, facts widget.Block, size image.Point) widget.Block {
	actions := func(shape widget.Shape) widget.Block {
		return b.fitting(shape, size.X,
			button{id: playButton, symbol: "▷", label: c.text.Interface.Play, weight: primary, width: 20},
			button{id: addButton, symbol: "+", label: c.text.Workshop.AddAddons},
			button{id: moreButton, symbol: "⋯", label: c.text.Concept.MoreOptions},
		)
	}
	tall := actions(widget.Tall)
	isAbove := size.Y >= sizeOf(facts).Y+gapY+sizeOf(tall).Y
	if isAbove {
		return apart(facts, tall, size.Y)
	}
	if sizeOf(facts).X+gapX+sizeOf(tall).X <= size.X {
		return ends(widget.Stack(widget.Text(""), facts), tall, size.X)
	}
	return widget.Stack(facts, widget.Text(""), actions(widget.Flat))
}

// iconOfRow is larger where some rows still fit. Smaller ones would not be recognized.
func iconOfRow(height int) image.Point {
	const enough = 19
	if height < enough {
		return image.Pt(6, 3)
	}
	return image.Pt(8, 4)
}

// drawList has cards of the same height, with the details of the chosen one beside them.
func (c *Concept) drawList(b brush, id string, size image.Point, details func(brush, image.Point, sampleAddon) widget.Block) widget.Block {
	side := widthOfDetails(size)
	width := size.X
	if side > 0 {
		width -= side + gapX
	}
	icon := iconOfRow(size.Y)
	shown := max(1, (size.Y+gapY)/(icon.Y+gapY))
	chosen := c.chosen[id]
	first := c.firstVisible(id, chosen, len(sampleAddons), shown)
	c.lists[id] = list{total: len(sampleAddons), columns: 1, first: first}
	var rows []widget.Block
	for i := first; i < min(len(sampleAddons), first+shown); i++ {
		if i > first {
			rows = append(rows, widget.Text(""))
		}
		rows = append(rows, c.drawRow(b, id, i, image.Pt(width, icon.Y)))
	}
	block := widget.Stack(rows...)
	if side == 0 {
		return block
	}
	return widget.Row(gapX, block, details(b, image.Pt(side, size.Y), sampleAddons[chosen]))
}

func (c *Concept) drawRow(b brush, id string, i int, size image.Point) widget.Block {
	shown := sampleAddons[i]
	surface, edge, name := b.sunken, " ", ink(b.Text).Bold(true)
	if i == c.chosen[id] {
		surface, name = b.raised, name.Foreground(b.Selection)
		edge = ink(b.Selection).Render("▌")
	}
	title := shown.name
	if b.has(id, i) {
		title = "▸ " + title
	}
	icon := image.Pt(2*size.Y, size.Y)
	inside := size.X - icon.X - gapX - 2
	words := between(name.Render(title), b.quiet(shown.version), inside) + "\n" + b.quiet(wrap(shown.about, inside, size.Y-1))
	content := widget.Row(0,
		widget.Text(strings.TrimSuffix(strings.Repeat(edge+"\n", size.Y), "\n")),
		c.icons.ofRow(shown, icon, surface),
		widget.Text(strings.Repeat(" ", gapX)),
		widget.Text(words),
	)
	return widget.Block{
		Text:    paint(content.Text, size, b.Text, surface),
		Targets: []widget.Target{{ID: id, Index: i, Area: image.Rectangle{Max: size}}},
	}
}

func (c *Concept) drawAddon(b brush, size image.Point, shown sampleAddon) widget.Block {
	inside := insideBox(size)
	buttons := b.fitting(widget.Flat, inside.X,
		button{id: pinButton, symbol: "◆", label: c.text.Workshop.Pin},
		button{id: removeButton, symbol: "✕", label: c.text.Interface.Remove},
	)
	return b.box(apart(c.about(b, shown, image.Pt(inside.X, inside.Y-sizeOf(buttons).Y-gapY)), buttons, inside.Y), size, b.raised)
}

// about has the picture only where the words still fit below it.
func (c *Concept) about(b brush, shown sampleAddon, size image.Point) widget.Block {
	words := widget.Stack(
		widget.Text(ink(b.Selection).Bold(true).Render(fit(shown.name, size.X))),
		widget.Text(b.quiet(shown.version)),
		widget.Text(""),
		widget.Text(wrap(shown.about, size.X, max(1, size.Y-3))),
	)
	for _, scale := range []int{2, 1} {
		icon := c.icons.ofAddon(shown, scale, b.raised)
		if sizeOf(icon).Y+gapY+sizeOf(words).Y <= size.Y {
			return widget.Stack(widget.Centered(size.X, icon), widget.Text(""), words)
		}
	}
	return words
}

func (c *Concept) drawAddons(b brush, size image.Point) widget.Block {
	text := c.text.Browser
	var tabs []widget.Block
	for i, name := range []string{text.Mods, text.Modpacks, text.ResourcePacks, text.Shaders} {
		tabs = append(tabs, b.tab(kindTab, i, name, i == c.chosen[kindTab]))
	}
	field := b.field(searchField, "⌕ "+c.text.Concept.SearchHere, size.X)
	kinds := ends(widget.Row(1, tabs...), widget.Text(b.quiet(text.Target+" ")+ink(b.Accent).Render("● "+c.selected().name)), size.X)
	rest := image.Pt(size.X, size.Y-sizeOf(field).Y-sizeOf(kinds).Y-2*gapY)
	return widget.Stack(field, widget.Text(""), kinds, widget.Text(""), c.drawList(b, resultRow, rest, c.drawResult))
}

func (c *Concept) drawResult(b brush, size image.Point, shown sampleAddon) widget.Block {
	inside := insideBox(size)
	install := b.button(button{id: installHere, symbol: "↓", label: c.text.Browser.Install, weight: primary, width: inside.X})
	return b.box(apart(c.about(b, shown, image.Pt(inside.X, inside.Y-sizeOf(install).Y-gapY)), install, inside.Y), size, b.raised)
}

func (b brush) tab(id string, index int, name string, isChosen bool) widget.Block {
	style, label := ink(b.Muted).Background(b.sunken), "  "+name+"  "
	if isChosen {
		style = ink(b.Text).Background(b.Stone).Bold(true)
	}
	if b.has(id, index) {
		style, label = ink(b.Ink).Background(b.Selection).Bold(true), "▸ "+name+" ◂"
	}
	return widget.Block{Text: style.Render(label), Targets: []widget.Target{{ID: id, Index: index, Area: image.Rect(0, 0, lipgloss.Width(label), 1)}}}
}

func (b brush) field(id, hint string, width int) widget.Block {
	edge, marker := b.Stone, "  "
	if b.has(id, 0) {
		edge, marker = b.Selection, "▸ "
	}
	side := ink(edge).Render("▌")
	return widget.Block{
		Text:    side + ink(b.Muted).Background(b.sunken).Render(fit(marker+hint, width-1)),
		Targets: []widget.Target{{ID: id, Area: image.Rect(0, 0, width, 1)}},
	}
}

func (c *Concept) drawSettings(b brush, size image.Point) widget.Block {
	text := c.text.Settings
	groups := []string{"◐ " + text.Appearance, "▤ " + text.Minecraft, "◫ " + text.System, "? " + text.About}
	const side = 24
	var rows []widget.Block
	for i, name := range groups {
		rows = append(rows, b.group(i, name, side, i == c.chosen[groupRow]), widget.Text(""))
	}
	options := []struct{ label, purpose, value string }{
		{text.Theme, text.ThemePurpose, c.themes[c.theme].Name},
		{text.Language, text.LanguagePurpose, c.text.Concept.Language},
		{text.Animations, text.AnimationsPurpose, text.On},
		{text.Icons, text.IconsPurpose, text.On},
	}
	width := size.X - side - gapX
	var right []widget.Block
	for i, option := range options {
		right = append(right, b.option(i, option.label, option.purpose, option.value, width), widget.Text(""))
	}
	return widget.Row(gapX, widget.Stack(rows...), widget.Stack(right...))
}

func (b brush) group(index int, name string, width int, isChosen bool) widget.Block {
	style, edge, label := ink(b.Muted), " ", " "+name
	if isChosen {
		style, edge = ink(b.Text).Background(b.raised).Bold(true), ink(b.Selection).Background(b.raised).Render("▌")
	}
	if b.has(groupRow, index) {
		style = ink(b.Ink).Background(b.Selection).Bold(true)
		edge = style.Render("▸")
	}
	return widget.Block{
		Text:    edge + style.Render(fit(label, width-1)),
		Targets: []widget.Target{{ID: groupRow, Index: index, Area: image.Rect(0, 0, width, 1)}},
	}
}

func (b brush) option(index int, label, purpose, value string, width int) widget.Block {
	name, face, marker := ink(b.Text).Bold(true), ink(b.Text).Background(b.Stone), "  "
	surface := b.sunken
	if b.has(optionRow, index) {
		name, face, marker = name.Foreground(b.Selection), ink(b.Ink).Background(b.Selection).Bold(true), "▸ "
		surface = b.raised
	}
	const height = 2
	content := between(name.Render(marker+label), face.Render(" ◂ "+value+" ▸ ")+"  ", width) + "\n" + b.quiet("  "+purpose)
	return widget.Block{
		Text:    paint(content, image.Pt(width, height), b.Text, surface),
		Targets: []widget.Target{{ID: optionRow, Index: index, Area: image.Rect(0, 0, width, height)}},
	}
}

func (c *Concept) drawHelp(b brush, size image.Point) widget.Block {
	const widest = 90
	return b.box(widget.Text(wrap(c.text.Interface.HelpText, min(widest, size.X-2*gapX), size.Y-2*gapY)), size, b.sunken)
}
