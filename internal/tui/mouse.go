package tui

import (
	"image"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const doubleClickTime = 400 * time.Millisecond

type lastClick struct {
	point image.Point
	time  time.Time
}

// mouse is where the pointer is and what it holds.
type mouse struct {
	point image.Point
	over  widget.Target // what would react to a click
	bar   *widget.ScrollDrag
	last  lastClick
}

// ignores tells that a movement changes nothing on the screen. Most of them do not, and
// drawing for each one would keep the processor busy.
func (a *App) ignores(moved tea.MouseMotionMsg) bool {
	over := a.answerAt(image.Pt(moved.X, moved.Y))
	isSame := over.ID == a.mouse.over.ID && over.Index == a.mouse.over.Index && over.Area == a.mouse.over.Area
	return a.mouse.bar == nil && !a.desktop.IsDragging() && isSame
}

// answering are the layers for the mouse. What is open over the page has it alone.
func (a *App) answering() []widget.Placed {
	isAlone := !a.isOnPage() || a.progress != nil
	if !isAlone || len(a.layers) == 0 {
		return a.layers
	}
	return a.layers[len(a.layers)-1:]
}

func (a *App) targetAt(point image.Point) (widget.Target, bool) {
	for _, layer := range slices.Backward(a.answering()) {
		if point.In(layer.Area) {
			return layer.TargetAt(point)
		}
	}
	return widget.Target{}, false
}

// silentTargets react to the mouse, but do not light up.
var silentTargets = []string{"", widget.TitleBar, widget.ScrollArea}

// answerAt is empty where a click would do nothing.
func (a *App) answerAt(point image.Point) widget.Target {
	target, found := a.targetAt(point)
	if !found || slices.Contains(silentTargets, target.ID) || (a.isWorking && a.progress == nil) {
		return widget.Target{}
	}
	return target
}

func (a *App) litAt(point image.Point) image.Rectangle {
	target := a.answerAt(point)
	if slices.Contains(followsMouse, target.ID) {
		return image.Rectangle{}
	}
	return target.Area
}

func (a *App) moveMouse(message tea.MouseMotionMsg) {
	point := image.Pt(message.X, message.Y)
	a.mouse.point = point
	if message.Button == tea.MouseNone {
		a.do(a.watchDock(point))
	}
	if a.mouse.bar != nil {
		a.mouse.bar.To(point)
		a.askForMore()
		return
	}
	a.desktop.Drag(point)
	target := a.answerAt(point)
	if at := (spot{target.ID, target.Index}); at != a.focus && slices.Contains(followsMouse, at.id) && !a.isWorking {
		a.focusOn(at)
	}
}

func (a *App) releaseMouse() {
	a.mouse.bar = nil
	a.desktop.Drop()
}

func (a *App) isDoubleClick(point image.Point) bool {
	now := time.Now()
	double := point == a.mouse.last.point && now.Sub(a.mouse.last.time) < doubleClickTime
	a.mouse.last = lastClick{point: point, time: now}
	if double {
		a.mouse.last = lastClick{}
	}
	return double
}

// click tells whether what has the focus may be gone.
func (a *App) click(point image.Point) (mayLoseFocus bool) {
	if a.isWorking {
		a.clickWhileWorking(point)
		return false
	}
	if a.toast != nil {
		area := a.drawToast().Area
		a.toast = nil
		if point.In(area) && a.isOnPage() {
			return false
		}
		a.arrangeLayers()
	}
	target, found := a.targetAt(point)
	if !found && a.menu != nil && !point.In(a.answering()[0].Area) {
		a.leaveMenu()
	}
	if !found {
		return false
	}
	a.clickOn(target, point)
	return true
}

func (a *App) clickWhileWorking(point image.Point) {
	if target, hit := a.targetAt(point); hit && a.progress != nil && target.ID != widget.TitleBar {
		a.run.work.cancel()
	}
}

func (a *App) clickOn(target widget.Target, point image.Point) {
	if grabbed, isBar := target.Grab(point); isBar {
		a.mouse.bar = &grabbed
		a.askForMore()
		return
	}
	at := spot{target.ID, target.Index}
	switch {
	case a.overlay != nil && target.ID == widget.CloseButton:
		a.closeOverlay()
	case target.ID == widget.CloseButton && a.isHome():
		a.do(tea.Quit)
	case target.ID == widget.TipButton:
		a.explain()
	case target.ID == slotTarget:
		a.useDock()
		a.activate(at)
	case target.ID == pictureArrow || target.ID == markBox:
		a.follow(a.overlay.use(at))
	case slices.Contains(oneClick, target.ID):
		a.focusOn(at)
		a.activate(at)
	case slices.Contains(onlyMouse, target.ID):
		a.clickOnFrame(point)
	case a.isList(target.ID) && at != a.focus:
		a.focusOn(at)
	default:
		a.activate(at)
	}
}

func (a *App) closeOverlay() {
	if long, hasSteps := a.overlay.(stepped); hasSteps {
		a.follow(long.abandon())
		return
	}
	a.back()
}

func (a *App) clickOnFrame(point image.Point) {
	if a.overlay == nil {
		a.desktop.Click(a.palette(), point, a.isDoubleClick(point))
		a.settle()
	}
}

// turnWheel moves the rows under the mouse, and leaves the focus and the selection.
func (a *App) turnWheel(message tea.MouseWheelMsg) {
	notches := map[tea.MouseButton]int{tea.MouseWheelUp: -1, tea.MouseWheelDown: 1}[message.Button]
	if notches == 0 || a.isWorking {
		return
	}
	point := image.Pt(message.X, message.Y)
	for _, layer := range slices.Backward(a.answering()) {
		if !point.In(layer.Area) {
			continue
		}
		if target, found := layer.Find(widget.ScrollArea, point); found && target.Scroll != nil {
			target.Scroll.Turn(notches)
			a.askForMore()
		}
		return
	}
}

func (a *App) askForMore() {
	if scrolling, isAsking := a.content().(scroller); isAsking {
		a.do(scrolling.wheeled())
	}
}
