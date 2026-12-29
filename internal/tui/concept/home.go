package concept

import (
	"image"
	"strings"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	playButton    = "play"
	openButton    = "open"
	switchButton  = "switch"
	moreButton    = "more"
	addButton     = "add"
	createButton  = "create"
	packButton    = "pack"
	importButton  = "import"
	captureButton = "capture"
	menuButton    = "menu"
)

type placedLogo struct {
	art    bitmap
	corner image.Point
}

// drawHome is the title screen: what was played last, one key away, and the menu.
func (c *Concept) drawHome() (widget.Placed, placedLogo) {
	b := c.brush()
	space := c.size
	if c.options.KeepsHotbar {
		space = c.workspace()
	}
	card := c.drawCard(b, space)
	size := sizeOf(card)

	logo := placedLogo{art: c.icons.logo(b.Palette, c.theme, 2)}
	if space.Y < size.Y+logo.art.cells().Y+2*gapY {
		logo.art = c.icons.logo(b.Palette, c.theme, 1)
	}
	height := logo.art.cells().Y + gapY + size.Y
	if height > space.Y {
		logo.art, height = newBitmap(image.Point{}), size.Y
	}
	top := (space.Y - height) / 2
	logo.corner = image.Pt((space.X-logo.art.size.X)/2, top)
	return placeAt(card, image.Pt((space.X-size.X)/2, top+height-size.Y)), logo
}

func (c *Concept) drawCard(b brush, space image.Point) widget.Block {
	title, content := c.text.Concept.Continue, c.drawLastPlayed(b, space)
	if c.options.IsNew {
		title, content = c.text.Concept.Start, c.drawStart(b, space)
	}
	if !c.options.KeepsHotbar {
		content = c.besideMenu(b, content, space)
	}
	content = widget.Stack(widget.Text(""), widget.Row(0, widget.Text(" "), content, widget.Text(" ")), widget.Text(""))
	size := sizeOf(content)
	window := widget.Window{
		Title: title, Size: widget.WindowSize(size), Focused: c.isHome() && c.overlay == noOverlay,
		Controls: widget.NoControls,
	}
	return window.Draw(b.Palette, content)
}

const wideCard = 92 // where the menu fits beside the instance

func (c *Concept) besideMenu(b brush, content widget.Block, space image.Point) widget.Block {
	menu := c.drawMenu(b, sizeOf(content), space)
	if space.X < wideCard {
		return widget.Stack(content, widget.Text(""), menu)
	}
	rule := ink(b.Stone).Render(strings.TrimSuffix(strings.Repeat("│\n", sizeOf(content).Y), "\n"))
	return widget.Row(gapX, content, widget.Text(rule), menu)
}

// drawMenu is what becomes the hotbar. Its place stays empty while the hotbar is there.
func (c *Concept) drawMenu(b brush, content, space image.Point) widget.Block {
	const gap = 1
	width := 22
	slots := c.hotbar().slots[1:]
	isBelow := space.X < wideCard
	if isBelow {
		width = (content.X - gap) / 2
	}
	var items []widget.Block
	for i, item := range slots {
		items = append(items, b.button(button{id: menuButton, index: i + 1, symbol: item.symbol, label: item.label, shape: widget.Flat, width: width}))
	}
	menu := widget.Stack(items...)
	if isBelow {
		menu = widget.Stack(widget.Row(gap, items[:2]...), widget.Row(gap, items[2:]...))
	}
	if c.isDocked || c.dock.IsMoving() {
		size := sizeOf(menu)
		return widget.Text(paint("", size, b.Text, b.Panel))
	}
	return menu
}

// menuArea is where the menu is on the screen, for its way to the hotbar and back.
func (c *Concept) menuArea() image.Rectangle {
	card, _ := c.drawHome()
	var area image.Rectangle
	for _, target := range card.Block.Targets {
		if target.ID == menuButton {
			area = area.Union(target.Area.Add(card.Area.Min))
		}
	}
	return area
}

func (c *Concept) drawLastPlayed(b brush, space image.Point) widget.Block {
	last := sampleInstances[0]
	icon := c.icons.ofInstance(last, homeIcon(space), b.Panel)
	facts := widget.Stack(
		widget.Text(ink(b.Selection).Bold(true).Render(last.name)),
		widget.Text(b.quiet(c.describe(last))),
		widget.Text(ink(b.Accent).Render("● "+c.text.Interface.Active)+b.quiet(" · "+c.text.Concept.Yesterday)),
	)
	text := c.text.Interface
	buttons := widget.Row(gapX,
		b.button(button{id: playButton, symbol: "▷", label: text.Play, weight: primary, width: 20}),
		b.button(button{id: openButton, symbol: "→", label: text.Open}),
		b.button(button{id: switchButton, symbol: "▦", label: c.text.Concept.Switch}),
	)
	blank := widget.Text("")
	if sizeOf(icon).Y < 6 {
		return widget.Stack(widget.Row(gapX, icon, facts), blank, buttons)
	}
	return widget.Row(gapX+1, icon, widget.Stack(facts, blank, blank, buttons))
}

func homeIcon(space image.Point) int {
	const enough = 26
	if space.Y < enough || space.X < wideCard {
		return 1
	}
	return 2
}

// drawStart is the first time: the ways to have an instance, the easiest one first.
func (c *Concept) drawStart(b brush, space image.Point) widget.Block {
	width := min(56, space.X-10)
	text := c.text
	options := []button{
		{id: packButton, symbol: "⌕", label: text.Interface.FindModpack, weight: primary, width: width},
		{id: captureButton, symbol: "⧉", label: text.Replicas.FromMinecraft, width: width},
		{id: createButton, symbol: "+", label: text.Interface.Create, width: width},
	}
	blocks := []widget.Block{widget.Text(wrap(text.Concept.StartPurpose, width, 3)), widget.Text("")}
	for _, option := range options {
		blocks = append(blocks, b.button(option))
	}
	return widget.Stack(blocks...)
}

func (c *Concept) describe(shown instance) string {
	return shown.version + " · " + shown.loader + " · " + c.text.Concept.Addons(shown.addons)
}
