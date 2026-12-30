package tui

import (
	"image"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// frame advances the animations. There are frames only while something moves.
type frame struct{ started time.Time }

func (a *App) isMoving() bool {
	return a.desktop.IsMoving() || a.reveal.IsMoving() || a.unfold.IsMoving() || a.dock.motion.IsMoving() || len(a.orbs) > 0 || a.isOverlayMoving()
}

func (a *App) animate() tea.Cmd {
	if a.isTicking || !a.isMoving() {
		return nil
	}
	a.isTicking = true
	started := time.Now()
	return tea.Tick(motion.Frame, func(time.Time) tea.Msg { return frame{started} })
}

// moving is an overlay with an animation of its own.
type moving interface {
	isMoving() bool
	step() (hasMoved bool)
}

func (a *App) isOverlayMoving() bool {
	open, canMove := a.overlay.(moving)
	return canMove && open.isMoving()
}

// advance keeps the screen when nothing got to another cell, which is most of the time of a spring.
func (a *App) advance(last frame) {
	a.isTicking = false
	for range motion.StepsIn(time.Since(last.started)) {
		if a.step() {
			a.isStale, a.isArranged = true, false
		}
	}
}

func (a *App) step() (hasMoved bool) {
	open, canMove := a.overlay.(moving)
	moves := []bool{
		a.desktop.Step(), a.reveal.Step(), a.unfold.Step(), a.dock.motion.Step(), len(a.orbs) > 0, canMove && open.step(),
	}
	a.orbs = a.orbs.step(a.size.Y)
	return slices.Contains(moves, true)
}

// breeze moves the clouds. They are slow, so the program rests between two of them.
type breeze struct{}

const breezePace = 600 * time.Millisecond

// waitForBreeze stops while nobody looks at the terminal.
func (a *App) waitForBreeze() tea.Cmd {
	if a.isWindy || a.isAway || !a.isAnimated() || a.landscape == nil {
		return nil
	}
	a.isWindy = true
	return tea.Tick(breezePace, func(time.Time) tea.Msg { return breeze{} })
}

// feelBreeze draws again only if the sky is visible, also the one of the settings.
func (a *App) feelBreeze() {
	a.isWindy = false
	showsLand := !a.isHome() && a.at.section == settingsSection && a.settings.showsLand()
	isSkyHidden := a.desktop.IsCovered() && !a.isScenic() && !showsLand
	if a.isAway || a.isTooSmall() || isSkyHidden {
		return
	}
	a.blow()
	a.isArranged, a.isPageDrawn, a.isStale = false, a.isPageDrawn && !showsLand, true
}

// notify tells something without interrupting.
func (a *App) notify(heading, message string) {
	a.toast, a.isArranged = &widget.Toast{Heading: heading, Message: message}, false
}

func (a *App) slide(moved *motion.Area, from, to image.Rectangle) {
	moved.JumpTo(to)
	if a.isAnimated() {
		moved.JumpTo(from)
		moved.MoveTo(to)
	}
}
