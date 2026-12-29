package concept

import (
	"image"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

// press returns a command only to leave.
func (c *Concept) press(message tea.KeyPressMsg) tea.Cmd {
	key := message.String()
	if key == "ctrl+c" {
		return tea.Quit
	}
	c.toast = ""
	if c.isTyping() && c.write(message) {
		return nil
	}
	if key == "q" && c.isOnPage() {
		return tea.Quit
	}
	if c.isTooSmall() {
		return nil
	}
	c.act(key)
	c.keepFocus()
	return nil
}

// isOnPage is when nothing is open over the page.
func (c *Concept) isOnPage() bool { return c.overlay == noOverlay && c.menu == nil }

func (c *Concept) act(key string) {
	switch key {
	case "up", "down", "left", "right":
		c.arrow(key)
	case "enter", "space":
		c.activate(c.focus)
	case "esc":
		c.back()
	case "tab":
		c.walk(1)
	case "shift+tab":
		c.walk(-1)
	case "i":
		c.explain()
	}
	if c.isOnPage() {
		c.pressOnPage(key)
	}
}

func (c *Concept) pressOnPage(key string) {
	if section, err := strconv.Atoi(key); err == nil && section >= 1 && section <= len(c.slots) {
		c.open(section - 1)
		return
	}
	arrows := map[string]image.Point{"up": {0, -1}, "down": {0, 1}, "left": {-2, 0}, "right": {2, 0}}
	if arrow, isMove := strings.CutPrefix(key, "shift+"); isMove {
		c.desktop.Move(arrows[arrow])
		return
	}
	if arrow, isResize := strings.CutPrefix(key, "ctrl+"); isResize {
		c.desktop.ResizeWindow(arrows[arrow])
		return
	}
	changes := map[string]func(){
		"p": c.askToPlay,
		"s": c.sortFocused,
		"+": c.desktop.Maximize,
		"-": func() { c.minimize() },
		"x": c.closePage,
		"h": func() { c.set(nameSetting, isOff-c.values[nameSetting]) },

		"n": func() { c.options.IsNew = !c.options.IsNew; c.closePage(); c.focusHome() },
		"b": func() { c.fetching, c.download = addonNamed("Create Fabric"), 0 },
		"t": c.nextTheme,
	}
	if change, found := changes[key]; found {
		change()
	}
}

func (c *Concept) sortFocused() {
	switch {
	case c.section == addonsSection:
		c.openMenu(spot{sortButton, resultOrder})
	case c.isInOne:
		c.openMenu(spot{sortButton, addonOrder})
	case c.section == instancesSection:
		c.openMenu(spot{sortButton, instanceOrder})
	}
}

func (c *Concept) isTyping() bool {
	return slices.Contains([]string{searchField, nameField, versionField}, c.focus.id)
}

func (c *Concept) write(message tea.KeyPressMsg) (written bool) {
	text := map[string]*string{searchField: &c.query, nameField: &c.form.name, versionField: &c.form.version}[c.focus.id]
	switch {
	case message.String() == "backspace":
		letters := []rune(*text)
		*text = string(letters[:max(0, len(letters)-1)])
	case message.Text != "":
		*text += message.Text
	default:
		return false
	}
	c.form.problem = ""
	if c.focus.id == searchField {
		c.list(resultRow).choose(0)
	}
	return true
}

func (c *Concept) arrow(key string) {
	if !c.flip(key) && !c.turnWith(key) {
		c.move(key)
	}
}

// onlyMouse are the targets that never take the focus.
var onlyMouse = []string{
	"", widget.TitleBar, widget.MinimizeButton, widget.MaximizeButton, widget.CloseButton, widget.TipButton,
	widget.ScrollArea, widget.ScrollBar, valueBox, pictureArrow,
}

// oneClick are the rows that a click uses at once. In the other lists, the first one only chooses.
var oneClick = []string{relationRow, optionRow, menuRow}

// followsMouse are the rows of what is open for a moment, where the mouse already chooses.
var followsMouse = []string{menuRow, moreRow}

// reachable is everything that can have the focus, where it is on the screen.
func (c *Concept) reachable() []widget.Target {
	var layers []widget.Placed
	switch {
	case c.menu != nil:
		c.arrangeLayers()
		layers = []widget.Placed{c.menuAtRest()}
	case c.overlay != noOverlay && !c.isTooSmall():
		layers = []widget.Placed{c.drawOverlay()}
	default:
		c.arrangeLayers()
		layers = c.layers
	}
	var targets []widget.Target
	for _, layer := range layers {
		for _, target := range layer.Block.Targets {
			if !slices.Contains(onlyMouse, target.ID) {
				targets = append(targets, c.atRest(target.MovedBy(layer.Area.Min)))
			}
		}
	}
	return targets
}

// atRest is where a slot is while it covers nothing, so the way back goes to what is right above.
func (c *Concept) atRest(target widget.Target) widget.Target {
	if target.ID == slotTarget && !c.restsUp() {
		target.Area.Min.Y, target.Area.Max.Y = c.size.Y-strip, c.size.Y
	}
	return target
}

// keepFocus finds another spot when the one with the focus is gone, such as a button that was
// used or an area that a smaller terminal does not show.
func (c *Concept) keepFocus() {
	if c.size == (image.Point{}) {
		return
	}
	targets := c.reachable()
	has := func(id string) func(widget.Target) bool {
		return func(target widget.Target) bool {
			return target.ID == id && (!c.isList(id) || target.Index == c.list(id).chosen())
		}
	}
	if slices.ContainsFunc(targets, func(target widget.Target) bool { return spot{target.ID, target.Index} == c.focus }) {
		return
	}
	for _, id := range []string{c.focus.id, addonRow, resultRow, instanceTile, optionRow, playButton, packButton} {
		if at := slices.IndexFunc(targets, has(id)); at >= 0 {
			c.focus = spot{id, targets[at].Index}
			return
		}
	}
	c.focusFirst(targets)
}

// move goes to what is on that side, wherever it is. Nobody has to know what an area is.
func (c *Concept) move(key string) {
	if c.moveInList(key) {
		return
	}
	targets := c.reachable()
	at := slices.IndexFunc(targets, func(target widget.Target) bool { return spot{target.ID, target.Index} == c.focus })
	if at < 0 {
		c.focusFirst(targets)
		return
	}
	from, best, nearest := targets[at], -1, 0
	for i, target := range targets {
		distance, isAhead := c.distanceTo(key, from, target, targets)
		isFar := best >= 0 && distance >= nearest
		if i == at || !isAhead || isFar || !c.isEntrance(target, from) {
			continue
		}
		best, nearest = i, distance
	}
	if best >= 0 {
		c.focusOn(spot{targets[best].ID, targets[best].Index})
	}
}

// distanceTo prefers a list to the buttons beside it, and the page to the hotbar.
func (c *Concept) distanceTo(key string, from, target widget.Target, targets []widget.Target) (distance int, isAhead bool) {
	const lastResort = 1000 * tie
	distance, isAhead = distanceTo(key, from.Area, c.wholeOf(target, from, targets))
	if isSideways := key == "left" || key == "right"; isSideways && c.isList(target.ID) {
		distance -= distance % tie
	}
	if target.ID == slotTarget && from.ID != slotTarget {
		distance += lastResort
	}
	return distance, isAhead
}

// wholeOf is the area of the list of a row, because a list is one thing for who comes from outside.
func (c *Concept) wholeOf(target, from widget.Target, targets []widget.Target) image.Rectangle {
	whole := target.Area
	if !c.isList(target.ID) || target.ID == from.ID {
		return whole
	}
	for _, other := range targets {
		if other.ID == target.ID {
			whole = whole.Union(other.Area)
		}
	}
	whole.Max.Y = max(whole.Max.Y, whole.Min.Y+c.list(target.ID).height)
	return whole
}

func (c *Concept) focusFirst(targets []widget.Target) {
	if len(targets) > 0 {
		c.focusOn(spot{targets[0].ID, targets[0].Index})
	}
}

// isEntrance keeps the chosen row of a list when the focus comes back to it.
func (c *Concept) isEntrance(target, from widget.Target) bool {
	if c.isList(target.ID) && target.ID != from.ID {
		return target.Index == c.list(target.ID).chosen()
	}
	return true
}

func (c *Concept) focusOn(next spot) {
	c.focus = next
	if !c.isList(next.id) {
		return
	}
	isOther := c.list(next.id).chosen() != next.index
	c.list(next.id).choose(next.index)
	if isOther {
		c.startAgain(next.id)
	}
}

// startAgain puts at the top what depends on another list.
func (c *Concept) startAgain(id string) {
	below := map[string]string{kindTab: resultRow, groupTab: optionRow, instanceTile: addonRow}
	if dependent, found := below[id]; found {
		c.list(dependent).choose(0)
	}
}

// moveInList also reaches the rows that are not visible yet.
func (c *Concept) moveInList(key string) (moved bool) {
	if !c.isList(c.focus.id) {
		return false
	}
	rows := c.list(c.focus.id)
	delta := map[string]int{"up": -rows.columns, "down": rows.columns, "left": -1, "right": 1}[key]
	isSideways := key == "left" || key == "right"
	if rows.tree != nil {
		return !isSideways && c.moveInTree(rows, delta)
	}
	next := c.focus.index + delta
	if next < 0 || next >= rows.total || (isSideways && next/rows.columns != c.focus.index/rows.columns) {
		return false
	}
	c.focusOn(spot{c.focus.id, next})
	return true
}

func (c *Concept) moveInTree(rows *list, delta int) (moved bool) {
	before := rows.chosen()
	rows.tree.Step(delta)
	c.focus.index = rows.chosen()
	return rows.chosen() != before
}

// tie is the weight of the distance, so the middle only decides between two that are as near.
const tie = 1000

// distanceTo prefers what is straight ahead to what is near but on a side.
func distanceTo(key string, from, to image.Rectangle) (distance int, isAhead bool) {
	ahead, aside := 0, 0
	switch key {
	case "up":
		ahead, aside = 2*(from.Min.Y-to.Max.Y), away(from.Min.X, from.Max.X, to.Min.X, to.Max.X)
	case "down":
		ahead, aside = 2*(to.Min.Y-from.Max.Y), away(from.Min.X, from.Max.X, to.Min.X, to.Max.X)
	case "left":
		ahead, aside = from.Min.X-to.Max.X, 2*away(from.Min.Y, from.Max.Y, to.Min.Y, to.Max.Y)
	case "right":
		ahead, aside = to.Min.X-from.Max.X, 2*away(from.Min.Y, from.Max.Y, to.Min.Y, to.Max.Y)
	}
	if key == "up" || key == "down" {
		return (ahead+3*aside)*tie + apartFrom(from.Min.X+from.Max.X, to.Min.X+to.Max.X), ahead >= 0
	}
	// Neighbors in the hotbar share a column.
	const overlap, farAside = -1, 4
	return (ahead+3*aside)*tie + apartFrom(from.Min.Y+from.Max.Y, to.Min.Y+to.Max.Y), ahead >= overlap && aside <= farAside
}

func apartFrom(one, other int) int { return max(one-other, other-one) }

func away(from, end, otherFrom, otherEnd int) int { return max(0, otherFrom-end, from-otherEnd) }

// walk goes through everything in reading order, a list only once.
func (c *Concept) walk(delta int) {
	var stops []spot
	for _, target := range c.reachable() {
		if !c.isList(target.ID) || target.Index == c.list(target.ID).chosen() {
			stops = append(stops, spot{target.ID, target.Index})
		}
	}
	if len(stops) == 0 {
		return
	}
	at := slices.Index(stops, c.focus)
	c.focusOn(stops[(max(at, 0)+delta+len(stops))%len(stops)])
}

// answering are the layers for the mouse. What is open over the page has it alone.
func (c *Concept) answering() []widget.Placed {
	if c.isOnPage() || len(c.layers) == 0 {
		return c.layers
	}
	return c.layers[len(c.layers)-1:]
}

func (c *Concept) targetAt(point image.Point) (widget.Target, bool) {
	for _, layer := range slices.Backward(c.answering()) {
		if point.In(layer.Area) {
			return layer.TargetAt(point)
		}
	}
	return widget.Target{}, false
}

func (c *Concept) litAt(point image.Point) image.Rectangle {
	target, found := c.targetAt(point)
	if !found || target.ID == widget.TitleBar || target.ID == widget.ScrollArea || slices.Contains(followsMouse, target.ID) {
		return image.Rectangle{}
	}
	return target.Area
}

func (c *Concept) hover(point image.Point) {
	c.mouse = point
	if c.bar != nil {
		c.bar.To(point)
		return
	}
	c.desktop.Drag(point)
	target, found := c.targetAt(point)
	if at := (spot{target.ID, target.Index}); found && at != c.focus && slices.Contains(followsMouse, at.id) {
		c.isSteady = false
		c.focusOn(at)
	}
}

func (c *Concept) isDouble(point image.Point) bool {
	const longest = 400 * time.Millisecond
	is := point == c.lastClick.point && time.Since(c.lastClick.at) < longest
	c.lastClick = click{point, time.Now()}
	return is
}

type click struct {
	point image.Point
	at    time.Time
}

func (c *Concept) click(point image.Point) tea.Cmd {
	c.toast = ""
	c.arrangeLayers()
	target, found := c.targetAt(point)
	if !found && c.menu != nil && !point.In(c.answering()[0].Area) {
		c.leaveMenu()
	}
	if !found {
		return nil
	}
	if target.ID == widget.CloseButton && c.isHome() && c.overlay == noOverlay {
		return tea.Quit
	}
	c.clickOn(target, point)
	c.keepFocus()
	return nil
}

func (c *Concept) clickOn(target widget.Target, point image.Point) {
	if grabbed, isBar := target.Grab(point); isBar {
		c.bar = &grabbed
		return
	}
	if c.overlay != noOverlay && target.ID == widget.CloseButton {
		c.back()
		return
	}
	at := spot{target.ID, target.Index}
	if target.ID == slotTarget {
		c.useDock()
	}
	switch {
	case target.ID == widget.TipButton:
		c.explain()
	case target.ID == pictureArrow:
		c.turnPicture(2*target.Index - 1)
	case target.ID == pictureRow:
		c.showPicture(target.Index, target.Index-c.list(pictureRow).chosen())
	case slices.Contains(oneClick, target.ID):
		c.focusOn(at)
		c.activate(at)
	case slices.Contains(onlyMouse, target.ID):
		if c.overlay == noOverlay {
			c.desktop.Click(c.palette(), point, c.isDouble(point))
			c.settle()
		}
	case c.isList(target.ID) && at != c.focus:
		c.focusOn(at)
	default:
		c.activate(at)
	}
}

// turnWheel moves the view, and not what is chosen.
func (c *Concept) turnWheel(message tea.MouseWheelMsg) {
	notches := map[tea.MouseButton]int{tea.MouseWheelUp: -1, tea.MouseWheelDown: 1}[message.Button]
	point := image.Pt(message.X, message.Y)
	c.arrangeLayers()
	for _, layer := range slices.Backward(c.answering()) {
		if !point.In(layer.Area) {
			continue
		}
		if target, found := layer.Find(widget.ScrollArea, point); found && target.Scroll != nil {
			target.Scroll.Turn(notches)
		}
		return
	}
}
