package tui

import (
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// focus tells the window and its area.
func (u *user) focus() [2]any {
	area := 0
	if focused, isDivided := u.app.focusedAreas(); isDivided {
		area, _ = focused.areas()
	}
	return [2]any{u.app.desktop.Focused(), area}
}

func TestShiftTabUndoesTab(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.press("down", "enter")
	var visited [][2]any
	for range 11 {
		visited = append(visited, u.focus())
		u.press("tab")
	}
	if visited[0] != visited[9] {
		t.Errorf("tab does not go around: %v", visited)
	}
	for i := len(visited) - 1; i >= 0; i-- {
		u.press("shift+tab")
		if got := u.focus(); got != visited[i] {
			t.Fatalf("step %d: focus on %v, want %v", i, got, visited[i])
		}
	}
}

func TestTabGoesThroughTheMenu(t *testing.T) {
	u := newUserWith(t)
	u.press("tab")
	if u.app.home.focused != browserWindow {
		t.Errorf("focus on %q", u.app.home.focused)
	}
	u.press("shift+tab", "shift+tab")
	if u.app.home.focused != "quit" {
		t.Errorf("focus on %q", u.app.home.focused)
	}
}

func TestTipsExplainTheFocus(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("enter", "tab", "i")
	u.requireSees("Minecraft starts to use the mods")
	u.press("esc", "o", "tab", "i")
	u.requireSees("Managed: installed by Elo")
}

func TestObviousThingsHaveNoTip(t *testing.T) {
	appearance := func(u *user) { u.press("down", "down", "enter"); u.requireSees("Appearance", "Theme") }
	search := func(u *user) { u.press("down", "enter", "tab"); u.requireSees("Install in") }
	addAddons := func(u *user) { u.openInstance(); u.press("down") }
	for name, reach := range map[string]func(*user){
		"menu": func(*user) {}, "appearance": appearance, "search": search, "add addons": addAddons,
	} {
		t.Run(name, func(t *testing.T) {
			u := newUserWith(t, "pack")
			reach(u)
			if strings.Contains(u.screen(), "i explain") || strings.Contains(u.screen(), " i  -  +  x ") {
				t.Errorf("offers a tip:\n%s", u.screen())
			}
			u.press("i")
			if u.app.overlay != nil {
				t.Error("explains what is obvious")
			}
		})
	}
}

func TestTipsWorkWithTheMouse(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	place := u.placeOf("Remove unused addons")
	for x := place.X; x < 60; x++ {
		target, hit := u.app.desktop.Find(u.app.look.palette(), "row:tip", image.Pt(x, place.Y))
		if hit && target.Index == 5 {
			u.send(tea.MouseClickMsg{X: x, Y: place.Y, Button: tea.MouseLeft})
			break
		}
	}
	u.requireSees("Some mods bring others that they need.")
	u.press("esc")
	u.clickOn(" i  -  +  x ")
	u.requireSees("Some mods bring others that they need.")
}

func TestFormExplainsTheFocusedField(t *testing.T) {
	u := newUserWith(t)
	u.press("enter", "n", "tab", "tab")
	u.requireSees("What makes mods work.")
	u.press("shift+tab")
	u.requireSees("The same one that you choose in your launcher")
}

func TestLettersAreTypedInsteadOfExplained(t *testing.T) {
	u := newUserWith(t)
	u.press("down", "enter")
	u.write("iris")
	u.requireSees("iris")
	if u.app.overlay != nil {
		t.Error("typing opened a tip")
	}
}
