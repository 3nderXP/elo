package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/recommended"
)

// recommend is for the next search, because the core has the list from the start.
func (u *user) recommend(keys ...addon.Key) {
	u.app.search.run.core.Recommended = recommended.List(keys)
}

func (u *user) results() []string {
	var names []string
	for _, result := range u.app.search.results {
		names = append(names, result.ID)
	}
	return names
}

func TestRecommendedAddonsComeFirst(t *testing.T) {
	u := newUserWith(t, "pack")
	u.recommend("modrinth:sodium", "modrinth:bliss", "ftb:1")
	u.press("3")
	u.requireSees("★ Recommended")
	if got := u.results(); !slices.Equal(got, []string{"sodium", "api"}) {
		t.Errorf("found %q", got)
	}
	u.choose(resultRow, 0)
	u.requireSees("★ Recommended by Elo")
	u.press("i")
	u.requireReads("Nobody pays to be recommended.")
	u.press("esc")
	u.choose(resultRow, 1)
	u.requireHides("★ Recommended by Elo")
}

func TestRecommendedAddonsAreForTheChosenInstance(t *testing.T) {
	u := newUserWith(t, "pack")
	u.recommend("modrinth:sodium")
	u.openSearch()
	at := slices.IndexFunc(u.shop.searches, func(asked addon.Query) bool { return len(asked.Only) > 0 })
	if at < 0 {
		t.Fatalf("nobody asked for them: %+v", u.shop.searches)
	}
	if asked := u.shop.searches[at]; !slices.Equal(asked.Only, []string{"sodium"}) || asked.Needs.MinecraftVersion != "1.21.1" || asked.Needs.Loader != "fabric" {
		t.Errorf("asked for %+v", asked)
	}
}

// Who looks for something gets the answer of the provider, where the mark still helps.
func TestRecommendedAddonsStayInTheirPlaceInASearch(t *testing.T) {
	u := newUserWith(t, "pack")
	u.shop.publish(addon.Mod, "a-sodium", "a-sodium.jar")
	u.recommend("modrinth:a-sodium")
	u.press("3")
	u.shop.searches = nil
	u.write("sodium")
	u.press("enter")
	u.requireSees("★ Recommended")
	if got := u.results(); !slices.Equal(got, []string{"sodium", "a-sodium"}) {
		t.Errorf("found %q", got)
	}
	if len(u.shop.searches) != 1 {
		t.Errorf("asked %+v", u.shop.searches)
	}
}

func TestEveryPageArrivesAfterTheRecommendedAddons(t *testing.T) {
	u := newUserWith(t, "pack")
	for i := range 2 * resultsByPage {
		u.shop.publish(addon.Mod, fmt.Sprintf("mod-%02d", i), fmt.Sprintf("mod-%02d.jar", i))
	}
	u.recommend("modrinth:mod-30")
	u.press("3")
	u.choose(resultRow, 0)
	for range len(u.shop.projects) {
		u.press("down")
	}
	got := u.results()
	if len(got) != 2*resultsByPage+2 || got[0] != "mod-30" {
		t.Errorf("found %d: %q", len(got), got)
	}
	slices.Sort(got)
	if unique := slices.Compact(got); len(unique) != 2*resultsByPage+2 {
		t.Errorf("something is there twice: %q", strings.Join(got, " "))
	}
}

// A modpack makes an instance of its own, so the chosen one does not hide it.
func TestRecommendedModpackIsForAnyInstance(t *testing.T) {
	u := newUserWith(t, "pack")
	u.shop.publishPack(t, "a.jar")
	release := u.shop.releases["adventure"]
	release.Embedded = []addon.Dependency{{ProjectID: "sodium"}}
	u.shop.releases["adventure"] = release
	u.shop.isOutdated = true
	u.recommend("modrinth:adventure")
	u.openSearch()
	u.shop.searches = nil
	u.choose(kindTab, modpackTab)
	for _, asked := range u.shop.searches {
		if isRecommendation := len(asked.Only) > 0; isRecommendation != (asked.Needs == (addon.Needs{})) {
			t.Errorf("asked for %+v", asked)
		}
	}
	u.requireSees("★ Recommended", "Comes with 1 addon")
}
