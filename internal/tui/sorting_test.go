package tui

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/settings"
)

func (u *user) requireInstances(names ...string) {
	u.Helper()
	var shown []string
	for _, listed := range u.app.instances.instances {
		shown = append(shown, string(listed.Name))
	}
	if !slices.Equal(shown, names) {
		u.Fatalf("shows %q, want %q", shown, names)
	}
}

func TestInstancesAreSorted(t *testing.T) {
	u := newUserWith(t, "aaa", "bbb", "ccc")
	u.addMod("bbb")
	u.press("2")
	u.requireSees("Name: A to Z", "↕ Name")
	u.requireInstances("aaa", "bbb", "ccc")

	u.press("s")
	u.requireSees("Use: latest first", "Creation: oldest first", "Mods: most first")
	u.press("down", "enter")
	u.requireSees("Name: Z to A")
	u.requireInstances("ccc", "bbb", "aaa")

	u.change(sortButton, 0, "Mods: most first")
	u.requireInstances("bbb", "aaa", "ccc")
	if saved := settings.PreferencesIn(u.core.Home).InstanceOrder; saved != "mods" {
		t.Errorf("saved %q", saved)
	}
}

func TestTheLastInstanceUsedComesFirst(t *testing.T) {
	u := newUserWith(t, "aaa", "bbb")
	activation, err := u.core.Links.PlanActivation("bbb", "backup")
	if err := errorsOf(err, activation.Apply()); err != nil {
		t.Fatal(err)
	}
	u.press("2")
	u.change(sortButton, 0, "Use: latest first")
	u.requireSees("↕ Use")
	u.requireInstances("bbb", "aaa")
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
	tests := map[string][]string{
		"Name: Z to A":        {"small.jar", "pack.zip", "large.jar"},
		"Size: largest first": {"large.jar", "pack.zip", "small.jar"},
		"Date: newest first":  {"pack.zip", "large.jar", "small.jar"},
		"Kind: shaders first": {"pack.zip", "large.jar", "small.jar"},
		"Name: A to Z":        {"large.jar", "pack.zip", "small.jar"},
	}
	for label, want := range tests {
		u.press("s")
		u.pick(label)
		var shown []string
		for _, installed := range u.app.workshop.opened.addons {
			shown = append(shown, installed.Name)
		}
		if !slices.Equal(shown, want) {
			t.Errorf("%s shows %q, want %q", label, shown, want)
		}
	}
}

func TestResultsAreSortedByTheProvider(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("3")
	u.requireSees("↕ Best match")
	u.change(sortButton, 0, "Most downloads")
	u.requireSees("↕ Most downloads")
	if last := u.shop.searches[len(u.shop.searches)-1]; last.Order != addon.ByDownloads {
		t.Errorf("asked for %+v", last)
	}
}
