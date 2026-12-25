package addon_test

import (
	"os"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/lineup"
)

func TestSafeUpdateCanBeUndone(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.install("sodium")
	w.requireUpdates()
	w.release("sodium", "0.6", "")
	w.requireUpdates("sodium 0.6 safe")
	if err := os.MkdirAll(w.path("config/sodium"), 0o755); err != nil {
		t.Fatal(err)
	}
	w.write("config/sodium-options.json", "old settings")
	w.write("config/other.json", "other settings")

	w.apply(w.planUpdate("sodium"))
	w.requireFiles("sodium-0.6.jar")
	w.requireUpdates()
	requireFile(t, w.path("config/sodium-options.json"), "old settings")
	w.write("config/sodium-options.json", "settings of the new version")
	w.write("config/other.json", "changed")

	points, err := w.manager.History(pack)
	if err != nil || len(points) != 2 || points[0].Action != history.Update || !slices.Equal(points[0].Subjects, []string{"SODIUM"}) {
		t.Errorf("points are %+v, %v", points, err)
	}
	w.undo()
	w.requireFiles("sodium-0.5.jar")
	w.requireStates("SODIUM managed")
	requireFile(t, w.path("config/sodium-options.json"), "old settings")
	requireFile(t, w.path("config/sodium-options.json.previous"), "settings of the new version")
	requireFile(t, w.path("config/other.json"), "changed")

	w.undo()
	w.requireFiles()
	_, err = w.manager.PlanUndo(pack)
	requireError[addon.NothingToUndoError](t, err)
}

func TestUndoKeepsLaterChoices(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.install("sodium")
	w.release("lithium", "1.0", "")
	w.install("lithium")
	w.release("sodium", "0.6", "")
	w.apply(w.planUpdate("sodium"))
	for _, id := range []string{"sodium", "lithium"} {
		if err := w.manager.PinRecord(pack, addon.NewKey("modrinth", id), true); err != nil {
			t.Fatal(err)
		}
	}
	w.undo()
	w.requireFiles("lithium-1.0.jar", "sodium-0.5.jar")
	installed, err := w.manager.List(pack)
	if err != nil || len(installed) != 2 || !installed[0].IsPinned || !installed[1].IsPinned {
		t.Errorf("addons are %+v, %v", installed, err)
	}
}

func TestUpdateBringsWhatItNeeds(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1.0", "")
	w.release("sodium", "0.5", depends("api", ">=1"), project("api"))
	w.install("sodium")
	w.release("api", "2.0", "")
	w.release("library", "1.0", "")
	w.release("sodium", "0.6", depends("api", ">=2"), project("api"), project("library"))
	w.requireUpdates("api 2.0 safe", "sodium 0.6 needs others")

	plan := w.planUpdate("sodium")
	requireSteps(t, plan, "replace sodium 0.6", "download library 1.0", "replace api 2.0")
	w.apply(plan)
	w.requireFiles("api-2.0.jar", "library-1.0.jar", "sodium-0.6.jar")
}

func TestUpdateAlsoUpdatesWhoWouldBreak(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.release("iris", "1.7", depends("sodium", "0.5.x"), project("sodium"))
	w.install("iris")
	w.release("sodium", "0.6", "")
	w.release("iris", "1.8", depends("sodium", "0.6.x"), project("sodium"))
	// The newest one gave up on this version of Sodium.
	w.release("iris", "1.9", depends("sodium", ">=0.7"), project("sodium"))
	requireSteps(t, w.planUpdate("sodium"), "replace sodium 0.6", "replace iris 1.8")
}

func TestUpdateThatBreaksAnotherStays(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.release("addition", "1.0", depends("sodium", "<0.6"), project("sodium"))
	w.release("lithium", "1.0", "")
	w.install("addition")
	w.install("lithium")
	w.release("sodium", "0.6", "")
	w.release("lithium", "2.0", "")
	w.requireUpdates("lithium 2.0 safe", "sodium 0.6 breaks")
	requireKinds(t, w.planUpdate("sodium").Problems, lineup.WrongVersion)

	plan, left, err := w.updates().PlanSafe(t.Context(), false)
	if err != nil || len(left) != 1 || left[0].Current.Slug != "sodium" {
		t.Errorf("left is %+v, %v", left, err)
	}
	requireSteps(t, plan, "replace lithium 2.0")
	w.apply(plan)
	w.requireFiles("addition-1.0.jar", "lithium-2.0.jar", "sodium-0.5.jar")
}

func TestUpdatesThatOnlyBreakTogetherAreSeparated(t *testing.T) {
	w := newWorld(t)
	w.release("first", "1", "")
	w.release("second", "1", "")
	w.install("first")
	w.install("second")
	w.release("first", "2", `, "breaks": {"second": ">=2"}`)
	w.release("second", "2", "")
	w.requireUpdates("first 2 safe", "second 2 safe")
	plan, left, err := w.updates().PlanSafe(t.Context(), false)
	if err != nil || len(plan.Problems) != 0 || len(left) != 2 {
		t.Errorf("plan is %+v, left %+v, %v", plan.Steps, left, err)
	}
}

func TestPinnedAndModifiedAddonsStay(t *testing.T) {
	w := newWorld(t)
	for _, id := range []string{"pinned", "modified", "free"} {
		w.release(id, "1", "")
		w.install(id)
		w.release(id, "2", "")
	}
	if _, err := w.manager.Pin(pack, "", "pinned", true); err != nil {
		t.Fatal(err)
	}
	w.write("mods/modified-1.jar", "changed by the user")
	w.requireUpdates("free 2 safe")
	updates := w.updates()
	if len(updates.Pinned) != 1 || len(updates.Modified) != 1 {
		t.Errorf("pinned %v, modified %v", updates.Pinned, updates.Modified)
	}
	if _, err := w.manager.Pin(pack, "", "pinned", false); err != nil {
		t.Fatal(err)
	}
	w.requireUpdates("free 2 safe", "pinned 2 safe")
}

func TestPinnedAddonIsNotChangedForAnother(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1.0", "")
	w.release("sodium", "0.5", depends("api", "*"), project("api"))
	w.install("sodium")
	w.release("api", "2.0", "")
	w.release("sodium", "0.6", depends("api", ">=2"), project("api"))
	if _, err := w.manager.Pin(pack, "", "api", true); err != nil {
		t.Fatal(err)
	}
	w.requireUpdates("sodium 0.6 breaks")
}

func TestChannels(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.install("sodium")
	w.release("sodium", "2-beta", "").Channel = addon.Beta
	w.release("sodium", "3-alpha", "").Channel = addon.Alpha
	w.requireUpdates()
	for _, test := range []struct {
		channel addon.Channel
		want    string
	}{{addon.Beta, "2-beta"}, {addon.Alpha, "3-alpha"}} {
		if err := w.manager.SetPreferredChannel(test.channel); err != nil {
			t.Fatal(err)
		}
		w.requireUpdates("sodium " + test.want + " safe")
	}
	// Who already uses an alpha also receives the next ones.
	w.apply(w.planUpdate("sodium"))
	if err := w.manager.SetPreferredChannel(addon.Stable); err != nil {
		t.Fatal(err)
	}
	w.requireUpdates()
	w.release("sodium", "4-alpha", "").Channel = addon.Alpha
	w.requireUpdates("sodium 4-alpha safe")
}

func TestInstallPrefersAFinishedRelease(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.release("sodium", "2-beta", "").Channel = addon.Beta
	w.release("onlybeta", "1-beta", "").Channel = addon.Beta
	requireSteps(t, w.plan("sodium").Plan, "download sodium 1")
	requireSteps(t, w.plan("onlybeta").Plan, "download onlybeta 1-beta")
}

func TestInstallUpdatesWhatIsTooOld(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1.0", "")
	w.install("api")
	w.release("api", "2.0", "")
	w.release("sodium", "0.6", depends("api", ">=2"), project("api"))
	requireSteps(t, w.plan("sodium").Plan, "download sodium 0.6", "replace api 2.0")
	w.install("sodium")
	w.requireFiles("api-2.0.jar", "sodium-0.6.jar")
}

func TestInstallWarnsAboutIncompatibleAddons(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.6", "")
	w.install("sodium")
	w.release("optifabric", "1", `, "breaks": {"sodium": "*"}`)
	requireKinds(t, w.plan("optifabric").Problems, lineup.Incompatible)
}

func TestInstallSeesFilesAddedByHand(t *testing.T) {
	w := newWorld(t)
	w.release("api", "2.0", "")
	w.release("sodium", "0.6", depends("api", ">=2"), project("api"))
	w.write("mods/my-api.jar", jar(t, "api", "2.5", ""))
	requireSteps(t, w.plan("sodium").Plan, "download sodium 0.6")

	w.write("mods/my-api.jar", jar(t, "api", "1.5", ""))
	planned := w.plan("sodium")
	requireSteps(t, planned.Plan, "download sodium 0.6")
	requireKinds(t, planned.Problems, lineup.WrongVersion)
	requireKinds(t, w.plan("api").Problems, lineup.Repeated)
}

func TestUnknownRequirementsAreTold(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "mystery", "mystery.jar")
	w.catalog.publish(addon.ResourcePack, "textures", "textures.zip")
	if planned := w.plan("mystery"); !slices.Equal(planned.Unverified, []string{"MYSTERY"}) {
		t.Errorf("unverified are %q", planned.Unverified)
	}
	if planned := w.plan("textures"); len(planned.Unverified) != 0 {
		t.Errorf("unverified are %q", planned.Unverified)
	}
}

func TestModpackAddonsAreLeftToTheModpack(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.install("sodium")
	w.editRegistry("modrinth:sodium_origin=user", "modrinth:sodium_origin=modpack")
	w.release("sodium", "0.6", "")
	for _, includesModpack := range []bool{false, true} {
		plan, left, err := w.updates().PlanSafe(t.Context(), includesModpack)
		if err != nil || (len(plan.Steps) == 1) != includesModpack || (len(left) == 0) != includesModpack {
			t.Errorf("including %v: %d steps, left %d, %v", includesModpack, len(plan.Steps), len(left), err)
		}
	}
}

func TestFileChangedAfterThePlanIsNotReplaced(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.install("sodium")
	w.release("sodium", "0.6", "")
	plan := w.planUpdate("sodium")
	w.write("mods/sodium-0.5.jar", "changed by the user")
	requireError[addon.ChangedError](t, plan.Apply(t.Context(), ignoreProgress))
	requireFile(t, w.path("mods/sodium-0.5.jar"), "changed by the user")
}

func TestNewFileThatIsAlreadyThereIsUsed(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.5", "")
	w.install("sodium")
	newer := w.release("sodium", "0.6", "")
	w.write("mods/sodium-0.6.jar", w.catalog.contents[newer.File.Address])
	w.apply(w.planUpdate("sodium"))
	w.requireStates("SODIUM managed")
	w.undo()
	w.requireFiles("sodium-0.5.jar", "sodium-0.6.jar")
}

func TestRegistryOfTheFirstFormatIsUpgraded(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("sodium", "1", "", project("api"))
	w.install("sodium")
	content, err := os.ReadFile(w.path("addons.conf"))
	if err != nil {
		t.Fatal(err)
	}
	var old []byte
	for line := range slices.Values(splitLines(string(content))) {
		if !containsAny(line, "_origin=", "_optional=", "_incompatible=", "_embedded=", "_is_library=", "_is_pinned=", "addons_format=") {
			old = append(old, line...)
		}
	}
	w.write("addons.conf", string(old))

	if err := w.manager.CompleteRecords(t.Context(), pack); err != nil {
		t.Fatal(err)
	}
	requireFile(t, w.path("addons.conf.before-v0.9.0"), string(old))
	requireFile(t, w.path("addons.conf"), "modrinth:api_origin=dependency")
	requireFile(t, w.path("addons.conf"), "modrinth:sodium_origin=user")
	requireFile(t, w.path("addons.conf"), "modrinth:sodium_is_dependency=false")
	w.requireStates("SODIUM managed", "API managed")
}

func TestAddonOfAnotherGameGetsAnyReleaseThatFits(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "0.6", depends("minecraft", newVersion))
	w.release("sodium", "0.8", depends("minecraft", oldVersion))
	w.catalog.supports["sodium@0.6"], w.catalog.supports["sodium@0.8"] = newVersion, oldVersion
	w.install("sodium")
	w.requireUpdates()
	if err := w.manager.ChangeVersion(pack, newVersion); err != nil {
		t.Fatal(err)
	}
	w.requireUpdates("sodium 0.6 safe")
	findings, err := w.manager.Check(pack)
	if err != nil || len(findings) != 1 || findings[0].Kind != lineup.WrongGame || findings[0].Fix.Kind != addon.FixByUpdate {
		t.Errorf("findings are %+v, %v", findings, err)
	}
}
