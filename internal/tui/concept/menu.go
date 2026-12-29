package concept

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	// menuRow is a value in the menu of a field.
	menuRow = "menu-row"
	// valueBox is where the value of an option is, which only tells where its menu opens.
	valueBox = "value"
)

// menu has the values of a field, as the one of a web page. What is only on or off has a switch.
type menu struct {
	field  spot
	labels []string
	before int // the value while the menu opened
	choose func(index int)
	// hasThemes shows the theme with the cursor in the landscape of the page. Elo only changes when
	// the user chooses it.
	hasThemes bool
}

func (c *Concept) menuOf(field spot) *menu {
	values := func(labels []string) *menu {
		return &menu{field: field, labels: labels, before: c.values[field.id] % len(labels), choose: func(index int) { c.values[field.id] = index }}
	}
	switch field.id {
	case targetField:
		names := make([]string, len(c.instances))
		for i := range c.instances {
			names[i] = c.targetName(i)
		}
		return &menu{field: field, labels: names, before: c.target, choose: func(index int) { c.target = index }}
	case providerField:
		return values(providers)
	case loaderField:
		return values(sampleLoaders)
	case gameField:
		return values(c.gameSettings())
	case sortButton:
		return &menu{
			field: field, labels: c.orderLabels(field.index), before: c.list(orderRow(field.index)).chosen(),
			choose: func(index int) { c.order(field.index, index) },
		}
	case optionRow:
		option, found := c.optionAt(field.index)
		if !found {
			return nil
		}
		return &menu{
			field: field, labels: option.values, before: c.values[option.id], hasThemes: option.id == themeSetting,
			choose: func(index int) { c.set(option.id, index) },
		}
	}
	return nil
}

// openMenu starts at the value that the field has.
func (c *Concept) openMenu(field spot) {
	opened := c.menuOf(field)
	if opened == nil || len(opened.labels) == 0 {
		return
	}
	c.menu, c.lists[menuRow] = opened, &list{columns: 1}
	c.list(menuRow).choose(opened.before)
	c.focus = spot{menuRow, opened.before}
	c.arrangeLayers()
	if c.values[animationSetting] != 0 {
		return
	}
	area := c.menuAtRest().Area
	first := image.Rect(area.Min.X, area.Min.Y, area.Max.X, area.Min.Y+1)
	if beside, _ := areaOf(field, c.belowMenu); area.Min.Y < beside.Min.Y {
		first = first.Add(image.Pt(0, area.Dy()-1))
	}
	c.unfold.JumpTo(first)
	c.unfold.LeaveTo(area)
}

// previewed is the theme that the page of the settings shows.
func (c *Concept) previewed() theme.Theme {
	if c.menu != nil && c.menu.hasThemes {
		return c.themes[c.list(menuRow).chosen()]
	}
	return c.themes[c.theme()]
}

func (c *Concept) leaveMenu() { c.focus, c.menu = c.menu.field, nil }

func (c *Concept) chooseInMenu(index int) {
	used := c.menu
	c.leaveMenu()
	used.choose(index)
}

// focused is what the page shows with the focus. A field keeps it while its menu is open.
func (c *Concept) focused() spot {
	if c.menu != nil {
		return c.menu.field
	}
	return c.focus
}

func (c *Concept) menuAtRest() widget.Placed { return c.drawMenu(c.belowMenu) }

// areaOf finds something on the screen.
func areaOf(wanted spot, layers []widget.Placed) (area image.Rectangle, found bool) {
	if wanted.id == optionRow {
		wanted.id = valueBox
	}
	for _, layer := range slices.Backward(layers) {
		for _, target := range layer.Block.Targets {
			if (spot{target.ID, target.Index}) == wanted {
				return target.Area.Add(layer.Area.Min), true
			}
		}
	}
	return image.Rectangle{}, false
}

// drawMenu opens below its field, or above it where there are more rows.
func (c *Concept) drawMenu(layers []widget.Placed) widget.Placed {
	field, isShown := areaOf(c.menu.field, layers)
	below, above := c.size.Y-field.Max.Y, field.Min.Y
	drawn := c.menuFor(max(below, above)-outline, field.Dx()-outline)
	size := sizeOf(drawn)
	if !isShown {
		return placeInTheMiddle(drawn, c.size)
	}
	corner := image.Pt(field.Min.X, field.Max.Y)
	if size.Y > below {
		corner.Y = field.Min.Y - size.Y
	}
	if corner.X+size.X > c.windowArea().Max.X-padding {
		corner.X = field.Max.X - size.X
	}
	return placeAt(drawn, image.Pt(max(0, corner.X), max(0, corner.Y)))
}

// menuFor has more space between the values where all of them fit, so they are easy to click.
func (c *Concept) menuFor(height, least int) widget.Block {
	const around = aroundValue - outline
	b, l := newBrush(c.palette(), c.focus, c.profile), c.list(menuRow)
	b.well = b.Stone
	width, items := least, make([]choice, len(c.menu.labels))
	for i, label := range c.menu.labels {
		items[i] = choice{symbol: " ", label: label}
		if i == c.menu.before {
			items[i].symbol = "✓"
		}
		width = max(width, widget.WidthOf(label)+around)
	}
	width = min(width, c.size.X-2*padding)
	isAiry := 2*len(items)+1 <= height
	visible := max(1, min(len(items), height))
	first, end := l.show(len(items), visible, 1)
	rows := b.choiceRows(menuRow, first, items[first:end], width, isAiry)
	return b.outlined(c.scrolled(b, l, rows, sizeOf(rows), visible))
}

// outline is the dark line at both sides of a menu.
const outline = 2

// outlined is something over the page, with the dark line that windows have.
func (b brush) outlined(content widget.Block) widget.Block {
	size, line := sizeOf(content), ink(b.Ink).Background(b.well)
	side := func(half string) widget.Block {
		return widget.Text(strings.TrimSuffix(strings.Repeat(line.Render(half)+"\n", size.Y), "\n"))
	}
	edge := func(half string) widget.Block { return widget.Text(line.Render(strings.Repeat(half, size.X+outline))) }
	return widget.Stack(edge("▀"), widget.Row(0, side("▌"), content, side("▐")), edge("▄"))
}

// unfolded is the menu while it opens, with the rows that already have space.
func (c *Concept) unfolded(placed widget.Placed) widget.Placed {
	if !c.unfold.IsMoving() {
		return placed
	}
	visible := c.unfold.Current().Intersect(placed.Area)
	return widget.Placed{Block: cut(placed.Block, max(1, visible.Dy())), Area: visible}
}

// flip answers the arrows on a switch: it is off on the left and on on the right.
func (c *Concept) flip(key string) (flipped bool) {
	value, isSideways := map[string]int{"right": isOn, "left": isOff}[key]
	if !isSideways || c.menu != nil || c.focus.id != optionRow {
		return false
	}
	option, _ := c.optionAt(c.focus.index)
	if option.isSwitch {
		c.set(option.id, value)
	}
	return option.isSwitch
}

// useOption opens the menu of an option, or turns its switch.
func (c *Concept) useOption(index int) {
	option, _ := c.optionAt(index)
	if option.isSwitch {
		c.set(option.id, isOff-c.values[option.id])
		return
	}
	c.openMenu(spot{optionRow, index})
}

func (c *Concept) set(id string, value int) {
	c.values[id] = value
	switch id {
	case themeSetting:
		c.drawLandscape()
	case languageSetting:
		c.speak(i18n.Languages()[value])
	case animationSetting:
		c.desktop.Animate(value == isOn)
	case nameSetting:
		c.placeDock()
	}
}

// surface is a part of a control with one color.
type surface struct {
	text       string
	face, tone color.Color
}

// control is beside the name of an option. It is four pixels tall with its text in the middle, and has
// a line below, which shows the focus.
func (b brush) control(id spot, behind color.Color, parts ...surface) widget.Block {
	line := b.StoneDark
	if b.focus == id {
		line = b.Selection
	}
	var rows [3]string
	for _, part := range parts {
		width := widget.WidthOf(part.text)
		rows[0] += b.edge("▀", width, behind, part.face)
		rows[1] += ink(part.tone).Background(part.face).Bold(true).Render(part.text)
		rows[2] += b.edge("▀", width, part.face, line)
	}
	drawn := widget.Block{Text: strings.Join(rows[:], "\n")}
	drawn.Targets = []widget.Target{{ID: valueBox, Index: id.index, Area: image.Rectangle{Max: sizeOf(drawn)}}}
	return drawn
}

// selector shows the value that its menu changes.
func (b brush) selector(id spot, value string, width int, behind color.Color) widget.Block {
	return b.control(id, behind, surface{" " + fit(value, width-4) + " ▾ ", b.well, b.Text})
}

// toggle has its handle on the right while it is on.
func (b brush) toggle(id spot, on bool, behind color.Color) widget.Block {
	handle := surface{"  ┃  ", b.StoneLit, b.Ink}
	if on {
		return b.control(id, behind, surface{"  ✓  ", b.Accent, b.Ink}, handle)
	}
	return b.control(id, behind, handle, surface{"  ○  ", b.well, b.Muted})
}
