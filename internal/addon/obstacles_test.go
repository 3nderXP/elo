package addon_test

import (
	"os"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/lineup"
)

// onlyFor limits a release to one version of the game.
func (w *world) onlyFor(version string, releases ...string) {
	for _, id := range releases {
		w.catalog.supports[id] = version
	}
}

func (w *world) pin(id string) {
	w.t.Helper()
	if _, err := w.manager.Pin(pack, "", id, true); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) requireNoFindings() {
	w.t.Helper()
	if findings, err := w.manager.Check(pack); err != nil || len(findings) > 0 {
		w.t.Errorf("findings are %+v, %v", findings, err)
	}
}

func TestOneBadDependencyStopsOnlyItsUpdate(t *testing.T) {
	for name, more := range map[string]string{"the file needs it": depends("lib", "*"), "nobody can tell": ""} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.release("lithium", "1", "")
			w.release("menu", "1", "")
			w.install("lithium")
			w.install("menu")
			w.release("lithium", "2", "")
			w.release("menu", "2", more, project("deleted"))
			if more == "" {
				w.catalog.releases[0].File.Size = 0
			}
			w.requireUpdates("lithium 2 safe", "menu 2 breaks")
			plan, left, err := w.updates().PlanSafe(t.Context(), false)
			if err != nil || len(left) != 1 {
				t.Errorf("left is %+v, %v", left, err)
			}
			requireSteps(t, plan, "replace lithium 2")
		})
	}
}

func TestFileKnowsMoreThanTheProvider(t *testing.T) {
	w := newWorld(t)
	w.release("lights", "1", "")
	w.release("api", "1", "")
	w.onlyFor("1.0", "api@1")
	w.release("lights", "2", "", project("api"))
	requireSteps(t, w.plan("lights").Plan, "download lights 2")
	w.install("lights")
	w.release("menu", "1", depends("lights", "*"), project("lights"))
	w.install("menu")
	w.requireNoFindings()
}

func TestPinnedAddonComesBackInTheSameVersion(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.install("api")
	w.pin("api")
	w.release("api", "2", "")
	w.release("menu", "1", "", project("api"))
	if err := os.Remove(w.path("mods/api-1.jar")); err != nil {
		t.Fatal(err)
	}
	w.install("menu")
	w.requireFiles("api-1.jar", "menu-1.jar")
	if installed, err := w.manager.List(pack); err != nil || !slices.ContainsFunc(installed, func(found addon.Installed) bool { return found.IsPinned }) {
		t.Errorf("addons are %+v, %v", installed, err)
	}
}

func TestAddonsOfAModpackWaitForIt(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("menu", "1", depends("api", "*"), project("api"))
	w.install("menu")
	w.editRegistry("modrinth:api_origin=dependency", "modrinth:api_origin=modpack")
	w.release("api", "2", "")
	w.release("menu", "2", depends("api", ">=2"), project("api"))
	plan, left, err := w.updates().PlanSafe(t.Context(), false)
	if err != nil || len(plan.Steps) != 0 || len(left) != 2 {
		t.Errorf("steps are %+v, left %+v, %v", plan.Steps, left, err)
	}
	plan, left, err = w.updates().PlanSafe(t.Context(), true)
	if err != nil || len(plan.Steps) != 2 || len(left) != 0 {
		t.Errorf("steps are %+v, left %+v, %v", plan.Steps, left, err)
	}
}

func TestInstalledReleaseIsNotAnUpdate(t *testing.T) {
	w := newWorld(t)
	w.release("foreign", "1", depends("minecraft", "1.0"))
	w.install("foreign")
	if findings, err := w.manager.Check(pack); err != nil || len(findings) != 1 || findings[0].Kind != lineup.WrongGame {
		t.Errorf("findings are %+v, %v", findings, err)
	}
	w.requireUpdates()
}

func TestReleaseThatCannotBeReadIsNotBlamed(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("menu", "1", depends("api", ">=1"), project("api"))
	w.install("menu")
	w.release("api", "2", "").File.Size = 0
	updates := w.updates().Available
	if len(updates) != 1 || updates[0].Verdict != addon.Safe || !updates[0].IsUnverified {
		t.Errorf("updates are %+v", updates)
	}
}

func TestMigrationFindsVersionsThatWorkTogether(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.release("iris", "1.7", depends("sodium", "0.5.x"), project("sodium"))
	w.onlyFor(oldVersion, "sodium@0.5", "iris@1.7")
	w.install("iris")
	w.release("sodium", "0.6", "")
	w.release("iris", "1.8", depends("sodium", "0.6.x"), project("sodium"))
	w.release("sodium", "0.7", "")
	w.onlyFor(newVersion, "sodium@0.6", "iris@1.8", "sodium@0.7")
	planned := w.planMigration()
	if len(planned.Problems) > 0 {
		t.Errorf("problems are %+v", planned.Problems)
	}
	w.migrate(false)
	w.requireFiles("iris-1.8.jar", "sodium-0.6.jar")
	w.requireNoFindings()
}

func TestMigrationTellsWhatWouldNotWork(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.release("iris", "1.7", depends("sodium", "0.5.x"), project("sodium"))
	w.release("needy", "1", "")
	w.onlyFor(oldVersion, "sodium@0.5", "iris@1.7", "needy@1")
	w.install("iris")
	w.install("needy")
	w.release("sodium", "0.7", "")
	w.release("iris", "1.8", depends("sodium", "0.6.x"), project("sodium"))
	w.release("needy", "2", depends("absent", "*"))
	w.onlyFor(newVersion, "sodium@0.7", "iris@1.8", "needy@2")
	planned := w.planMigration()
	requireKinds(t, planned.Problems, lineup.WrongVersion)
	w.requireFates("IRIS update", "NEEDY blocked", "SODIUM update")
}

func TestMigrationKeepsWhatAlreadyServes(t *testing.T) {
	w := newWorld(t)
	w.release("pinned", "1", "")
	w.install("pinned")
	w.pin("pinned")
	w.release("pinned", "2", "")
	w.release("shiny", "1", "")
	w.release("shiny", "2-beta", "").Channel = addon.Beta
	planned, err := w.manager.PlanInstallation(t.Context(), addon.Order{Instance: pack, Addon: "shiny", Channel: addon.Beta})
	if err != nil {
		t.Fatal(err)
	}
	w.apply(planned.Plan)
	w.requireFates("PINNED keep", "SHINY keep")
}

func TestBrokenLinkIsADamagedFile(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	if err := os.Symlink("/nowhere/mod.jar", w.path("mods/gone.jar")); err != nil {
		t.Skip(err)
	}
	w.install("sodium")
	findings, err := w.manager.Check(pack)
	if err != nil || len(findings) != 1 || findings[0].Kind != lineup.Damaged {
		t.Errorf("findings are %+v, %v", findings, err)
	}
	if _, err := w.manager.PlanRecognition(t.Context(), pack); err != nil {
		t.Error(err)
	}
}
