package tui

import (
	"image"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/motion"
)

// newWideUser has the hotbar with its names.
func newWideUser(t *testing.T) *user {
	t.Helper()
	u := newUserWith(t, "pack")
	u.send(tea.WindowSizeMsg{Width: 136, Height: 36})
	return u
}

func (u *user) pointAt(x, y int) { u.app.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseNone}) }

// wait is the time that the last movement of the mouse asked for.
func (u *user) wait() { u.app.Update(dwell{u.app.dock.turn}) }

func TestHotbarLeavesTheSpaceToAWindow(t *testing.T) {
	u := newWideUser(t)
	if !u.app.dock.isUp {
		t.Error("the first screen has no hotbar")
	}
	u.press("2")
	if u.app.dock.isUp || u.app.hotbarArea().Dy() != strip {
		t.Errorf("the hotbar takes %d rows from the window", u.app.hotbarArea().Dy())
	}
	if window := u.app.windowArea(); window.Overlaps(u.app.hotbarArea()) {
		t.Errorf("the window at %v has what is left of the hotbar", window)
	}
	u.press("esc")
	if !u.app.dock.isUp {
		t.Error("the hotbar did not come back")
	}
}

func TestHotbarComesOnlyForWhoStays(t *testing.T) {
	const middle, last, above = 68, 35, 20
	u := newWideUser(t)
	u.press("2")

	u.pointAt(middle, last)
	passing := dwell{u.app.dock.turn}
	u.pointAt(middle, above)
	u.app.Update(passing)
	if u.app.dock.isUp {
		t.Error("the hotbar came for a mouse that only passed by")
	}

	u.pointAt(middle, last)
	u.wait()
	if !u.app.dock.isUp {
		t.Fatal("the hotbar did not come")
	}
	u.pointAt(middle, last-3)
	u.wait()
	if !u.app.dock.isUp {
		t.Error("the hotbar left while the mouse was on it")
	}
	u.pointAt(middle, above)
	u.wait()
	if u.app.dock.isUp {
		t.Error("the hotbar stayed over the window")
	}
}

func TestHotbarLeavesAfterAChoice(t *testing.T) {
	u := newWideUser(t)
	u.press("2")
	slot := u.app.slotArea(settingsSection)
	u.pointAt(slot.Min.X+4, 35)
	u.wait()
	u.clickAt(slot.Min.Add(image.Pt(4, 3)))
	u.requirePage("Settings")
	if u.app.dock.isUp {
		t.Error("the hotbar covers what was opened")
	}
	u.wait()
	if u.app.dock.isUp {
		t.Error("the hotbar came back without another movement")
	}
}

func TestArrowsBringTheHotbar(t *testing.T) {
	u := newWideUser(t)
	u.press("2", "o", "down", "down", "down")
	if u.app.focus.id != slotTarget || !u.app.dock.isUp {
		t.Fatalf("at %v, with the hotbar up: %t", u.app.focus, u.app.dock.isUp)
	}
	u.press("up")
	if u.app.focus.id == slotTarget || u.app.dock.isUp {
		t.Errorf("at %v, with the hotbar up: %t", u.app.focus, u.app.dock.isUp)
	}
}

func TestNamesOfTheHotbarAreASettingWithAKey(t *testing.T) {
	u := newWideUser(t)
	names := func() bool { return strings.Contains(u.app.hotbar().draw(u.app.brush()).Text, "Instances") }
	before := names()
	u.press("h")
	if names() == before || settings.PreferencesIn(u.core.Home).HotbarNames == before {
		t.Error("the key did not change the names, or did not save the choice")
	}
}

func TestOrbsFallInTheHotbar(t *testing.T) {
	u := newWideUser(t)
	u.press("3")
	u.app.preferences.Animated = true
	u.app.celebrate()
	if len(u.app.orbs) == 0 {
		t.Fatal("nothing flies")
	}
	steps := 0
	for ; len(u.app.orbs) > 0 && steps < 1000; steps++ {
		u.app.advance(frame{time.Now().Add(-motion.Frame)})
	}
	if spent := time.Duration(steps) * motion.Frame; spent > 2*time.Second {
		t.Errorf("they flew for %v", spent)
	}
}

func TestWindBlowsInTheLandscapeOfTheSettings(t *testing.T) {
	u := newWideUser(t)
	u.press("4")
	before := u.app.draw()
	u.app.feelBreeze()
	if u.app.draw() == before {
		t.Error("the landscape stands still")
	}
}
