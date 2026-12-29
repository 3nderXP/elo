package tui

import (
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// focus tells the page and its area, which is -1 in the sidebar.
func (u *user) focus() [2]any {
	area := 0
	if page, isDivided := u.app.panels[u.page()].(divided); isDivided {
		area, _ = page.areas()
	}
	if u.app.sidebar.focused {
		area = -1
	}
	return [2]any{u.page(), area}
}

func TestShiftTabUndoesTab(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	var visited [][2]any
	for range 11 {
		visited = append(visited, u.focus())
		u.press("tab")
	}
	if visited[0] != visited[5] || visited[3] != [2]any{browserPage, -1} {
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

func TestMenuTellsWhatIsInside(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 40}, {Width: 80, Height: 24}} {
		u := newUserWith(t)
		u.send(size)
		u.requireSees("Each one has its own mods and worlds")
		u.press("down")
		u.requireSees("Find mods, shaders, and modpacks")
		u.press("up", "up")
		u.requireSees("Each one has its own")
	}
}

func TestTipsExplainTheFocus(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("enter", "tab", "i")
	u.requireSees("opens your launcher")
	u.press("esc", "down", "i")
	u.requireSees("Minecraft starts to use the mods")
	u.press("esc", "o", "tab", "i")
	u.requireSees("Installed: Elo knows the version")
}

func TestObviousThingsHaveNoTip(t *testing.T) {
	appearance := func(u *user) { u.press("down", "down", "enter"); u.requireSees("Appearance", "Theme") }
	search := func(u *user) { u.press("down", "enter", "tab"); u.requireSees("Install in") }
	addAddons := func(u *user) { u.openInstance(); u.moveTo("Add addons") }
	for name, reach := range map[string]func(*user){
		"menu": func(*user) {}, "appearance": appearance, "search": search, "add addons": addAddons,
	} {
		t.Run(name, func(t *testing.T) {
			u := newUserWith(t, "pack")
			reach(u)
			if strings.Contains(u.screen(), "i explain") || strings.Contains(u.screen(), "  i    -    +    x  ") {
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
	place := u.placeOf("Duplicate")
	for x := place.X; x < 60; x++ {
		target, hit := u.app.desktop.Find(u.app.look.palette(), "row:tip", image.Pt(x, place.Y))
		if hit && target.Index == 6 {
			u.send(tea.MouseClickMsg{X: x, Y: place.Y, Button: tea.MouseLeft})
			break
		}
	}
	u.requireSees("Makes another instance with everything")
	u.press("esc")
	u.clickOn("  i    -    +    x  ")
	u.requireSees("Makes another instance with everything")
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
