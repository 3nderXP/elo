package tui

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// openLongInstance opens an instance whose addons do not fit in the window.
func (u *user) openLongInstance() {
	u.Helper()
	for i := range 40 {
		u.addByHand("pack", fmt.Sprintf("mods/mod-%02d.jar", i))
	}
	u.openInstance()
}

func TestWheelMovesTheRowsUnderTheMouse(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openLongInstance()
	place, focus := u.placeOf("mod-01"), u.focus()
	for range 40 {
		u.send(tea.MouseWheelMsg{X: place.X, Y: place.Y, Button: tea.MouseWheelDown})
	}
	u.requireSees("mod-39")
	if selected, _ := u.app.opening.selected(); selected.File.Name != "mod-00.jar" || u.focus() != focus {
		t.Errorf("the wheel selected %q and moved the focus to %v", selected.File.Name, u.focus())
	}
}

func TestScrollBarIsDragged(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openLongInstance()
	bar := u.placeOf("█")
	u.send(tea.MouseClickMsg{X: bar.X, Y: bar.Y, Button: tea.MouseLeft})
	u.send(tea.MouseMotionMsg{X: bar.X, Y: 31, Button: tea.MouseLeft})
	u.requireSees("mod-39")
	u.send(tea.MouseReleaseMsg{})
	u.send(tea.MouseMotionMsg{X: bar.X, Y: 0})
	u.requireSees("mod-39")
}

func TestMouseMovementOnlyDrawsWhatChanges(t *testing.T) {
	u := newUserWith(t, "pack")
	u.app.View()
	u.send(tea.MouseMotionMsg{X: 0, Y: 0})
	if u.app.isStale {
		t.Error("the sky was drawn again")
	}
	button := u.placeOf("Addons")
	u.send(tea.MouseMotionMsg{X: button.X, Y: button.Y})
	if !u.app.isStale {
		t.Error("the button did not light up")
	}
}
