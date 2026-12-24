package tui

import (
	"image"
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
	for range 9 {
		visited = append(visited, u.focus())
		u.press("tab")
	}
	if visited[0] != visited[7] {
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
	if u.app.home.row != 1 {
		t.Errorf("focus on row %d", u.app.home.row)
	}
	u.press("shift+tab", "shift+tab")
	if u.app.home.row != len(u.app.home.rows)-1 {
		t.Errorf("focus on row %d", u.app.home.row)
	}
}

func TestTipsExplainTheFocus(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("i")
	u.requireSees("Each instance keeps its own mods")
	u.press("enter", "enter", "i")
	u.requireSees("The game starts to use the folders")
	u.press("esc", "o", "down", "i")
	u.requireSees("Opens the search with only what is compatible")
	u.press("esc", "tab", "i")
	u.requireSees("Managed: installed by Elo")
}

func TestTipsWorkWithTheMouse(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	place := u.placeOf("Remove unused addons")
	for x := place.X; x < 60; x++ {
		target, hit := u.app.desktop.Find(u.app.look.palette(), "row:tip", image.Pt(x, place.Y))
		if hit && target.Index == 4 {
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
	u.requireSees("The program that makes mods work.")
	u.press("shift+tab")
	u.requireSees("The same version that you choose in your launcher")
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
