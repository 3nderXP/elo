package addon_test

import (
	"os"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
)

func (w *world) adopt(path string) {
	w.t.Helper()
	file, err := addon.ParseFile(path)
	if err != nil {
		w.t.Fatal(err)
	}
	adoption, err := w.manager.PlanAdoption(w.t.Context(), pack, file)
	if err == nil {
		err = adoption.Apply()
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) cleanUp() {
	w.t.Helper()
	cleanup, err := w.manager.PlanCleanup(pack)
	if err == nil {
		_, err = cleanup.Apply()
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) publishSodium() {
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
}

func TestAdoptedFileNeverBecomesAnOrphan(t *testing.T) {
	w := newWorld(t)
	w.publishSodium()
	w.write("mods/api.jar", "api.jar")
	w.adopt("mods/api.jar")
	w.install("sodium")
	w.remove("sodium")
	w.cleanUp()
	w.requireStates("API managed")
}

func TestAnotherProjectWithTheSameFileIsACollision(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "copy", "same.jar")
	w.catalog.publish(addon.Mod, "sodium", "same.jar")
	w.install("copy")
	requireError[addon.CollisionError](t, w.plan("sodium").Apply(t.Context(), ignoreProgress))
	w.requireStates("COPY managed")
}

func TestCleanupKeepsWhatAKeptOrphanNeeds(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "core", "core.jar")
	w.catalog.publish(addon.Mod, "api", "api.jar", project("core"))
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
	w.install("sodium")
	w.write("mods/api.jar", "changed by the user")
	w.remove("sodium")
	w.cleanUp()
	w.requireStates("API modified", "CORE managed")
}

func TestRemovalAsksAgainWhenTheDependentsChange(t *testing.T) {
	w := newWorld(t)
	w.publishSodium()
	w.install("api")
	removal, err := w.manager.PlanRemoval(pack, "", "api")
	if err != nil {
		t.Fatal(err)
	}
	w.install("sodium")
	requireError[addon.ChangedError](t, removal.Apply())
	w.requireStates("API managed", "SODIUM managed")
}

func TestRemovalAsksAgainWhenAFileBecomesManaged(t *testing.T) {
	w := newWorld(t)
	w.publishSodium()
	w.write("mods/api.jar", "api.jar")
	removal, err := w.manager.PlanFileRemoval(pack, addon.File{Type: addon.Mod, Name: "api.jar"})
	if err != nil {
		t.Fatal(err)
	}
	w.adopt("mods/api.jar")
	requireError[addon.ChangedError](t, removal.Apply())
	w.requireStates("API managed")
}

func TestOldPlanDoesNotUndoANewerChoice(t *testing.T) {
	w := newWorld(t)
	w.publishSodium()
	w.catalog.publish(addon.Mod, "lithium", "lithium.jar", project("api"))
	w.install("sodium")
	old := w.plan("lithium")
	w.install("api")
	if err := old.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}
	w.remove("lithium")
	w.remove("sodium")
	w.cleanUp()
	w.requireStates("API managed")
}

func TestInstallBringsBackAMissingDependency(t *testing.T) {
	w := newWorld(t)
	w.publishSodium()
	w.install("sodium")
	w.remove("api")
	w.requireStates("SODIUM managed")
	w.install("sodium")
	w.requireStates("SODIUM managed", "API managed")
	if err := os.Remove(w.path("mods/api.jar")); err != nil {
		t.Fatal(err)
	}
	w.install("sodium")
	w.requireStates("SODIUM managed", "API managed")
}

func TestFailureWhilePublishingLeavesNothing(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.ResourcePack, "textures", "textures.zip", project("api"))
	if err := os.Remove(w.path("mods")); err != nil {
		t.Fatal(err)
	}
	planned := w.plan("textures")
	// A file where the folder should be makes the second move fail.
	w.write("mods", "")
	if err := planned.Apply(t.Context(), ignoreProgress); err == nil {
		t.Fatal("the installation should fail")
	}
	if _, err := os.Stat(w.path("resourcepacks/textures.zip")); err == nil {
		t.Error("a file was left behind")
	}
}

func TestFileNamesMustMatchExactly(t *testing.T) {
	w := newWorld(t)
	w.publishSodium()
	w.install("sodium")
	_, err := w.manager.PlanFileRemoval(pack, addon.File{Type: addon.Mod, Name: "API.jar"})
	requireError[addon.NotRegularError](t, err)
}
