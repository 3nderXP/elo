package tui

import (
	"os"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/motion"
)

// pace decides when to draw. Bubble Tea asks for the screen after every message, and a held key or a mouse in
// motion sends more of them than an old computer can draw: they would wait in a line that only grows.
type pace struct {
	// terminal is nil in a test, where every frame is drawn at once.
	terminal *terminal
	started  time.Time
	ended    time.Time
	// isEarly is decided only once for each message. The terminal may finish something right after it, and
	// then nobody would draw the frame.
	isEarly bool
	// isWaiting is when a message already comes for the next frame.
	isWaiting bool
}

// drawNow is when the next frame can be drawn.
type drawNow struct{}

// wait is zero for who comes after a pause, so a single key shows at once. Otherwise the messages have as much
// time as the last frame took, in the program and in the terminal.
func (p *pace) wait(now time.Time) time.Duration {
	const longest = 50 * time.Millisecond
	if p.terminal == nil {
		return 0
	}
	shown, took := p.terminal.lastWrite()
	rest := min(p.ended.Sub(p.started)+took, longest)
	ready := later(p.started.Add(motion.Frame), later(p.ended, shown).Add(rest))
	return max(0, ready.Sub(now))
}

func later(one, other time.Time) time.Time {
	if one.After(other) {
		return one
	}
	return other
}

// next returns the message for a frame that cannot be drawn now.
func (p *pace) next() tea.Cmd {
	wait := p.wait(time.Now())
	p.isEarly = wait > 0
	if p.isWaiting || !p.isEarly {
		return nil
	}
	p.isWaiting = true
	return tea.Tick(wait, func(time.Time) tea.Msg { return drawNow{} })
}

// terminal is where Elo is shown. It knows how long the last frame took there, because Bubble Tea does nothing
// else while a slow one receives it.
type terminal struct {
	*os.File
	lock  sync.Mutex
	ended time.Time
	took  time.Duration
}

func (t *terminal) Write(text []byte) (int, error) {
	started := time.Now()
	written, err := t.File.Write(text)
	t.lock.Lock()
	defer t.lock.Unlock()
	t.ended = time.Now()
	t.took = t.ended.Sub(started)
	return written, err
}

func (t *terminal) lastWrite() (ended time.Time, took time.Duration) {
	t.lock.Lock()
	defer t.lock.Unlock()
	return t.ended, t.took
}
