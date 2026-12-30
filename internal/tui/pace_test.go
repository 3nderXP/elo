package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/motion"
)

func TestPaceLeavesTimeForTheMessages(t *testing.T) {
	now := time.Now()
	ago := func(milliseconds int) time.Time { return now.Add(-time.Duration(milliseconds) * time.Millisecond) }
	for name, test := range map[string]struct {
		started, ended time.Time
		written        time.Time
		writing, want  time.Duration
	}{
		"after a pause":      {started: ago(500), ended: ago(495), written: ago(494), writing: time.Millisecond},
		"fast":               {started: ago(4), ended: ago(2), written: ago(1), writing: time.Millisecond, want: motion.Frame - 4*time.Millisecond},
		"slow processor":     {started: ago(40), ended: now, written: ago(60), want: 40 * time.Millisecond},
		"slow terminal":      {started: ago(35), ended: ago(30), written: now, writing: 30 * time.Millisecond, want: 35 * time.Millisecond},
		"very slow terminal": {started: ago(900), ended: ago(890), written: now, writing: 890 * time.Millisecond, want: 50 * time.Millisecond},
	} {
		t.Run(name, func(t *testing.T) {
			pace := pace{terminal: &terminal{ended: test.written, took: test.writing}, started: test.started, ended: test.ended}
			if got := pace.wait(now); got != test.want {
				t.Errorf("waits %v, want %v", got, test.want)
			}
		})
	}
}

// TestKeysOfASlowTerminalShareAFrame is about who holds an arrow: the keys must not wait for frames.
func TestKeysOfASlowTerminalShareAFrame(t *testing.T) {
	u := newUserWith(t, "first", "second", "third")
	u.press("2")
	slow := &terminal{ended: time.Now().Add(time.Hour)}
	u.app.pace.terminal = slow
	before := u.app.View().Content
	for range 2 {
		u.app.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if u.app.View().Content != before {
		t.Error("a frame was drawn before its time")
	}
	if !u.app.pace.isWaiting {
		t.Fatal("nothing will draw the last key")
	}
	slow.ended = time.Time{}
	u.app.pace.started, u.app.pace.ended = time.Time{}, time.Time{}
	u.app.Update(drawNow{})
	after := u.app.View().Content
	if after == before || u.app.isStale {
		t.Error("the last key is not on the screen")
	}
	if _, next := u.app.Update(drawNow{}); next != nil || u.app.View().Content != after {
		t.Error("the program draws while nothing changes")
	}
}
