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

func (a *App) animate() tea.Cmd {
	moving := a.desktop.IsMoving() || a.overlayMotion.IsMoving() || a.toastMotion.IsMoving()
	if a.animating || !moving {
		return nil
	}
	a.animating = true
	started := time.Now()
	return tea.Tick(motion.Frame, func(time.Time) tea.Msg { return frame{started: started} })
}

// breeze moves the clouds. They are slow, so the program rests between two of them.
type breeze struct{}

const breezePace = 600 * time.Millisecond

// waitForBreeze stops while nobody looks at the terminal.
func (a *App) waitForBreeze() tea.Cmd {
	if a.isWindy || a.isAway || !a.isAnimated() || a.look.landscape == nil {
		return nil
	}
	a.isWindy = true
	return tea.Tick(breezePace, func(time.Time) tea.Msg { return breeze{} })
}

// blow draws again only if the sky is visible.
func (a *App) blow() {
	a.isWindy = false
	isSkyHidden := a.desktop.IsCovered() && !a.isScenic()
	if a.isAway || a.isTooSmall() || isSkyHidden {
		return
	}
	a.look.blow()
	a.isStale = true
}

func (a *App) step(last frame) {
	a.animating = false
	for range motion.StepsIn(time.Since(last.started)) {
		a.desktop.Step()
		a.overlayMotion.Step()
		a.toastMotion.Step()
	}
}

// open shows an overlay, or closes the current one with nil. A new one unfolds
// from the middle.
func (a *App) open(next overlay) {
	isNew := next != nil && next != a.overlay
	a.overlay = next
	if !isNew {
		return
	}
	_, area := a.drawOverlay()
	middle := (area.Min.Y + area.Max.Y) / 2
	a.move(&a.overlayMotion, image.Rect(area.Min.X, middle, area.Max.X, middle+1), area)
}

// notify slides a toast in from the right.
func (a *App) notify(toast *widget.Toast) {
	a.toast = toast
	_, area := a.drawToast()
	a.move(&a.toastMotion, area.Add(image.Pt(area.Dx(), 0)), area)
}

func (a *App) move(moved *motion.Area, from, to image.Rectangle) {
	moved.JumpTo(to)
	if a.isAnimated() {
		moved.JumpTo(from)
		moved.MoveTo(to)
	}
}
