package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/settings"
)

// requireOrder checks that the texts appear in this order, from the top to the bottom.
func (u *user) requireOrder(texts ...string) {
	u.Helper()
	screen, last := u.screen(), -1
	for _, text := range texts {
		at := strings.Index(screen, text)
		if at <= last {
			u.Fatalf("%v is not the order in:\n%s", texts, screen)
		}
		last = at
	}
}

func TestInstancesAreSorted(t *testing.T) {
	u := newUserWith(t, "aaa", "bbb", "ccc")
	u.addMod("bbb")
	u.press("enter")
	u.requireSees("↕ Name: A to Z")
	u.requireOrder("aaa", "bbb", "ccc")

	u.press("s")
	u.requireSees("Sort by", "Use: latest first", "Creation: oldest first", "Mods: most first")
	u.press("down", "enter")
	u.requireSees("↕ Name: Z to A")
	u.requireOrder("ccc", "bbb", "aaa")

	u.clickOn("↕ Name: Z to A")
	u.clickOn("Mods: most first")
	u.requireOrder("bbb", "aaa", "ccc")
	if saved := settings.PreferencesIn(u.core.Home).InstanceOrder; saved != "mods" {
		t.Errorf("saved %q", saved)
	}
}

func TestTheLastInstanceUsedComesFirst(t *testing.T) {
	u := newUserWith(t, "aaa", "bbb")
	activation, err := u.core.Links.PlanActivation("bbb", "backup")
	if err != nil {
		t.Fatal(err)
	}
	if err := activation.Apply(); err != nil {
		t.Fatal(err)
	}
	u.press("enter")
	u.press("s", "down", "down", "enter")
	u.requireSees("↕ Use ─")
	u.requireOrder("● bbb", "aaa")
}

func TestAddonsAreSorted(t *testing.T) {
	u := newUserWith(t, "first")
	moment := time.Now()
	for i, file := range []string{"mods/small.jar", "mods/large.jar", "shaderpacks/pack.zip"} {
		content := strings.Repeat("x", []int{10, 4000, 200}[i])
		if err := os.WriteFile(u.path("first", file), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(u.path("first", file), moment, moment.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	u.openInstance()
	u.requireSees("↕ Name: A to Z")
	tests := map[string][]string{
		"Name: Z to A":        {"small.jar", "pack.zip", "large.jar"},
		"Size: largest first": {"large.jar", "pack.zip", "small.jar"},
		"Date: newest first":  {"pack.zip", "large.jar", "small.jar"},
		"Kind: shaders first": {"pack.zip", "large.jar", "small.jar"},
		"Name: A to Z":        {"large.jar", "pack.zip", "small.jar"},
	}
	for label, want := range tests {
		u.press("s")
		u.clickOn(label)
		u.requireSees("↕ " + label)
		u.requireOrder(want...)
	}
}

func TestResultsAreSortedByTheProvider(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("down", "enter")
	u.requireSees("↕ Best match")
	u.clickOn("↕ Best match")
	u.clickOn("Most downloads")
	u.requireSees("↕ Most downloads")
	if last := u.shop.searches[len(u.shop.searches)-1]; last.Order != addon.ByDownloads {
		t.Errorf("asked for %+v", last)
	}
}
