package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestActiveInstanceOpensWithTheKeyboard(t *testing.T) {
	for name, size := range map[string]tea.WindowSizeMsg{"large": {Width: 160, Height: 50}, "small": {Width: 80, Height: 24}} {
		t.Run(name, func(t *testing.T) {
			u := newUserWithIcons(t)
			u.send(size)
			u.press("2", "a", "enter", "1", "right", "enter")
			u.requirePage("Instances › pack")
		})
	}
}

func TestFocusLeavesAnInstanceThatIsGone(t *testing.T) {
	u := newUserWith(t, "pack")
	if err := u.core.Library.Remove("pack"); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	if u.app.focus.id != packButton {
		t.Errorf("%v has the focus:\n%s", u.app.focus, u.screen())
	}
}

func TestSmallTerminalAsksForSpace(t *testing.T) {
	u := newUserWith(t, "first")
	u.send(tea.WindowSizeMsg{Width: 40, Height: 10})
	u.requireSees("Make the terminal larger", "48×16", "40×10")
	u.press("2", "a", "enter")
	if u.active() != "" || !u.app.isHome() {
		t.Error("keys worked without a visible interface")
	}
	u.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	u.requireSees("Continue playing")
	u.requireHides("larger")
}
