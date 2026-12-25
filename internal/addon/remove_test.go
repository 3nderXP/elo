package addon_test

import (
	"os"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
)

func TestRemovalTellsWhoNeedsTheAddon(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
	w.install("sodium")
	removal, err := w.manager.PlanRemoval(pack, "", "api-slug")
	if err != nil {
		t.Fatal(err)
	}
	if len(removal.Dependents) != 1 || removal.Dependents[0].Name != "SODIUM" {
		t.Errorf("dependents are %+v", removal.Dependents)
	}
}

func TestModifiedFileIsRemovedOnlyByItsPath(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.install("sodium")
	w.write("mods/sodium.jar", "changed by the user")
	_, err := w.manager.PlanRemoval(pack, "", "sodium")
	requireError[addon.ModifiedError](t, err)

	removal, err := w.manager.PlanFileRemoval(pack, addon.File{Type: addon.Mod, Name: "sodium.jar"})
	if err != nil {
		t.Fatal(err)
	}
	if err := removal.Apply(); err != nil {
		t.Fatal(err)
	}
	w.requireStates()
}

func TestFileModifiedAfterTheQuestionIsKept(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.install("sodium")
	removal, err := w.manager.PlanRemoval(pack, "", "sodium")
	if err != nil {
		t.Fatal(err)
	}
	w.write("mods/sodium.jar", "changed by the user")
	requireError[addon.ModifiedError](t, removal.Apply())
	w.requireStates("SODIUM modified")
}

func TestMissingAddonLeavesTheRegistry(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.install("sodium")
	if err := os.Remove(w.path("mods/sodium.jar")); err != nil {
		t.Fatal(err)
	}
	w.remove("sodium")
	w.requireStates()
}

func TestCleanupRemovesOnlyWhatNothingNeeds(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "shared", "shared.jar")
	w.catalog.publish(addon.Mod, "deep", "deep.jar", project("own"))
	w.catalog.publish(addon.Mod, "own", "own.jar", project("deep"))
	w.catalog.publish(addon.Mod, "changed", "changed.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("own"), project("shared"), project("changed"))
	w.catalog.publish(addon.Mod, "other", "other.jar", project("shared"))
	w.install("sodium")
	w.install("other")
	w.write("mods/changed.jar", "changed by the user")
	w.write("mods/manual.jar", "from the user")
	w.remove("sodium")

	cleanup, err := w.manager.PlanCleanup(pack)
	if err != nil {
		t.Fatal(err)
	}
	if len(cleanup.Kept) != 1 {
		t.Fatalf("kept %v", cleanup.Kept)
	}
	requireError[addon.ModifiedError](t, cleanup.Kept[0])
	if removed, err := cleanup.Apply(); err != nil || removed != 2 {
		t.Fatalf("removed %d, %v", removed, err)
	}
	w.requireStates("SHARED managed", "CHANGED modified", "OTHER managed", "manual.jar external")
}

func TestUnknownDependenciesAreFoundBeforeACleanup(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
	w.install("sodium")
	w.editRegistry("modrinth:sodium_dependencies=modrinth:api\n", "")
	w.editRegistry("modrinth:sodium_optional=\n", "")

	if err := w.manager.CompleteRecords(t.Context(), pack); err != nil {
		t.Fatal(err)
	}
	cleanup, err := w.manager.PlanCleanup(pack)
	if err != nil || len(cleanup.Orphans) != 0 {
		t.Errorf("orphans are %+v, %v", cleanup.Orphans, err)
	}
}

func (w *world) editRegistry(old, replacement string) {
	w.t.Helper()
	content, err := os.ReadFile(w.path("addons.conf"))
	if err != nil {
		w.t.Fatal(err)
	}
	if !strings.Contains(string(content), old) {
		w.t.Fatalf("%q is not in the registry:\n%s", old, content)
	}
	w.write("addons.conf", strings.Replace(string(content), old, replacement, 1))
}

func TestAdoptedFileBecomesTheRealAddon(t *testing.T) {
	w := newWorld(t)
	w.write("mods/sodium.jar", "sodium.jar")
	file, err := addon.ParseFile("mods/sodium.jar")
	if err != nil {
		t.Fatal(err)
	}
	adoption, err := w.manager.PlanAdoption(t.Context(), pack, file)
	if err != nil {
		t.Fatal(err)
	}
	if err := adoption.Apply(); err != nil {
		t.Fatal(err)
	}
	w.requireStates("sodium.jar managed")

	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	if planned := w.plan("sodium"); planned.Steps[0].Action != addon.Reuse {
		t.Errorf("action is %q", planned.Steps[0].Action)
	}
	w.install("sodium")
	w.requireStates("SODIUM managed")
	requireError[addon.AlreadyManagedError](t, adoption.Apply())
}

func TestOnlyFilesDirectlyInAddonFolders(t *testing.T) {
	for _, path := range []string{"", "mods", "mods/", "mods/..", "mods/a/b.jar", "../mods/a.jar", "/mods/a.jar", "saves/a", "config/a"} {
		_, err := addon.ParseFile(path)
		requireError[addon.InvalidPathError](t, err)
	}
}

func TestEditedRegistryCannotPointOutside(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.install("sodium")
	w.editRegistry("_filename=sodium.jar", "_filename=../instance.conf")
	_, err := w.manager.PlanRemoval(pack, "", "sodium")
	requireError[addon.InvalidRegistryError](t, err)
	w.requireStates("SODIUM missing", "sodium.jar external")
}
