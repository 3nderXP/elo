package tui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
)

// newSearch has a mod that needs sodium, which needs api.
func newSearch(t *testing.T) *user {
	t.Helper()
	u := newUserWith(t, "pack")
	u.shop.publish(addon.Mod, "extra", "extra.jar", "sodium")
	u.send(tea.WindowSizeMsg{Width: 190, Height: 50})
	return u
}

func (u *user) chooseResult(name string) {
	u.Helper()
	for at, result := range u.app.search.results {
		if result.Name == name {
			u.choose(resultRow, at)
			return
		}
	}
	u.Fatalf("the search did not find %q:\n%s", name, u.screen())
}

func TestSearchShowsWhatAnAddonNeeds(t *testing.T) {
	u := newSearch(t)
	u.install("pack", "api")
	u.openSearch()
	u.chooseResult("EXTRA")
	u.requireTree("Needs", "-SODIUM", "--✓ API")
	u.chooseResult("API")
	u.requireSees("Connections", "Does not need others.")
}

func TestBranchOfAResultIsSearched(t *testing.T) {
	u := newSearch(t)
	u.openSearch()
	u.chooseResult("EXTRA")
	u.press("right")
	if u.app.focus != (spot{relationRow, 1}) {
		t.Fatalf("%v has the focus, want the first branch", u.app.focus)
	}
	u.press("i")
	u.requireReads("Connections", "these come along when you install this addon")
	u.press("esc", "enter")
	if last := u.shop.searches[len(u.shop.searches)-1]; last.Text != "SODIUM" || last.Type != addon.Mod {
		t.Errorf("searched for %+v", last)
	}
}

func TestSearchShowsWhatIsInAModpack(t *testing.T) {
	u := newSearch(t)
	u.shop.publishPack(t, "a.jar")
	release := u.shop.releases["adventure"]
	release.Embedded = []addon.Dependency{{ProjectID: "sodium"}, {ProjectID: "api"}}
	u.shop.releases["adventure"] = release
	u.press("3")
	u.choose(kindTab, modpackTab)
	u.requireTree("Comes with 2 addons", "-API", "-SODIUM")
}

func TestModpackThatDoesNotTellWhatItHas(t *testing.T) {
	u := newSearch(t)
	u.shop.publishPack(t, "a.jar")
	u.press("3")
	u.choose(kindTab, modpackTab)
	u.requireSees("The provider does not show what is inside.")
}

func TestProblemInTheTreeIsToldAndTriedAgain(t *testing.T) {
	u := newSearch(t)
	u.openSearch()
	u.app.search.prospects = newProspects()
	u.shop.problem = errors.New("the shop is closed")
	u.chooseResult("SODIUM")
	u.requireSees("the shop is closed")
	u.shop.problem = nil
	u.chooseResult("EXTRA")
	u.chooseResult("SODIUM")
	u.requireTree("Needs", "-API")
}
