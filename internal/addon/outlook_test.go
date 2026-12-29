package addon_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
)

// treeOf writes a dash for each level.
func treeOf(companions []addon.Companion, depth int) []string {
	var branches []string
	for _, one := range companions {
		branches = append(branches, strings.Repeat("-", depth)+one.Project.Name)
		branches = append(branches, treeOf(one.Needs, depth+1)...)
	}
	return branches
}

func TestOutlookHasWhatAnAddonNeeds(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "library", "library.jar", project("base"), project("api"))
	w.catalog.publish(addon.Mod, "base", "base.jar", project("sodium"))
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("library"), addon.Dependency{ReleaseID: "api-1"}, project("deleted"))
	outlook, err := w.manager.Foresee(t.Context(), addon.Order{Instance: pack, Addon: "sodium"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := treeOf(outlook.Needs, 0), []string{"LIBRARY", "-BASE", "API"}; !slices.Equal(got, want) {
		t.Errorf("the tree is %q, want %q", got, want)
	}
	w.requireStates()
}

func TestOutlookKeepsWhatItFoundBeforeAProblem(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
	w.catalog.deleted = "api"
	outlook, err := w.manager.Foresee(t.Context(), addon.Order{Instance: pack, Addon: "sodium"})
	if _, isMissing := errors.AsType[addon.ProjectNotFoundError](err); !isMissing {
		t.Errorf("the problem is %v", err)
	}
	if got := treeOf(outlook.Needs, 0); !slices.Equal(got, []string{"API"}) {
		t.Errorf("the tree is %q", got)
	}
}

func TestOutlookOfAModpackHasItsAddonsByName(t *testing.T) {
	w := newWorld(t)
	for _, id := range []string{"zoomify", "api", "sodium"} {
		w.catalog.publish(addon.Mod, id, id+".jar")
	}
	w.catalog.publish(addon.Modpack, "optimized", "optimized.mrpack")
	w.catalog.releases[3].Embedded = []addon.Dependency{project("zoomify"), project("sodium"), project("api")}
	outlook, err := w.manager.Foresee(t.Context(), addon.Order{Addon: "optimized"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := treeOf(outlook.Includes, 0), []string{"API", "SODIUM", "ZOOMIFY"}; !slices.Equal(got, want) {
		t.Errorf("the modpack has %q, want %q", got, want)
	}
}
