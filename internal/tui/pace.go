package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// pace leaves time between two frames. Bubble Tea asks for the screen after every message, so in a slow
// computer the keys would wait for frames that nobody sees.
type pace struct {
	isOn      bool
	until     time.Time
	isWaiting bool // the end of the rest is on its way
}

// rested draws what changed during the rest.
type rested struct{}

// drew rests as long as the frame took, so drawing never takes more than half of the time.
func (p *pace) drew(started time.Time) {
	const longest = 100 * time.Millisecond
	now := time.Now()
	p.until = now.Add(min(now.Sub(started), longest))
}

func (a *App) isResting() bool { return a.pace.isOn && time.Now().Before(a.pace.until) }

// rest asks for the frame that has to wait.
func (a *App) rest() tea.Cmd {
	if !a.isStale || a.pace.isWaiting || !a.isResting() {
		return nil
	}
	a.pace.isWaiting = true
	return tea.Tick(time.Until(a.pace.until), func(time.Time) tea.Msg { return rested{} })
}

// isPageDrawn is false while the last frame does not have a change of the page.
func (a *App) isPageDrawn() bool { return a.isSteady || !a.isStale }
