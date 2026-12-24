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
	point     image.Point
	lit       image.Rectangle // what would react to a click
	scrolling *widget.ScrollDrag
	last      lastClick
}

// ignores tells that a movement changes nothing on the screen. Most of them do not, and
// drawing for each one would keep the processor busy.
func (a *App) ignores(moved image.Point) bool {
	return a.mouse.scrolling == nil && !a.desktop.IsDragging() && a.litAt(moved) == a.mouse.lit
}

func (a *App) moveMouse(point image.Point) tea.Cmd {
	a.mouse.point = point
	if a.mouse.scrolling != nil {
		a.mouse.scrolling.To(point)
		return a.browser.nextPage()
	}
	a.desktop.Drag(point)
	return nil
}

func (a *App) releaseMouse() {
	a.mouse.scrolling = nil
	a.desktop.Drop()
}

// silentTargets react to the mouse, but are too large to light up.
var silentTargets = []string{"", areaTarget, widget.TitleBar, widget.ScrollArea}

// litAt returns the area that a click at a point would use, in what was drawn last.
func (a *App) litAt(point image.Point) image.Rectangle {
	for _, placed := range slices.Backward(a.reactive) {
		if !point.In(placed.Area) {
			continue
		}
		if target, _ := placed.TargetAt(point); !slices.Contains(silentTargets, target.ID) {
			return target.Area.Intersect(placed.Area)
		}
		return image.Rectangle{}
	}
	return image.Rectangle{}
}

// turnWheel moves the rows under the mouse, and leaves the focus and the selection.
func (a *App) turnWheel(button tea.MouseButton, point image.Point) tea.Cmd {
	notches := map[tea.MouseButton]int{tea.MouseWheelUp: -1, tea.MouseWheelDown: 1}[button]
	if notches == 0 || a.working {
		return nil
	}
	if target, hit := a.scrollAt(point); hit {
		target.Scroll.Turn(notches)
	}
	return a.browser.nextPage()
}

func (a *App) scrollAt(point image.Point) (widget.Target, bool) {
	if a.overlay != nil {
		return placed(a.drawOverlay()).Find(widget.ScrollArea, point)
	}
	return a.desktop.Find(a.look.palette(), widget.ScrollArea, point)
}

// grab starts to drag a scroll bar.
func (a *App) grab(target widget.Target, point image.Point) (grabbed bool) {
	drag, grabbed := target.Grab(point)
	if grabbed {
		a.mouse.scrolling = &drag
	}
	return grabbed
}

func (a *App) click(point image.Point) tea.Cmd {
	double := a.isDoubleClick(point)
	if a.working {
		a.clickWhileWorking(point)
		return nil
	}
	if a.overlay != nil {
		return a.clickInOverlay(point)
	}
	if a.toast != nil {
		_, area := a.drawToast()
		a.toast = nil
		if point.In(area) {
			return nil
		}
	}
	if bar := placed(a.drawTaskbar()); point.In(bar.Area) {
		target, _ := bar.TargetAt(point)
		return a.follow(a.clickTask(target.ID))
	}
	if target, hit := a.desktop.Click(a.look.palette(), point, double); hit {
		return a.clickInWindow(target, point, double)
	}
	target, _ := placed(a.drawHome()).TargetAt(point)
	if target.ID == widget.TipButton {
		return a.follow(a.openTip())
	}
	if target.ID == activeCard {
		return a.openInstance(a.data.status.Active)
	}
	return a.follow(a.home.click(target))
}

func (a *App) clickInOverlay(point image.Point) tea.Cmd {
	target, hit := placed(a.drawOverlay()).TargetAt(point)
	if !hit || a.grab(target, point) {
		return nil
	}
	return a.follow(a.overlay.click(target))
}

func (a *App) clickWhileWorking(point image.Point) {
	if a.progress == nil {
		return
	}
	if target, hit := placed(a.drawProgress()).TargetAt(point); hit && target.ID != widget.TitleBar {
		a.run.work.cancel()
	}
}

func (a *App) clickInWindow(target widget.Target, point image.Point, double bool) tea.Cmd {
	focused, open := a.panels[a.desktop.Focused()]
	if !open || target.ID == "" || a.grab(target, point) {
		return nil
	}
	if target.ID == widget.TipButton {
		return a.follow(a.openTip())
	}
	if rows, hasRows := focused.(opener); hasRows && double {
		return a.follow(rows.doubleClick(target))
	}
	return a.follow(focused.click(target))
}

// clickTask does what taskbars do: the window in use is minimized, and any other
// comes to the front.
func (a *App) clickTask(window string) response {
	if window == "" {
		return response{}
	}
	if window == a.desktop.Focused() {
		a.desktop.Minimize()
		return response{}
	}
	return a.openWindow(window)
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
