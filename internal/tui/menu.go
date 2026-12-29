package tui

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	// menuRow is a value in the menu of a field.
	menuRow = "menu-row"
	// valueBox is where the value of an option is, which only tells where its menu opens.
	valueBox = "value"
)

// menu has the options of a field, as the one of a web page. What is only on or off has a switch.
type menu struct {
	choice
	field spot
}

// openMenu starts at the option that the field has.
func (a *App) openMenu(field spot, opened choice) {
	if len(opened.options) == 0 {
		return
	}
	a.menu, a.lists[menuRow] = &menu{choice: opened, field: field}, &list{columns: 1}
	a.list(menuRow).choose(opened.chosen)
	a.focus = spot{menuRow, opened.chosen}
	a.arrangeLayers()
	if !a.isAnimated() {
		return
	}
	area := a.menuAtRest().Area
	first := image.Rect(area.Min.X, area.Min.Y, area.Max.X, area.Min.Y+1)
	if beside, _ := areaOf(field, a.belowMenu); area.Min.Y < beside.Min.Y {
		first = first.Add(image.Pt(0, area.Dy()-1))
	}
	a.unfold.JumpTo(first)
	a.unfold.LeaveTo(area)
}

// previewed is the theme that the page of the settings shows.
func (a *App) previewed() theme.Theme {
	if a.menu != nil && a.menu.hasThemes {
		return a.themes[a.list(menuRow).chosen()]
	}
	return a.theme
}

func (a *App) leaveMenu() { a.focus, a.menu = a.menu.field, nil }

func (a *App) chooseInMenu(index int) {
	used := a.menu
	a.leaveMenu()
	a.follow(a.keepOpen(used.choose(index)))
}

// focused is what the page shows with the focus. A field keeps it while its menu is open.
func (a *App) focused() spot {
	if a.menu != nil {
		return a.menu.field
	}
	return a.focus
}

func (a *App) menuAtRest() widget.Placed { return a.drawMenu(a.belowMenu) }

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
func (a *App) drawMenu(layers []widget.Placed) widget.Placed {
	field, isShown := areaOf(a.menu.field, layers)
	below, above := a.size.Y-field.Max.Y, field.Min.Y
	drawn := a.menuFor(max(below, above)-outline, field.Dx()-outline)
	size := sizeOf(drawn)
	if !isShown {
		return placeInTheMiddle(drawn, a.size)
	}
	corner := image.Pt(field.Min.X, field.Max.Y)
	if size.Y > below {
		corner.Y = field.Min.Y - size.Y
	}
	if corner.X+size.X > a.windowArea().Max.X-padding {
		corner.X = field.Max.X - size.X
	}
	return placeAt(drawn, image.Pt(max(0, corner.X), max(0, corner.Y)))
}

// menuFor has more space between the values where all of them fit, so they are easy to click.
func (a *App) menuFor(height, least int) widget.Block {
	const around = aroundValue - outline
	b, l := a.brushWith(a.palette(), a.focus), a.list(menuRow)
	b.well = b.Stone
	width, items := least, make([]entry, len(a.menu.options))
	for i, label := range a.menu.options {
		items[i] = entry{symbol: " ", label: label}
		if i == a.menu.chosen {
			items[i].symbol = "✓"
		}
		width = max(width, widget.WidthOf(label)+around)
	}
	width = min(width, a.size.X-2*padding)
	isAiry := 2*len(items)+1 <= height
	visible := max(1, min(len(items), height))
	first, end := l.show(len(items), visible, 1)
	rows := b.entryRows(menuRow, first, items[first:end], width, isAiry)
	return b.outlined(a.scrolled(b, l, rows, sizeOf(rows), visible))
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
func (a *App) unfolded(placed widget.Placed) widget.Placed {
	if !a.unfold.IsMoving() {
		return placed
	}
	visible := a.unfold.Current().Intersect(placed.Area)
	return widget.Placed{Block: cut(placed.Block, max(1, visible.Dy())), Area: visible}
}

// flip answers the arrows on a switch: it is off on the left and on on the right.
func (a *App) flip(key string) (flipped bool) {
	value, isSideways := map[string]int{"right": isOn, "left": isOff}[key]
	if !isSideways || a.menu != nil {
		return false
	}
	field, found := a.choiceAt(a.focus)
	if !found || !field.isSwitch {
		return false
	}
	if field.chosen != value {
		a.follow(a.keepOpen(field.choose(value)))
	}
	return true
}

// useChoice opens the menu of a field, or turns its switch.
func (a *App) useChoice(at spot, field choice) {
	if field.isSwitch {
		a.follow(a.keepOpen(field.choose(isOff - field.chosen)))
		return
	}
	a.openMenu(at, field)
}

func (a *App) choiceAt(at spot) (choice, bool) {
	fields, hasFields := a.content().(chooser)
	if !hasFields {
		return choice{}, false
	}
	return fields.choiceAt(at)
}

// keepOpen is for the answer of a field, which never closes the dialog where it is.
func (a *App) keepOpen(answer response) response {
	answer.overlay = cmp.Or(answer.overlay, a.overlay)
	return answer
}

// The options of a switch.
const (
	isOn = iota
	isOff
)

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
