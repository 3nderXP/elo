package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestActiveInstanceOpensWithTheKeyboard(t *testing.T) {
	for name, size := range map[string]tea.WindowSizeMsg{"card": {Width: 160, Height: 50}, "line": {Width: 80, Height: 24}} {
		t.Run(name, func(t *testing.T) {
			u := newUserWithIcons(t)
			u.send(size)
			u.press("enter", "a", "enter", "esc", "up")
			u.requireSees(focusMark)
			u.press("enter")
			if focused := u.app.desktop.Focused(); focused != instanceWindow || u.app.opened != "pack" {
				t.Errorf("%q has the focus, with %q", focused, u.app.opened)
			}
		})
	}
}

func TestFocusLeavesAnInstanceThatIsNoLongerActive(t *testing.T) {
	u := newUserWithIcons(t)
	u.press("enter", "a", "enter", "esc", "up")
	u.app.show(loaded{})
	u.press("enter")
	if focused := u.app.desktop.Focused(); focused != instancesWindow {
		t.Errorf("%q has the focus", focused)
	}
}

func TestSmallTerminalAsksForSpace(t *testing.T) {
	u := newUserWith(t, "first")
	u.send(tea.WindowSizeMsg{Width: 40, Height: 10})
	u.requireSees("Make the terminal larger", "48×16", "40×10")
	u.press("enter", "a", "enter")
	if u.active() != "" || !u.app.desktop.IsEmpty() {
		t.Error("keys worked without a visible interface")
	}
	u.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	if u.requireSees("Quit"); strings.Contains(u.screen(), "larger") {
		t.Error("still asks for space")
	}
}
