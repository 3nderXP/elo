package tui

import (
	"testing"

	"github.com/3nderXP/elo/internal/tui/widget"
)

func TestShiftTabUndoesTab(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	visited := []spot{u.app.focus}
	for {
		u.press("tab")
		if u.app.focus == visited[0] {
			break
		}
		visited = append(visited, u.app.focus)
		if len(visited) > 40 {
			t.Fatalf("tab does not go around: %v", visited)
		}
	}
	for i := len(visited) - 1; i >= 0; i-- {
		u.press("shift+tab")
		if u.app.focus != visited[i] {
			t.Fatalf("step %d: focus on %v, want %v", i, u.app.focus, visited[i])
		}
	}
}

func TestTipsExplainTheFocus(t *testing.T) {
	u := newUserWith(t, "pack")
	explains := func(id, sentence string) {
		t.Helper()
		u.app.focusOn(spot{id: id})
		u.requireSees("i explains")
		u.press("i")
		u.requireReads(sentence)
		u.press("esc")
	}
	explains(playButton, "opens your launcher")
	u.press("2")
	explains(activateButton, "Minecraft starts to use the mods")
	u.addByHand("pack", "mods/mine.jar")
	u.press("o")
	explains(addonRow, "Installed: Elo knows the version")
}

func TestObviousThingsHaveNoTip(t *testing.T) {
	screens := map[string]struct {
		keys  []string
		focus spot
	}{
		"first screen": {focus: spot{id: openButton}}, "appearance": {[]string{"4"}, spot{id: optionRow}}, "add addons": {[]string{"2", "o"}, spot{id: addButton}},
	}
	for name, screen := range screens {
		t.Run(name, func(t *testing.T) {
			u := newUserWith(t, "pack")
			u.press(screen.keys...)
			u.app.focusOn(screen.focus)
			u.requireHides("i explains")
			if u.offers(widget.TipButton) {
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
	u.app.focusOn(spot{id: activateButton})
	u.use(widget.TipButton)
	u.requireReads("Minecraft starts to use the mods")
}

func TestFormExplainsTheFocusedField(t *testing.T) {
	u := newUserWith(t)
	u.use(createButton)
	u.press("tab", "tab")
	u.requireReads("What makes mods work.")
	u.press("shift+tab")
	u.requireReads("The same one that you choose in your launcher")
}

func TestLettersAreTypedInsteadOfExplained(t *testing.T) {
	u := newUserWith(t)
	u.press("3")
	u.write("iris")
	u.requireSees("iris")
	if u.app.overlay != nil {
		t.Error("typing opened a tip")
	}
}
