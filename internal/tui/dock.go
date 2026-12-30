package tui

import (
	"image"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/motion"
)

// dock is where the hotbar is. A window has the space to itself: the hotbar sinks, and leaves only
// a row with the names, out of the window. It comes back over the window for who goes to that row
// and stays there, so passing by on the way to something else does nothing.
type dock struct {
	motion motion.Area
	isUp   bool
	// isOver is the mouse on it, and isCalled is when the mouse stayed long enough to mean it.
	isOver   bool
	isCalled bool
	// isUsed is from a choice until the mouse leaves, or the hotbar would cover what was opened.
	isUsed bool
	// turn is how many times the mouse came or left. An older wait means nothing.
	turn int
}

// dwell is when the mouse stayed on the hotbar, or away from it.
type dwell struct{ turn int }

const (
	timeToCall  = 160 * time.Millisecond
	timeToLeave = 320 * time.Millisecond
)

// strip is the row that is always there.
const strip = 1

// watchDock follows the mouse, which holds nothing.
func (a *App) watchDock(point image.Point) tea.Cmd {
	isOver := point.In(a.hotbarArea())
	if isOver == a.dock.isOver {
		return nil
	}
	a.dock.isOver = isOver
	a.dock.turn++
	a.dock.isUsed = a.dock.isUsed && isOver
	if a.dock.isUsed {
		return nil
	}
	wait, turn := timeToLeave, a.dock.turn
	if isOver {
		wait = timeToCall
	}
	return tea.Tick(wait, func(time.Time) tea.Msg { return dwell{turn} })
}

func (a *App) endDwell(ended dwell) {
	if ended.turn == a.dock.turn {
		a.dock.isCalled = a.dock.isOver && !a.dock.isUsed
	}
}

func (a *App) useDock() { a.dock.isUsed, a.dock.isCalled = a.dock.isOver, false }

// restsUp is where the hotbar covers nothing.
func (a *App) restsUp() bool { return a.isHome() && a.hasRoomForDock() }

// hasRoomForDock is about the first screen, also while it is behind a window.
func (a *App) hasRoomForDock() bool {
	const enoughHeight = 34
	return a.size.Y >= enoughHeight && a.hotbar().canRise()
}

func (a *App) wantsDock() bool {
	if !a.hotbar().canRise() {
		return false
	}
	isAsked := a.dock.isCalled || a.focus.id == slotTarget
	return a.restsUp() || (isAsked && a.isOnPage() && !a.isWorking)
}

// moveDock goes to where the hotbar should be now.
func (a *App) moveDock() {
	if a.size == (image.Point{}) {
		return
	}
	isUp := a.wantsDock()
	if isUp == a.dock.isUp {
		return
	}
	a.dock.isUp, a.isArranged = isUp, false
	if !a.isAnimated() {
		a.dock.motion.JumpTo(a.dockDestination())
		return
	}
	a.dock.motion.MoveTo(a.dockDestination())
}

func (a *App) placeDock() {
	if a.size == (image.Point{}) {
		return
	}
	a.dock.isUp = a.wantsDock()
	a.dock.motion.JumpTo(a.dockDestination())
}

func (a *App) dockDestination() image.Rectangle {
	if a.dock.isUp {
		return a.raisedDock()
	}
	return a.sunkDock()
}

func (a *App) raisedDock() image.Rectangle {
	bar := a.hotbar()
	left := max(0, (a.size.X-bar.width())/2)
	return image.Rect(left, a.size.Y-bar.height(), left+bar.width(), a.size.Y)
}

// sunkDock has only its first row on the screen.
func (a *App) sunkDock() image.Rectangle {
	raised := a.raisedDock()
	return raised.Add(image.Pt(0, raised.Dy()-strip))
}

// hotbarArea is the part of the hotbar on the screen.
func (a *App) hotbarArea() image.Rectangle {
	return a.dock.motion.Current().Intersect(image.Rectangle{Max: a.size})
}

func (a *App) isSunk() bool { return !a.dock.isUp && !a.dock.motion.IsMoving() }
