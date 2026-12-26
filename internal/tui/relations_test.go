package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
)

// newChain has a mod that needs another one, which needs a third.
func newChain(t *testing.T) *user {
	t.Helper()
	u := newUserWith(t, "pack")
	u.shop.publish(addon.Mod, "extra", "extra.jar", "sodium")
	u.install("pack", "extra")
	u.send(tea.WindowSizeMsg{Width: 190, Height: 50})
	u.openInstance()
	return u
}

func TestTreeShowsWhatAnAddonNeedsAndItsUsers(t *testing.T) {
	u := newChain(t)
	u.press("tab", "down")
	u.requireSees("─ EXTRA ─", "You installed it.")
	u.requireOrder("└─ Needs", "   └─ SODIUM", "      └─ API")
	u.press("down")
	u.requireSees("─ SODIUM ─", "It came with another addon.")
	u.requireOrder("├─ Needs", "│  └─ API", "└─ Used by 1", "   └─ EXTRA")
}

func TestTreeLeadsToTheOtherAddons(t *testing.T) {
	u := newChain(t)
	u.press("tab", "down", "tab")
	u.requireSees("▸ EXTRA ─", "▸ SODIUM")
	u.press("i")
	u.requireSees("Connections", "without these, the addon does not work")
	u.press("esc", "down")
	u.requireSees("▸ API")
	u.press("enter")
	u.requireSees("─ API ─", "└─ Used by 1")
	u.clickOn("└─ SODIUM")
	u.requireSees("─ SODIUM ─", "├─ Needs")
	u.press("tab", "tab", "tab", "tab")
	if focused, _ := u.app.opening.areas(); focused != addonsArea {
		t.Errorf("the focus is on area %d after a turn", focused)
	}
}

func TestAddonWithoutRelationsHasNoTree(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	u.send(tea.WindowSizeMsg{Width: 190, Height: 50})
	u.openInstance()
	u.requireHides("─ Needs")
	if _, areas := u.app.opening.areas(); areas != relationsArea {
		t.Errorf("the tree takes the focus: %d areas", areas)
	}
}
