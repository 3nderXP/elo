package tui

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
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
	place, focus := u.placeOf("mod-01"), u.app.focus
	for range 40 {
		u.send(tea.MouseWheelMsg{X: place.X, Y: place.Y, Button: tea.MouseWheelDown})
	}
	u.requireSees("mod-39")
	if selected, _ := u.app.workshop.selected(); selected.File.Name != "mod-00.jar" || u.app.focus != focus {
		t.Errorf("the wheel selected %q and moved the focus to %v", selected.File.Name, u.app.focus)
	}
}

func TestScrollBarIsDragged(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openLongInstance()
	bar, found := u.find(spot{id: widget.ScrollBar})
	if !found {
		t.Fatalf("there is no bar:\n%s", u.screen())
	}
	u.clickAt(bar)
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
	open, _ := u.find(spot{id: openButton})
	u.app.Update(tea.MouseMotionMsg{X: open.X, Y: open.Y})
	if !u.app.isStale {
		t.Error("the button did not light up")
	}
}

func TestOpenChoicesFollowTheMouse(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("2", "s")
	row, _ := u.find(spot{menuRow, 3})
	u.send(tea.MouseMotionMsg{X: row.X, Y: row.Y})
	if u.app.focus != (spot{menuRow, 3}) {
		t.Errorf("%v has the focus", u.app.focus)
	}
	u.clickAt(row)
	if u.app.menu != nil || u.app.instances.order.chosen != 3 {
		t.Errorf("chose %d", u.app.instances.order.chosen)
	}
}

func TestClickOutsideClosesTheMenu(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("2", "s")
	u.send(tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
	if u.app.menu != nil {
		t.Error("the menu is still open")
	}
	u.requirePage("Instances")
}
