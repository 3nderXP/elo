package addon_test

import (
	"os"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

func fileOf(t *testing.T, path string) addon.File {
	t.Helper()
	file, err := addon.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func (w *world) planOff(paths ...string) addon.Plan {
	w.t.Helper()
	var files []addon.File
	for _, path := range paths {
		files = append(files, fileOf(w.t, path))
	}
	planned, err := w.manager.PlanTurningOff(pack, files...)
	if err != nil {
		w.t.Fatal(err)
	}
	return planned
}

func (w *world) planOn(path string) addon.Plan {
	w.t.Helper()
	planned, err := w.manager.PlanTurningOn(w.t.Context(), pack, fileOf(w.t, path))
	if err != nil {
		w.t.Fatal(err)
	}
	return planned
}

// requireWaiting compares the version that an addon waits for, which is empty for the user.
func (w *world) requireWaiting(name, want string) {
	w.t.Helper()
	list, err := w.manager.List(pack)
	if err != nil {
		w.t.Fatal(err)
	}
	at := slices.IndexFunc(list, func(installed addon.Installed) bool { return installed.Name == name })
	if at < 0 || !list[at].File.IsOff() || string(list[at].OffFor) != want {
		w.t.Errorf("%s in %+v does not wait for %q", name, list, want)
	}
}

func TestTurnedOffAddonStaysInTheInstance(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.install("sodium")
	planned := w.planOff("mods/sodium-1.jar")
	requireSteps(t, planned, "turn off sodium 1")
	w.apply(planned)
	w.requireFiles("sodium-1.jar.disabled")
	w.requireStates("SODIUM managed")
	w.requireWaiting("SODIUM", "")
	if !w.planOff("mods/sodium-1.jar.disabled").IsInPlace() {
		t.Error("it was turned off twice")
	}
	w.undo()
	w.requireFiles("sodium-1.jar")

	w.apply(w.planOff("mods/sodium-1.jar"))
	w.apply(w.planOn("mods/sodium-1.jar.disabled"))
	w.requireFiles("sodium-1.jar")
	w.undo()
	w.requireFiles("sodium-1.jar.disabled")
	w.undo()
	w.requireFiles("sodium-1.jar")
}

func TestPacksAndShadersAreTurnedOffToo(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.ResourcePack, "faithful", "faithful.zip")
	w.install("faithful")
	w.write("options.txt", `resourcePacks:["file/faithful.zip"]`)
	w.write("shaderpacks/sunset.zip", "sunset")
	w.write("shaderpacks/sunset.zip.txt", "BLOOM=true")
	w.apply(w.planOff("resourcepacks/faithful.zip", "shaderpacks/sunset.zip"))
	w.requireFiles("faithful.zip.disabled", "sunset.zip.disabled", "sunset.zip.txt")
	requireFile(t, w.path("options.txt"), `"file/faithful.zip"`)
}

func TestWhatNeedsAnAddonIsTurnedOffWithIt(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("library", "1", depends("api", "*"), project("api"))
	w.release("sodium", "1", depends("library", "*"), project("library"))
	// The provider names something that the file does not need.
	w.release("lithium", "1", depends("minecraft", "*"), project("api"))
	w.install("sodium")
	w.install("lithium")
	w.write("mods/mine.jar", jar(t, "mine", "1", depends("api", "*")))
	planned := w.planOff("mods/api-1.jar")
	requireSteps(t, planned, "turn off api 1", "turn off library 1", "turn off  1", "turn off sodium 1")
	if len(planned.Problems) > 0 || !planned.Steps[0].IsRequested || planned.Steps[1].IsRequested {
		t.Errorf("planned %+v", planned)
	}
	w.apply(planned)
	w.requireFiles("api-1.jar.disabled", "library-1.jar.disabled", "lithium-1.jar", "mine.jar.disabled", "sodium-1.jar.disabled")
	w.undo()
	w.requireFiles("api-1.jar", "library-1.jar", "lithium-1.jar", "mine.jar", "sodium-1.jar")
}

func TestWhatOnlyATurnedOffAddonNeedsIsNotCleaned(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("text", "1", "")
	w.release("sodium", "1", depends("api", "*"), project("api"))
	w.install("sodium")
	w.write("mods/mine.jar", jar(t, "mine", "1", depends("text", "*")))
	w.install("text")
	w.editRegistry("modrinth:text_origin=user", "modrinth:text_origin=dependency")
	w.apply(w.planOff("mods/sodium-1.jar", "mods/mine.jar"))
	if cleanup, err := w.manager.PlanCleanup(pack); err != nil || len(cleanup.Orphans) > 0 {
		t.Errorf("orphans are %+v, %v", cleanup.Orphans, err)
	}
	requireNames(t, w.planRemoval("api").Dependents, "SODIUM")
}

func TestTurningOnBringsWhatIsNeededWithoutInternet(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("other", "1", "")
	w.release("sodium", "1", depends("api", "*"), project("api"))
	w.install("sodium")
	w.install("other")
	w.apply(w.planOff("mods/api-1.jar", "mods/other-1.jar"))
	w.requireFiles("api-1.jar.disabled", "other-1.jar.disabled", "sodium-1.jar.disabled")
	w.catalog.releases = nil
	planned := w.planOn("mods/sodium-1.jar.disabled")
	requireSteps(t, planned, "turn on sodium 1", "turn on api 1")
	w.apply(planned)
	w.requireFiles("api-1.jar", "other-1.jar.disabled", "sodium-1.jar")
}

func TestModifiedFileCanBeTurnedOff(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.install("sodium")
	w.write("mods/sodium-1.jar", "changed by the user")
	w.apply(w.planOff("mods/sodium-1.jar"))
	w.requireStates("SODIUM modified")
	requireFile(t, w.path("mods/sodium-1.jar.disabled"), "changed by the user")
}

func TestTurningOffNeverOverwrites(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.install("sodium")
	planned := w.planOff("mods/sodium-1.jar")
	w.write("mods/sodium-1.jar.disabled", "from the user")
	requireError[addon.ChangedError](t, planned.Apply(t.Context(), ignoreProgress))
	requireError[addon.CollisionError](t, w.planOff("mods/sodium-1.jar").Apply(t.Context(), ignoreProgress))
	requireFile(t, w.path("mods/sodium-1.jar.disabled"), "from the user")
	w.requireStates("SODIUM managed", "sodium-1.jar.disabled external")
}

func TestNameChangedByAnotherLauncherIsAccepted(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.install("sodium")
	if err := os.Rename(w.path("mods/sodium-1.jar"), w.path("mods/sodium-1.jar.disabled")); err != nil {
		t.Fatal(err)
	}
	w.apply(w.planOff("mods/sodium-1.jar"))
	w.requireStates("SODIUM managed")
	w.requireFiles("sodium-1.jar.disabled")
}

func TestVersionChangeTurnsOffAndOnAgain(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.catalog.publishFor(oldVersion, addon.Mod, "old", "old.jar")
	w.catalog.publish(addon.Mod, "needs-old", "needs-old.jar", project("old"))
	w.catalog.publish(addon.Mod, "mine", "mine.jar")
	for _, id := range []string{"sodium", "needs-old", "mine"} {
		w.install(id)
	}
	w.apply(w.planOff("mods/mine.jar"))
	w.requireFates("API update", "MINE off", "NEEDS-OLD blocked", "OLD unavailable", "SODIUM update")
	requireNames(t, w.planMigration().TurnedOff(), "NEEDS-OLD", "OLD")
	w.migrate(false)
	w.requireFiles("api-new.jar", "mine.jar.disabled", "needs-old.jar.disabled", "old.jar.disabled", "sodium-new.jar")
	w.requireWaiting("OLD", newVersion)
	w.requireWaiting("MINE", "")

	w.migrateTo("1.21.3", false)
	w.requireWaiting("OLD", "1.21.3")
	w.requireWaiting("API", "1.21.3")

	w.migrateTo(oldVersion, false)
	w.requireFiles("api.jar", "mine.jar.disabled", "needs-old.jar", "old.jar", "sodium.jar")
	w.undo()
	w.requireFiles("api-new.jar.disabled", "mine.jar.disabled", "needs-old.jar.disabled", "old.jar.disabled", "sodium-new.jar.disabled")
	w.requireWaiting("OLD", "1.21.3")
	w.undo()
	w.undo()
	w.requireVersion(oldVersion)
	w.requireFiles("api.jar", "mine.jar.disabled", "needs-old.jar", "old.jar", "sodium.jar")
}

func (w *world) migrateTo(version string, removeIncompatible bool) {
	w.t.Helper()
	planned, err := w.manager.PlanMigration(w.t.Context(), pack, instance.MinecraftVersion(version))
	if err == nil {
		err = planned.Apply(w.t.Context(), removeIncompatible, ignoreProgress)
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func TestLocalModTellsItsVersion(t *testing.T) {
	w := newWorld(t)
	w.write("mods/strict.jar", jar(t, "strict", "1", depends("minecraft", oldVersion)))
	w.write("mods/loose.jar", jar(t, "loose", "1", depends("minecraft", ">=1.21")))
	w.adopt("mods/strict.jar")
	w.adopt("mods/loose.jar")
	w.requireFates("LOOSE unmanaged", "STRICT unavailable")
	w.migrate(false)
	w.requireFiles("loose.jar", "strict.jar.disabled")
	w.migrateTo(oldVersion, false)
	w.requireFiles("loose.jar", "strict.jar")
}

func TestWaitingAddonComesBackWithAnUpdate(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.catalog.supports["sodium@1"] = oldVersion
	w.release("lithium", "1", "")
	w.install("sodium")
	w.install("lithium")
	w.migrate(false)
	w.apply(w.planOff("mods/lithium-1.jar"))
	w.requireUpdates()
	requireNames(t, w.updates().Off, "LITHIUM")

	planned := w.planOn("mods/sodium-1.jar.disabled")
	requireSteps(t, planned, "turn on sodium 1")
	if !slices.Equal(planned.Unsupported, []string{"SODIUM"}) {
		t.Errorf("unsupported are %q", planned.Unsupported)
	}

	w.release("sodium", "2", "")
	w.release("lithium", "2", "")
	w.catalog.supports["sodium@2"] = newVersion
	w.requireUpdates("sodium 2 safe")
	requireSteps(t, w.planOn("mods/sodium-1.jar.disabled"), "replace sodium 2")
	requireSteps(t, w.plan("sodium").Plan, "replace sodium 2")
	w.apply(w.planUpdate("sodium"))
	w.requireFiles("lithium-1.jar.disabled", "sodium-2.jar")
	w.undo()
	w.requireWaiting("SODIUM", newVersion)
}

func TestInstallTurnsOnWhatIsOff(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("sodium", "1", depends("api", "*"), project("api"))
	w.install("api")
	w.apply(w.planOff("mods/api-1.jar"))
	planned := w.plan("sodium")
	requireSteps(t, planned.Plan, "download sodium 1", "turn on api 1")
	w.apply(planned.Plan)
	w.requireFiles("api-1.jar", "sodium-1.jar")
}

func TestCheckLooksOnlyAtWhatIsOn(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("sodium", "1", depends("api", "*"), project("api"))
	w.install("sodium")
	if err := os.Rename(w.path("mods/api-1.jar"), w.path("mods/api-1.jar.disabled")); err != nil {
		t.Fatal(err)
	}
	w.editRegistry("api_filename=api-1.jar", "api_filename=api-1.jar.disabled")
	findings, err := w.manager.Check(pack)
	if err != nil || len(findings) != 1 || findings[0].Fix.Kind != addon.FixByTurningOn || findings[0].Fix.Name != "API" {
		t.Errorf("findings are %+v, %v", findings, err)
	}
	w.apply(w.planOff("mods/sodium-1.jar"))
	if findings, err := w.manager.Check(pack); err != nil || len(findings) > 0 {
		t.Errorf("findings are %+v, %v", findings, err)
	}
}
