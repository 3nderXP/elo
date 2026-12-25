package modpack_test

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modpack"
)

var shop = host{
	trusted + "/project/sodium":   "sodium 1",
	trusted + "/project/sodium-2": "sodium 2",
	trusted + "/project/api":      "api",
	trusted + "/project/old":      "old",
	trusted + "/project/new":      "new",
	trusted + "/textures.zip":     "textures",
}

// project packs a file whose address tells the project, whatever the release.
func project(id, name, content string) packedFile {
	return packed("mods/"+name, content, trusted+"/project/"+id)
}

func firstVersion(t *testing.T) string {
	return archive(t, validIndex(
		project("sodium", "sodium-1.jar", "sodium 1"), project("api", "api.jar", "api"), project("old", "old.jar", "old")),
		entry{"overrides/config/video.txt", "video 1"}, entry{"overrides/config/sound.txt", "sound 1"},
		entry{"overrides/config/gone.txt", "gone"}, entry{"overrides/options.txt", "options 1"},
		entry{"overrides/saves/map/level.dat", "map 1"})
}

func secondVersion(t *testing.T) string {
	index := validIndex(
		project("sodium", "sodium-2.jar", "sodium 2"), project("api", "api.jar", "api"), project("new", "new.jar", "new"))
	index["versionId"] = "3.0"
	index["dependencies"] = map[string]string{"minecraft": "1.21.1", "fabric-loader": "0.17.0"}
	return archive(t, index,
		entry{"overrides/config/video.txt", "video 2"}, entry{"overrides/config/sound.txt", "sound 2"},
		entry{"overrides/kubejs/main.js", "script"}, entry{"overrides/options.txt", "options 2"},
		entry{"overrides/saves/map/level.dat", "map 2"})
}

// addresses of the second version of Sodium have the same project as the first one.
func newUpdatableWorld(t *testing.T) world {
	t.Helper()
	files := host{}
	for address, content := range shop {
		files[address] = content
	}
	w := newWorld(t, files)
	if err := w.importPack(firstVersion(t)); err != nil {
		t.Fatal(err)
	}
	files[trusted+"/project/sodium"] = "sodium 2"
	return w
}

func (w world) planUpdate(path string, replacesOwn bool) modpack.Update {
	w.t.Helper()
	planned, err := w.manager.PlanUpdate(w.t.Context(), adventure, w.open(path), replacesOwn)
	if err != nil {
		w.t.Fatal(err)
	}
	return planned
}

func (w world) apply(planned modpack.Update) {
	w.t.Helper()
	if err := planned.Apply(w.t.Context(), ignoreProgress); err != nil {
		w.t.Fatal(err)
	}
}

func requireChanges(t *testing.T, planned modpack.Update, want ...string) {
	t.Helper()
	var got []string
	for _, change := range planned.Changes {
		got = append(got, fmt.Sprintf("%s %s", change.Fate, change.Path))
	}
	if !slices.Equal(got, want) {
		t.Errorf("changes are %q, want %q", got, want)
	}
}

func TestModpackIsUpdatedAndCanGoBack(t *testing.T) {
	w := newUpdatableWorld(t)
	w.write("options.txt", "my options")
	w.write("saves/map/level.dat", "my progress")
	planned := w.planUpdate(secondVersion(t), false)
	requireChanges(t, planned,
		"replaced mods/sodium-2.jar", "added mods/new.jar", "removed mods/old.jar",
		"removed config/gone.txt", "replaced config/sound.txt", "replaced config/video.txt", "added kubejs/main.js")
	w.apply(planned)

	w.requireContent("mods/sodium-2.jar", "sodium 2")
	w.requireContent("mods/new.jar", "new")
	w.requireAbsent("mods/sodium-1.jar")
	w.requireAbsent("mods/old.jar")
	w.requireAbsent("config/gone.txt")
	w.requireContent("config/video.txt", "video 2")
	w.requireContent("options.txt", "my options")
	w.requireContent("saves/map/level.dat", "my progress")
	w.requireNoLeftovers()
	described, err := w.library.Describe(adventure)
	if err != nil || described.Version != "3.0" || described.LoaderVersion != "0.17.0" || !slices.Contains(described.ExtraPaths, "kubejs") {
		t.Errorf("instance is %+v, %v", described, err)
	}
	requireChanges(t, w.planUpdate(secondVersion(t), false))

	w.undo()
	w.requireContent("mods/sodium-1.jar", "sodium 1")
	w.requireContent("mods/old.jar", "old")
	w.requireContent("config/gone.txt", "gone")
	w.requireContent("config/video.txt", "video 1")
	w.requireAbsent("mods/new.jar")
	w.requireAbsent("kubejs/main.js")
	w.requireContent("options.txt", "my options")
	if described, err := w.library.Describe(adventure); err != nil || described.Version != "2.0" || described.LoaderVersion != "0.16.0" {
		t.Errorf("instance is %+v, %v", described, err)
	}
	// It can be updated again, because the instance remembers the first version again.
	if planned := w.planUpdate(secondVersion(t), false); !planned.KnowsInstalled || len(planned.Changes) != 7 {
		t.Errorf("changes are %+v", planned.Changes)
	}
}

func (w world) undo() {
	w.t.Helper()
	planned, err := w.addons.PlanUndo(adventure)
	if err == nil {
		err = planned.Apply()
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func (w world) removeAddon(name string) {
	w.t.Helper()
	removal, err := w.addons.PlanFileRemoval(adventure, addon.File{Type: addon.Mod, Name: name})
	if err == nil {
		err = removal.KeepingDependencies().Apply()
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func TestChoicesOfTheUserStay(t *testing.T) {
	w := newUpdatableWorld(t)
	w.write("mods/mine.jar", "mine")
	w.write("mods/new.jar", "my own new")
	w.write("config/video.txt", "my video")
	w.write("config/gone.txt", "my gone")
	w.removeAddon("sodium-1.jar")
	if err := os.Remove(w.path("config/sound.txt")); err != nil {
		t.Fatal(err)
	}
	planned := w.planUpdate(secondVersion(t), false)
	requireChanges(t, planned,
		"stays out mods/sodium-2.jar", "kept mods/new.jar", "removed mods/old.jar",
		"kept config/gone.txt", "stays out config/sound.txt", "kept config/video.txt", "added kubejs/main.js")
	w.apply(planned)
	w.requireContent("mods/mine.jar", "mine")
	w.requireContent("mods/new.jar", "my own new")
	w.requireContent("config/video.txt", "my video")
	w.requireAbsent("mods/sodium-2.jar")
	w.requireAbsent("config/sound.txt")
}

func TestModpackCanWinOverTheUser(t *testing.T) {
	w := newUpdatableWorld(t)
	w.write("config/video.txt", "my video")
	w.write("mods/new.jar", "my own new")
	w.write("mods/sodium-1.jar", "my sodium")
	planned := w.planUpdate(secondVersion(t), true)
	if planned.Count(modpack.KeptOwn) != 0 {
		t.Errorf("kept %+v", planned.With(modpack.KeptOwn))
	}
	w.apply(planned)
	w.requireContent("config/video.txt", "video 2")
	w.requireContent("mods/new.jar", "new")
	w.requireContent("mods/sodium-2.jar", "sodium 2")
	w.undo()
	w.requireContent("config/video.txt", "my video")
	w.requireContent("mods/new.jar", "my own new")
	w.requireContent("mods/sodium-1.jar", "my sodium")
}

func TestUnknownInstalledVersionKeepsWhatIsDifferent(t *testing.T) {
	w := newUpdatableWorld(t)
	if err := os.Remove(w.path(".elo-modpack.json")); err != nil {
		t.Fatal(err)
	}
	planned := w.planUpdate(secondVersion(t), false)
	if planned.KnowsInstalled {
		t.Error("nobody can tell")
	}
	requireChanges(t, planned,
		"replaced mods/sodium-2.jar", "added mods/new.jar", "removed mods/old.jar",
		"kept config/sound.txt", "kept config/video.txt", "added kubejs/main.js")
}

func TestPinnedAddonStaysInAModpackUpdate(t *testing.T) {
	w := newUpdatableWorld(t)
	for _, project := range []string{"sodium", "old"} {
		if err := w.addons.PinRecord(adventure, addon.NewKey("modrinth", project), true); err != nil {
			t.Fatal(err)
		}
	}
	w.apply(w.planUpdate(secondVersion(t), true))
	w.requireContent("mods/sodium-1.jar", "sodium 1")
	w.requireContent("mods/old.jar", "old")
}

func TestUpdateIsCheckedAgainBeforeTheChange(t *testing.T) {
	w := newUpdatableWorld(t)
	planned := w.planUpdate(secondVersion(t), false)
	w.write("config/video.txt", "changed meanwhile")
	requireError[modpack.ChangedError](t, planned.Apply(t.Context(), ignoreProgress))
	w.requireContent("mods/sodium-1.jar", "sodium 1")
	w.requireNoLeftovers()
}

func TestOnlyTheSameModpackIsAnUpdate(t *testing.T) {
	w := newUpdatableWorld(t)
	other := validIndex()
	other["name"] = "Another"
	_, discard, _, err := w.manager.FetchUpdate(t.Context(), modpack.UpdateOrder{Instance: adventure, Path: archive(t, other)})
	discard()
	requireError[modpack.OtherModpackError](t, err)

	_, discard, _, err = w.manager.FetchUpdate(t.Context(), modpack.UpdateOrder{Instance: adventure})
	discard()
	requireError[modpack.NoSourceError](t, err)

	if err := w.library.Create("empty", "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
	_, discard, _, err = w.manager.FetchUpdate(t.Context(), modpack.UpdateOrder{Instance: "empty"})
	discard()
	requireError[modpack.NoModpackError](t, err)
}

func TestAddonsOfAModpackKnowWhereTheyCameFrom(t *testing.T) {
	w := newUpdatableWorld(t)
	installed, err := w.addons.List(adventure)
	if err != nil || len(installed) != 3 || installed[0].Origin != addon.FromModpack {
		t.Errorf("addons are %+v, %v", installed, err)
	}
}
