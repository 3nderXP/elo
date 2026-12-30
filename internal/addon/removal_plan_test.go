package addon_test

import (
	"os"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/lineup"
)

func (w *world) planRemoval(id string) addon.Removal {
	w.t.Helper()
	removal, err := w.manager.PlanRemoval(pack, "", id)
	if err != nil {
		w.t.Fatal(err)
	}
	return removal
}

func requireNames(t *testing.T, records []addon.Record, want ...string) {
	t.Helper()
	var got []string
	for _, record := range records {
		got = append(got, record.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("addons are %q, want %q", got, want)
	}
}

func TestRemovalTakesWhatOnlyTheAddonUsed(t *testing.T) {
	w := newWorld(t)
	w.release("deep", "1", "")
	w.release("own", "1", "", project("deep"))
	w.release("shared", "1", "")
	w.release("wanted", "1", "")
	w.release("sodium", "1", "", project("own"), project("shared"), project("wanted"))
	w.release("other", "1", "", project("shared"))
	w.install("wanted")
	w.install("sodium")
	w.install("other")

	removal := w.planRemoval("sodium")
	requireNames(t, removal.Unused, "OWN", "DEEP")
	if len(removal.Kept) != 2 || !slices.Equal(removal.Kept[0].UsedBy, []string{"OTHER"}) || removal.Kept[1].UsedBy != nil {
		t.Errorf("kept %+v", removal.Kept)
	}
	if err := removal.Apply(); err != nil {
		t.Fatal(err)
	}
	w.requireFiles("other-1.jar", "shared-1.jar", "wanted-1.jar")
	w.undo()
	w.requireFiles("deep-1.jar", "other-1.jar", "own-1.jar", "shared-1.jar", "sodium-1.jar", "wanted-1.jar")
}

func TestFilesAddedByHandKeepWhatTheyNeed(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("sodium", "1", depends("api", "*"), project("api"))
	w.install("sodium")
	w.write("mods/mine.jar", jar(t, "mine", "1", depends("api", "*")))
	removal := w.planRemoval("sodium")
	requireNames(t, removal.Unused)
	if len(removal.Kept) != 1 || !slices.Equal(removal.Kept[0].UsedBy, []string{"MINE"}) {
		t.Errorf("kept %+v", removal.Kept)
	}
	requireNames(t, w.planRemoval("api").Dependents, "SODIUM", "MINE")
}

func TestRemovalTellsWhatItDoesNotKnow(t *testing.T) {
	w := newWorld(t)
	w.publishSodium()
	w.install("sodium")
	w.write("mods/mystery.jar", "not a mod")
	if removal := w.planRemoval("sodium"); !slices.Equal(removal.Unverified, []string{"mystery.jar"}) {
		t.Errorf("unverified are %q", removal.Unverified)
	}
}

func TestLibrariesOfAModpackAreUnusedToo(t *testing.T) {
	w := newWorld(t)
	w.release("library", "1", "")
	w.release("mod", "1", "")
	w.release("sodium", "1", "", project("library"), project("mod"))
	w.catalog.projects["library"] = addon.Project{ID: "library", Slug: "library", Name: "LIBRARY", Type: addon.Mod, IsLibrary: true}
	w.install("sodium")
	for _, id := range []string{"library", "mod"} {
		w.editRegistry("modrinth:"+id+"_origin=dependency", "modrinth:"+id+"_origin=modpack")
	}
	requireNames(t, w.planRemoval("sodium").Unused, "LIBRARY")
}

func TestRemovedFileOfTheUserCanComeBack(t *testing.T) {
	w := newWorld(t)
	w.write("mods/mine.jar", "mine")
	removal, err := w.manager.PlanFileRemoval(pack, addon.File{Type: addon.Mod, Name: "mine.jar"})
	if err != nil {
		t.Fatal(err)
	}
	if err := removal.Apply(); err != nil {
		t.Fatal(err)
	}
	w.requireAbsent("mods/mine.jar")
	w.undo()
	requireFile(t, w.path("mods/mine.jar"), "mine")
}

func (w *world) recognize() addon.Adoption {
	w.t.Helper()
	found, err := w.manager.PlanRecognition(w.t.Context(), pack)
	if err != nil {
		w.t.Fatal(err)
	}
	return found
}

func TestFilesAddedByHandAreRecognized(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	old := w.release("sodium", "0.5", "", project("api"))
	w.release("lithium", "1", "")
	w.release("lithium", "0.9", "")
	w.install("lithium")
	w.write("mods/renamed.jar", w.catalog.contents[old.File.Address])
	w.write("mods/lithium-1.jar", w.catalog.contents["lithium-1.jar"])
	w.write("mods/mine.jar", jar(t, "mine", "3", ""))

	found := w.recognize()
	requireNames(t, found.Records, "SODIUM")
	requireNames(t, found.Repeated, "LITHIUM")
	requireNames(t, found.Unknown, "MINE")
	if found.Records[0].ReleaseNumber != "0.5" || found.Unknown[0].ReleaseNumber != "3" {
		t.Errorf("found %+v", found)
	}
	for _, hash := range w.catalog.asked {
		if len(hash) != 128 {
			t.Errorf("sent %q", hash)
		}
	}
	if err := found.Apply(); err != nil {
		t.Fatal(err)
	}
	w.requireStates("LITHIUM managed", "SODIUM managed", "LITHIUM external", "MINE external")
	w.release("sodium", "0.6", "")
	w.apply(w.planUpdate("sodium"))
	w.requireFiles("lithium-0.9.jar", "lithium-1.jar", "mine.jar", "sodium-0.6.jar")
}

func TestAdoptionWorksWithoutInternet(t *testing.T) {
	w := newWorld(t)
	release := w.release("sodium", "0.5", "")
	w.write("mods/sodium.jar", w.catalog.contents[release.File.Address])
	w.catalog.isOffline = true
	w.adopt("mods/sodium.jar")
	w.requireStates("SODIUM managed")
	w.catalog.isOffline = false
	requireNames(t, w.recognize().Records, "SODIUM")
}

func TestCheckSuggestsHowToFix(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("sodium", "1", depends("api", ">=1"), project("api"))
	w.release("lithium", "1", "")
	w.install("sodium")
	w.install("lithium")
	if findings, err := w.manager.Check(pack); err != nil || len(findings) != 0 {
		t.Errorf("findings are %+v, %v", findings, err)
	}
	if err := os.Remove(w.path("mods/api-1.jar")); err != nil {
		t.Fatal(err)
	}
	w.write("mods/lithium-1.jar", "damaged")
	w.write("mods/other-sodium.jar", jar(t, "sodium", "0.9", depends("api", "*")))

	findings, err := w.manager.Check(pack)
	if err != nil {
		t.Fatal(err)
	}
	type summary struct {
		kind  lineup.Kind
		state addon.State
		name  string
		fix   addon.FixKind
		key   addon.Key
	}
	want := []summary{
		{"", addon.Missing, "API", addon.FixByInstall, "modrinth:api"},
		{"", addon.Modified, "LITHIUM", addon.NoFix, ""},
		{lineup.Repeated, "", "SODIUM", addon.NoFix, ""},
		{lineup.Damaged, "", "LITHIUM", addon.NoFix, ""},
		{lineup.Missing, "", "SODIUM", addon.NoFix, ""},
		{lineup.Missing, "", "SODIUM", addon.FixByInstall, "modrinth:api"},
	}
	var got []summary
	for _, finding := range findings {
		got = append(got, summary{finding.Kind, finding.State, finding.Member.Name, finding.Fix.Kind, finding.Fix.Key})
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings are\n%+v, want\n%+v", got, want)
	}
	culprits := []string{"api-1.jar", "lithium-1.jar", "other-sodium.jar", "lithium-1.jar", "other-sodium.jar", "sodium-1.jar"}
	for i, finding := range findings {
		if i < len(culprits) && finding.Culprit.File.Name != culprits[i] {
			t.Errorf("the culprit of %+v is %s, want %s", want[i], finding.Culprit.File.Name, culprits[i])
		}
	}
}

func TestSeveralAddonsLeaveAndComeBackTogether(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("sodium", "1", depends("api", "*"), project("api"))
	w.release("lithium", "1", depends("api", "*"), project("api"))
	w.release("extra", "1", depends("sodium", "*"), project("sodium"))
	w.install("extra")
	w.install("lithium")
	w.write("mods/mine.jar", "not a mod")
	removal, err := w.manager.PlanFileRemoval(pack,
		addon.File{Type: addon.Mod, Name: "sodium-1.jar"}, addon.File{Type: addon.Mod, Name: "lithium-1.jar"}, addon.File{Type: addon.Mod, Name: "mine.jar"})
	if err != nil {
		t.Fatal(err)
	}
	requireNames(t, removal.Records, "SODIUM", "LITHIUM", "mine.jar")
	requireNames(t, removal.Dependents, "EXTRA")
	requireNames(t, removal.Unused, "API")
	if err := removal.Apply(); err != nil {
		t.Fatal(err)
	}
	w.requireFiles("extra-1.jar")
	w.undo()
	w.requireFiles("api-1.jar", "extra-1.jar", "lithium-1.jar", "mine.jar", "sodium-1.jar")
	w.requireStates("EXTRA managed", "SODIUM managed", "API managed", "LITHIUM managed", "mine.jar external")
}

func TestUpdateIsNotSuggestedWithoutANewerVersion(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", depends("api", ">=2"))
	w.release("api", "1", "")
	w.install("api")
	w.write("mods/sodium.jar", w.catalog.contents["sodium-1.jar"])
	requireFix := func(want addon.FixKind) {
		t.Helper()
		findings, err := w.manager.CheckUpdates(t.Context(), pack)
		if err != nil || len(findings) != 1 {
			t.Fatalf("findings are %+v, %v", findings, err)
		}
		if findings[0].Fix.Kind != want || findings[0].Fix.Key != "modrinth:api" || findings[0].Culprit.File.Name != "sodium.jar" {
			t.Errorf("finding is %+v, want %q", findings[0], want)
		}
	}
	requireFix(addon.AlreadyNewest)
	w.release("api", "2", "")
	requireFix(addon.FixByUpdate)
}

func TestUpdateIsStillSuggestedWithoutInternet(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.install("api")
	w.write("mods/mine.jar", jar(t, "mine", "1", depends("api", ">=2")))
	w.catalog.hasNoReleases = true
	findings, err := w.manager.CheckUpdates(t.Context(), pack)
	if err != nil || len(findings) != 1 || findings[0].Fix.Kind != addon.FixByUpdate {
		t.Errorf("findings are %+v, %v", findings, err)
	}
}

func TestInterruptedChangeBlocksTheNext(t *testing.T) {
	w := newWorld(t)
	w.release("sodium", "1", "")
	w.install("sodium")
	w.interruptLastChange()
	w.release("lithium", "1", "")
	if err := w.plan("lithium").Apply(t.Context(), ignoreProgress); err == nil {
		t.Fatal("another change started")
	}
	w.undo()
	w.install("lithium")
	w.requireStates("LITHIUM managed")
}

func TestRemovalDoesNotNameWhatAlsoLeaves(t *testing.T) {
	w := newWorld(t)
	w.release("api", "1", "")
	w.release("library", "1", "", project("api"))
	w.release("zoom", "1", "", project("api"), project("library"))
	w.release("sodium", "1", "", project("api"))
	w.install("zoom")
	w.install("sodium")
	removal, err := w.manager.PlanRemoval(pack, "", "zoom")
	if err != nil {
		t.Fatal(err)
	}
	requireNames(t, removal.Unused, "LIBRARY")
	if len(removal.Kept) != 1 || !slices.Equal(removal.Kept[0].UsedBy, []string{"SODIUM"}) {
		t.Errorf("kept %+v", removal.Kept)
	}
}
