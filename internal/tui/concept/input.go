package concept

import (
	"image"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

func (c *Concept) press(key string) tea.Cmd {
	c.hasToast = false
	switch key {
	case "q", "ctrl+c":
		return tea.Quit
	case "up", "down", "left", "right":
		c.move(key)
	case "tab":
		c.walk(1)
	case "shift+tab":
		c.walk(-1)
	case "enter", "space":
		c.activate(c.focus)
	case "esc", "backspace":
		c.back()
	case "1", "2", "3", "4", "5":
		c.open(int(key[0] - '1'))
	case "p":
		c.ask(playOverlay, spot{id: acceptButton})
	default:
		c.compare(key)
	}
	return nil
}

// compare changes the sketch, to see another version of the same screen.
func (c *Concept) compare(key string) {
	changes := map[string]func(){
		"v": func() { c.options.KeepsHotbar = !c.options.KeepsHotbar; c.closePage() },
		"h": func() { c.options.OnlyIcons = !c.options.OnlyIcons },
		"n": func() { c.options.IsNew = !c.options.IsNew; c.closePage() },
		"b": func() { c.isFetching, c.download = true, 0 },
		"t": func() { c.theme = (c.theme + 1) % len(c.themes) },
		"c": func() { c.hasKeys = !c.hasKeys },
		"x": c.closePage,
		"+": c.desktop.Maximize,
	}
	if change, found := changes[key]; found {
		change()
		c.arrange()
	}
}

// open goes to a section. The first one is the title screen, which is behind the window.
func (c *Concept) open(section int) {
	c.overlay = noOverlay
	if section == homeSection {
		c.closePage()
		return
	}
	wasHome := c.isHome()
	c.section, c.isInOne = section, false
	c.focus = map[int]spot{
		instancesSection: {instanceTile, c.chosen[instanceTile]}, addonsSection: {id: searchField},
		settingsSection: {id: optionRow}, helpSection: {slotTarget, helpSection},
	}[section]
	c.desktop.Rename(pageWindow, c.hotbar().slots[section].label)
	if !wasHome {
		return
	}
	c.desktop.Open(pageWindow, c.originOf(section))
	if !c.options.KeepsHotbar {
		c.dock.JumpTo(c.menuArea())
		c.dock.MoveTo(c.hotbarArea())
		c.isDocked = true
	}
}

// originOf is the slot of a section, where its window comes from and goes to.
func (c *Concept) originOf(section int) image.Rectangle {
	bar := c.hotbar().draw(c.brush())
	return bar.Targets[section].Area.Add(c.hotbarArea().Min)
}

func (c *Concept) closePage() {
	c.overlay = noOverlay
	if !c.isHome() {
		c.desktop.Close()
	}
	c.settle()
}

// settle follows a window that was closed, also by its own button.
func (c *Concept) settle() {
	if !c.isHome() {
		return
	}
	c.section, c.isInOne = homeSection, false
	c.focusHome()
	if c.isDocked && !c.options.KeepsHotbar {
		c.isDocked = false
		area := c.menuArea()
		c.dock.JumpTo(c.hotbarArea())
		c.dock.LeaveTo(area)
	}
	c.isDocked = false
}

func (c *Concept) focusHome() {
	c.focus = spot{id: playButton}
	if c.options.IsNew {
		c.focus = spot{id: packButton}
	}
}

func (c *Concept) back() {
	switch {
	case c.overlay != noOverlay:
		c.overlay, c.focus = noOverlay, c.behind
	case c.isInOne:
		c.leaveInstance()
	default:
		c.closePage()
	}
}

func (c *Concept) leaveInstance() {
	c.isInOne = false
	c.focus = spot{instanceTile, c.chosen[instanceTile]}
	c.desktop.Rename(pageWindow, c.text.Interface.Instances)
}

func (c *Concept) ask(overlay overlay, focus spot) {
	if c.overlay != noOverlay {
		return
	}
	c.overlay, c.behind, c.focus = overlay, c.focus, focus
}

func (c *Concept) activate(at spot) {
	c.focus = at
	switch at.id {
	case slotTarget, menuButton:
		c.open(at.index)
	case playButton:
		c.ask(playOverlay, spot{id: acceptButton})
	case moreButton:
		c.ask(moreOverlay, spot{id: moreRow})
	case switchButton:
		c.open(instancesSection)
	case openButton, instanceTile:
		c.openInstance()
	case addButton, packButton:
		c.open(addonsSection)
	case installHere, resultRow:
		c.isFetching, c.download = true, 0
	case kindTab, groupRow:
		c.chosen[at.id] = at.index
	case optionRow:
		c.theme = (c.theme + 1) % len(c.themes)
		c.drawLandscape()
	case acceptButton, cancelButton, moreRow:
		c.back()
	}
}

func (c *Concept) openInstance() {
	if c.isHome() {
		c.chosen[instanceTile] = 0
		c.open(instancesSection)
	}
	c.isInOne, c.focus = true, spot{id: playButton}
	c.desktop.Rename(pageWindow, c.text.Interface.Instances+" › "+c.selected().name)
}

// reachable is everything that can have the focus, where it is on the screen.
func (c *Concept) reachable() []widget.Target {
	c.draw()
	layers := c.layers
	if c.overlay != noOverlay {
		layers = layers[len(layers)-1:]
	}
	var targets []widget.Target
	for _, layer := range layers {
		for _, target := range layer.Block.Targets {
			if !isOfWindow(target.ID) {
				targets = append(targets, target.MovedBy(layer.Area.Min))
			}
		}
	}
	return targets
}

func isOfWindow(id string) bool {
	return slices.Contains([]string{"", widget.TitleBar, widget.MinimizeButton, widget.MaximizeButton, widget.CloseButton}, id)
}

// move goes to what is on that side, wherever it is. Nobody has to know what an area is.
func (c *Concept) move(key string) {
	targets := c.reachable()
	at := slices.IndexFunc(targets, func(target widget.Target) bool { return spot{target.ID, target.Index} == c.focus })
	if at < 0 {
		c.focusFirst(targets)
		return
	}
	if c.moveInList(key) {
		return
	}
	from, best, nearest := targets[at], -1, 0
	for i, target := range targets {
		distance, isAhead := distanceTo(key, from.Area, target.Area)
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

func (c *Concept) focusFirst(targets []widget.Target) {
	if len(targets) > 0 {
		c.focusOn(spot{targets[0].ID, targets[0].Index})
	}
}

// isEntrance keeps the chosen row of a list when the focus comes back to it.
func (c *Concept) isEntrance(target, from widget.Target) bool {
	if _, isList := c.lists[target.ID]; isList && target.ID != from.ID {
		return target.Index == c.chosen[target.ID]
	}
	return true
}

func (c *Concept) focusOn(next spot) {
	c.focus = next
	if _, isList := c.lists[next.id]; isList {
		c.chosen[next.id] = next.index
	}
}

// moveInList also reaches the rows that are not visible yet.
func (c *Concept) moveInList(key string) (moved bool) {
	rows, isList := c.lists[c.focus.id]
	if !isList {
		return false
	}
	delta := map[string]int{"up": -rows.columns, "down": rows.columns, "left": -1, "right": 1}[key]
	next := c.focus.index + delta
	isSideways := key == "left" || key == "right"
	if next < 0 || next >= rows.total || (isSideways && next/rows.columns != c.focus.index/rows.columns) {
		return false
	}
	c.focusOn(spot{c.focus.id, next})
	return true
}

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
		return ahead + 3*aside, ahead >= 0
	}
	// Neighbors in the hotbar share a column.
	const overlap, farAside = -1, 4
	return ahead + 3*aside, ahead >= overlap && aside <= farAside
}

func away(from, end, otherFrom, otherEnd int) int { return max(0, otherFrom-end, from-otherEnd) }

// walk goes through everything in reading order, a list only once.
func (c *Concept) walk(delta int) {
	var stops []spot
	for _, target := range c.reachable() {
		_, isList := c.lists[target.ID]
		if !isList || target.Index == c.chosen[target.ID] {
			stops = append(stops, spot{target.ID, target.Index})
		}
	}
	if len(stops) == 0 {
		return
	}
	at := slices.Index(stops, c.focus)
	c.focusOn(stops[(max(at, 0)+delta+len(stops))%len(stops)])
}

func (c *Concept) targetAt(point image.Point) (widget.Target, bool) {
	for _, layer := range slices.Backward(c.layers) {
		if point.In(layer.Area) {
			return layer.TargetAt(point)
		}
	}
	return widget.Target{}, false
}

func (c *Concept) litAt(point image.Point) image.Rectangle {
	target, found := c.targetAt(point)
	if !found || target.ID == widget.TitleBar {
		return image.Rectangle{}
	}
	return target.Area
}

func (c *Concept) click(point image.Point) {
	c.hasToast = false
	c.draw()
	target, found := c.targetAt(point)
	if !found {
		return
	}
	at := spot{target.ID, target.Index}
	if c.overlay != noOverlay {
		c.clickInOverlay(at)
		return
	}
	if isOfWindow(target.ID) {
		c.desktop.Click(c.palette(), point, false)
		c.settle()
		return
	}
	if _, isList := c.lists[target.ID]; isList && at != c.focus {
		c.focusOn(at)
		return
	}
	c.activate(at)
}

func (c *Concept) clickInOverlay(at spot) {
	if at.id == widget.CloseButton || !isOfWindow(at.id) {
		c.back()
	}
}

func (c *Concept) turnWheel(button tea.MouseButton) {
	key := map[tea.MouseButton]string{tea.MouseWheelUp: "up", tea.MouseWheelDown: "down"}[button]
	if key != "" {
		c.moveInList(key)
	}
}
