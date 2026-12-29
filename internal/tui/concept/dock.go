package concept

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
func (c *Concept) watchDock(point image.Point) tea.Cmd {
	isOver := point.In(c.hotbarArea())
	if isOver == c.dock.isOver {
		return nil
	}
	c.dock.isOver = isOver
	c.dock.turn++
	c.dock.isUsed = c.dock.isUsed && isOver
	if c.dock.isUsed {
		return nil
	}
	wait, turn := timeToLeave, c.dock.turn
	if isOver {
		wait = timeToCall
	}
	return tea.Tick(wait, func(time.Time) tea.Msg { return dwell{turn} })
}

func (c *Concept) endDwell(ended dwell) {
	if ended.turn == c.dock.turn {
		c.dock.isCalled = c.dock.isOver && !c.dock.isUsed
	}
}

func (c *Concept) useDock() { c.dock.isUsed, c.dock.isCalled = c.dock.isOver, false }

// restsUp is where the hotbar covers nothing.
func (c *Concept) restsUp() bool { return c.isHome() && c.hasRoomForDock() }

// hasRoomForDock is about the first screen, also while it is behind a window.
func (c *Concept) hasRoomForDock() bool {
	const enoughHeight = 34
	return c.size.Y >= enoughHeight && c.hotbar().canRise()
}

func (c *Concept) wantsDock() bool {
	if !c.hotbar().canRise() {
		return false
	}
	isAsked := c.dock.isCalled || c.focus.id == slotTarget
	return c.restsUp() || (isAsked && c.overlay == noOverlay)
}

// moveDock goes to where the hotbar should be now.
func (c *Concept) moveDock() {
	isUp := c.wantsDock()
	if isUp == c.dock.isUp {
		return
	}
	c.dock.isUp = isUp
	if c.values[animationSetting] != 0 {
		c.dock.motion.JumpTo(c.dockDestination())
		return
	}
	c.dock.motion.MoveTo(c.dockDestination())
}

func (c *Concept) placeDock() {
	c.dock.isUp = c.wantsDock()
	c.dock.motion.JumpTo(c.dockDestination())
}

func (c *Concept) dockDestination() image.Rectangle {
	if c.dock.isUp {
		return c.raisedDock()
	}
	return c.sunkDock()
}

func (c *Concept) raisedDock() image.Rectangle {
	bar := c.hotbar()
	left := max(0, (c.size.X-bar.width())/2)
	return image.Rect(left, c.size.Y-bar.height(), left+bar.width(), c.size.Y)
}

// sunkDock has only its first row on the screen.
func (c *Concept) sunkDock() image.Rectangle {
	raised := c.raisedDock()
	return raised.Add(image.Pt(0, raised.Dy()-strip))
}

// hotbarArea is the part of the hotbar on the screen.
func (c *Concept) hotbarArea() image.Rectangle {
	return c.dock.motion.Current().Intersect(image.Rectangle{Max: c.size})
}

func (c *Concept) isSunk() bool { return !c.dock.isUp && !c.dock.motion.IsMoving() }
