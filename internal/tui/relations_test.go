package tui

import (
	"slices"
	"strings"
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

// tree has the branches of the chosen addon, with a dash for each level.
func (u *user) tree() []string {
	u.app.draw()
	shown := u.app.list(relationRow).tree
	if shown == nil {
		return nil
	}
	var branches []string
	for _, branch := range shown.Branches {
		branches = append(branches, strings.Repeat("-", branch.Depth)+branch.Title)
	}
	return branches
}

func (u *user) requireTree(want ...string) {
	u.Helper()
	if got := u.tree(); !slices.Equal(got, want) {
		u.Errorf("the tree has %q, want %q:\n%s", got, want, u.screen())
	}
}

func (u *user) chooseAddon(name string) {
	u.Helper()
	at := slices.IndexFunc(u.app.workshop.opened.addons, func(one addon.Installed) bool { return one.Name == name })
	u.choose(addonRow, at)
}

func (u *user) requireChosen(name string) {
	u.Helper()
	if chosen, _ := u.app.workshop.selected(); chosen.Name != name {
		u.Fatalf("%q is chosen, want %q", chosen.Name, name)
	}
}

func TestTreeShowsWhatAnAddonNeedsAndItsUsers(t *testing.T) {
	u := newChain(t)
	u.chooseAddon("EXTRA")
	u.requireSees("You installed it.")
	u.requireTree("Needs", "-SODIUM", "--API")
	u.chooseAddon("SODIUM")
	u.requireSees("Used by EXTRA")
	u.requireTree("Needs", "-API", "Used by 1", "-EXTRA")
}

func TestTreeLeadsToTheOtherAddons(t *testing.T) {
	u := newChain(t)
	u.chooseAddon("EXTRA")
	u.press("right")
	if u.app.focus != (spot{relationRow, 1}) {
		t.Fatalf("%v has the focus, want the first branch", u.app.focus)
	}
	u.press("i")
	u.requireReads("Connections", "without these, the addon does not work")
	u.press("esc", "down", "enter")
	u.requireChosen("API")
	u.requireTree("Used by 1", "-SODIUM")
	u.useAt(relationRow, 1)
	u.requireChosen("SODIUM")
	if u.app.focus.id != addonRow {
		t.Errorf("%v has the focus, want the list", u.app.focus)
	}
}

func TestAddonWithoutRelationsHasNoTree(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	u.send(tea.WindowSizeMsg{Width: 190, Height: 50})
	u.openInstance()
	u.requireHides("Needs")
	if u.offers(relationRow) {
		t.Error("the tree takes the focus")
	}
}
