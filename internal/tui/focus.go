package tui

import (
	"image"
	"slices"

	"github.com/3nderXP/elo/internal/tui/widget"
)

// onlyMouse are the targets that never take the focus.
var onlyMouse = []string{
	"", widget.TitleBar, widget.MinimizeButton, widget.MaximizeButton, widget.CloseButton, widget.TipButton,
	widget.ScrollArea, widget.ScrollBar, valueBox, pictureArrow, markBox,
}

// oneClick are the rows that a click uses at once. In the other lists, the first one only chooses.
var oneClick = []string{relationRow, optionRow, menuRow, moreRow, pickerRow}

// followsMouse are the rows of what is open for a moment, where the mouse already chooses.
var followsMouse = []string{menuRow, moreRow, pickerRow}

// reachable is everything that can have the focus, where it is on the screen.
func (a *App) reachable() []widget.Target {
	var layers []widget.Placed
	switch {
	case a.menu != nil:
		a.arrangeLayers()
		layers = []widget.Placed{a.menuAtRest()}
	case a.overlay != nil && !a.isTooSmall():
		layers = []widget.Placed{a.drawOverlay()}
	default:
		a.arrangeLayers()
		layers = a.layers
	}
	var targets []widget.Target
	for _, layer := range layers {
		for _, target := range layer.Block.Targets {
			if !slices.Contains(onlyMouse, target.ID) {
				targets = append(targets, a.atRest(target.MovedBy(layer.Area.Min)))
			}
		}
	}
	return targets
}

// atRest is where a slot is while it covers nothing, so the way back goes to what is right above.
func (a *App) atRest(target widget.Target) widget.Target {
	if target.ID == slotTarget && !a.restsUp() {
		target.Area.Min.Y, target.Area.Max.Y = a.size.Y-strip, a.size.Y
	}
	return target
}

// keepFocus finds another spot when the one with the focus is gone, such as a button that was
// used or an area that a smaller terminal does not show.
func (a *App) keepFocus() {
	if a.size == (image.Point{}) {
		return
	}
	targets := a.reachable()
	has := func(id string) func(widget.Target) bool {
		return func(target widget.Target) bool {
			return target.ID == id && (!a.isList(id) || target.Index == a.list(id).chosen())
		}
	}
	if slices.ContainsFunc(targets, func(target widget.Target) bool { return spot{target.ID, target.Index} == a.focus }) {
		return
	}
	for _, id := range []string{a.focus.id, a.content().first().id} {
		if at := slices.IndexFunc(targets, has(id)); at >= 0 {
			a.focus = spot{id, targets[at].Index}
			return
		}
	}
	a.focusFirst(targets)
}

// move goes to what is on that side, wherever it is. Nobody has to know what an area is.
func (a *App) move(key string) {
	if a.moveInList(key) || (key == "down" && a.waitsForRows()) {
		return
	}
	targets := a.reachable()
	at := slices.IndexFunc(targets, func(target widget.Target) bool { return spot{target.ID, target.Index} == a.focus })
	if at < 0 {
		a.focusFirst(targets)
		return
	}
	if next, found := a.nearest(key, targets[at], targets); found {
		a.focusOn(next)
	}
}

func (a *App) nearest(key string, from widget.Target, targets []widget.Target) (next spot, found bool) {
	least := 0
	for _, target := range targets {
		distance, isAhead := a.distanceTo(key, from, target, targets)
		at, isFar := spot{target.ID, target.Index}, found && distance >= least
		if at == a.focus || !isAhead || isFar || !a.isEntrance(target, from) {
			continue
		}
		next, least, found = at, distance, true
	}
	return next, found
}

// waitsForRows keeps the focus at the end of a list that goes on, and asks for what comes next.
func (a *App) waitsForRows() bool {
	shown, isEndless := a.content().(endless)
	if !isEndless || !shown.goesOnAfter(a.focus) {
		return false
	}
	a.do(shown.nextPage())
	return true
}

// distanceTo prefers a list to the buttons beside it, and the page to the hotbar. Only a list, where
// up and down stay inside, leads to what is beside it and at another height.
func (a *App) distanceTo(key string, from, target widget.Target, targets []widget.Target) (distance int, isAhead bool) {
	distance, isAhead = distanceTo(key, from.Area, a.wholeOf(target, from, targets))
	isSideways, isFromPage := key == "left" || key == "right", from.ID != slotTarget
	if isSideways && distance >= lastResort && !a.isList(from.ID) {
		return distance, false
	}
	if isSideways && a.isList(target.ID) {
		distance -= distance % tie
	}
	if target.ID == slotTarget && isFromPage {
		return distance + lastResort, isAhead && !isSideways
	}
	return distance, isAhead
}

// wholeOf is the area of the list of a row, because a list is one thing for who comes from outside.
func (a *App) wholeOf(target, from widget.Target, targets []widget.Target) image.Rectangle {
	if !a.isList(target.ID) || target.ID == from.ID {
		return target.Area
	}
	whole := target.Area
	for _, other := range targets {
		if other.ID == target.ID {
			whole = whole.Union(other.Area)
		}
	}
	whole.Max.Y = max(whole.Max.Y, whole.Min.Y+a.list(target.ID).height)
	return whole
}

func (a *App) focusFirst(targets []widget.Target) {
	if len(targets) > 0 {
		a.focusOn(spot{targets[0].ID, targets[0].Index})
	}
}

// isEntrance keeps the chosen row of a list when the focus comes back to it, and the open section
// when it goes from a window to the hotbar.
func (a *App) isEntrance(target, from widget.Target) bool {
	switch {
	case target.ID == from.ID:
		return true
	case target.ID == slotTarget && !a.isHome():
		return target.Index == a.at.section
	case a.isList(target.ID):
		return target.Index == a.list(target.ID).chosen()
	}
	return true
}

func (a *App) focusOn(next spot) {
	a.focus = next
	if a.isList(next.id) {
		a.list(next.id).choose(next.index)
	}
	if a.menu != nil {
		return
	}
	if watching, isWatching := a.content().(observer); isWatching {
		a.do(watching.focused(next))
	}
}

// moveInList also reaches the rows that are not visible yet.
func (a *App) moveInList(key string) (moved bool) {
	if !a.isList(a.focus.id) {
		return false
	}
	rows := a.list(a.focus.id)
	delta := map[string]int{"up": -rows.columns, "down": rows.columns, "left": -1, "right": 1}[key]
	isSideways := key == "left" || key == "right"
	if rows.tree != nil {
		return !isSideways && a.moveInTree(rows, delta)
	}
	next := a.focus.index + delta
	if next < 0 || next >= rows.total || (isSideways && next/rows.columns != a.focus.index/rows.columns) {
		return false
	}
	a.focusOn(spot{a.focus.id, next})
	return true
}

func (a *App) moveInTree(rows *list, delta int) (moved bool) {
	before := rows.chosen()
	rows.tree.Step(delta)
	a.focus.index = rows.chosen()
	return rows.chosen() != before
}

const (
	// tie is the weight of the distance, so the middle only decides between two that are as near.
	tie = 1000
	// lastResort is farther than anything on the screen.
	lastResort = 1000 * tie
)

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
	distance = (ahead+3*aside)*tie + apartFrom(from.Min.Y+from.Max.Y, to.Min.Y+to.Max.Y)
	if aside > farAside {
		distance += lastResort
	}
	return distance, ahead >= overlap
}

func apartFrom(one, other int) int { return max(one-other, other-one) }

func away(from, end, otherFrom, otherEnd int) int { return max(0, otherFrom-end, from-otherEnd) }

// rowByRow are the lists where each row is another question.
var rowByRow = []string{formField}

// walk goes through everything in reading order, a list only once.
func (a *App) walk(delta int) {
	if slices.Contains(rowByRow, a.focus.id) && a.moveInList(map[int]string{1: "down", -1: "up"}[delta]) {
		return
	}
	var stops []spot
	for _, target := range a.reachable() {
		if !a.isList(target.ID) || target.Index == a.list(target.ID).chosen() {
			stops = append(stops, spot{target.ID, target.Index})
		}
	}
	if len(stops) == 0 {
		return
	}
	at := slices.Index(stops, a.focus)
	next := stops[(max(at, 0)+delta+len(stops))%len(stops)]
	if slices.Contains(rowByRow, next.id) {
		next.index = map[int]int{1: 0, -1: a.list(next.id).total - 1}[delta]
	}
	a.focusOn(next)
}
