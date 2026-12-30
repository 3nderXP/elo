package tui

import (
	"image"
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
	step()
}

func (a *App) isOverlayMoving() bool {
	open, canMove := a.overlay.(moving)
	return canMove && open.isMoving()
}

func (a *App) step(last frame) {
	a.isTicking = false
	for range motion.StepsIn(time.Since(last.started)) {
		a.desktop.Step()
		a.reveal.Step()
		a.unfold.Step()
		a.dock.motion.Step()
		a.orbs = a.orbs.step(a.size.Y)
		if open, canMove := a.overlay.(moving); canMove {
			open.step()
		}
	}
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
	a.isSteady, a.isStale = !showsLand && a.isPageDrawn(), true
}

// notify tells something without interrupting.
func (a *App) notify(heading, message string) {
	a.toast = &widget.Toast{Heading: heading, Message: message}
}

func (a *App) slide(moved *motion.Area, from, to image.Rectangle) {
	moved.JumpTo(to)
	if a.isAnimated() {
		moved.JumpTo(from)
		moved.MoveTo(to)
	}
}
