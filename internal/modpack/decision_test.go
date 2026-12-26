package modpack_test

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// provider only knows what each project needs, and one file.
type provider struct {
	needs map[string]string
	knows string
}

func (provider) About() addon.About { return addon.About{Types: []addon.Type{addon.Mod}} }

func (provider) Search(context.Context, addon.Query) (addon.Page, error) { return addon.Page{}, nil }

func (provider) Project(_ context.Context, id string) (addon.Project, error) {
	return addon.Project{ID: id, Slug: id, Name: id, Type: addon.Mod}, nil
}

func (p provider) Projects(ctx context.Context, ids []string) (found []addon.Project, err error) {
	for _, id := range ids {
		project, _ := p.Project(ctx, id)
		found = append(found, project)
	}
	return found, nil
}

func (provider) CompatibleReleases(context.Context, addon.Project, addon.Needs) ([]addon.Release, error) {
	return nil, nil
}

func (p provider) Releases(_ context.Context, ids []string) (found []addon.Release, err error) {
	for _, id := range ids {
		project := strings.TrimSuffix(id, "-1")
		release := addon.Release{ID: id, ProjectID: project}
		if needed, hasNeeds := p.needs[project]; hasNeeds {
			release.Dependencies = []addon.Dependency{{ProjectID: needed}}
		}
		found = append(found, release)
	}
	return found, nil
}

func (provider) Newest(context.Context, []string, addon.Needs, addon.Channel) (map[string]addon.Release, error) {
	return nil, nil
}

func (p provider) Identify(_ context.Context, hashes []string) (map[string]addon.Release, error) {
	found := map[string]addon.Release{}
	for _, hash := range hashes {
		if hash == hashOf(p.knows) {
			found[hash] = addon.Release{ID: "lib", ProjectID: "lib"}
		}
	}
	return found, nil
}

func (provider) Download(context.Context, string, io.Writer) error { return nil }

func (provider) ReadPart(context.Context, string, int64, int64) ([]byte, error) { return nil, nil }

func hashOf(content string) string {
	hash := sha512.Sum512([]byte(content))
	return hex.EncodeToString(hash[:])
}

func newWorldWith(t *testing.T, files host, known provider) world {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	library := instance.NewLibrary(home, time.Now)
	addons := addon.NewManager(home, library, addon.Providers{"modrinth": known}, platform.Files{}, time.Now)
	return world{t: t, home: home, library: library, addons: addons, manager: modpack.NewManager(home, library, addons, modpack.Hosts{Archives: files}, platform.Files{})}
}

func (w world) importVersion(files []packedFile, entries ...entry) {
	w.t.Helper()
	if err := w.importPack(archive(w.t, validIndex(files...), entries...)); err != nil {
		w.t.Fatal(err)
	}
}

func nextVersion(t *testing.T, files []packedFile, entries ...entry) string {
	index := validIndex(files...)
	index["versionId"] = "3.0"
	return archive(t, index, entries...)
}

func (w world) recognize() {
	w.t.Helper()
	found, err := w.addons.PlanRecognition(w.t.Context(), adventure)
	if err == nil && len(found.Records) == 1 {
		err = found.Apply()
	}
	if err != nil || len(found.Records) != 1 {
		w.t.Fatalf("recognized %+v, %v", found.Records, err)
	}
}

func (w world) pin(project string) {
	w.t.Helper()
	if err := w.addons.PinRecord(adventure, addon.NewKey("modrinth", project), true); err != nil {
		w.t.Fatal(err)
	}
}

func (w world) register(project, content string, origin addon.Origin) {
	w.t.Helper()
	file := addon.File{Type: addon.Mod, Name: project + ".jar"}
	w.write(file.String(), content)
	record := addon.Record{Key: addon.NewKey("modrinth", project), Slug: project, Name: project, ReleaseID: project, File: file, SHA512: hashOf(content), Origin: origin}
	if err := addon.Register(w.path(""), []addon.Record{record}); err != nil {
		w.t.Fatal(err)
	}
}

func TestSameFileFromAnotherPlaceStays(t *testing.T) {
	files := host{trusted + "/project/foo": "foo", trusted + "/foo.jar": "foo"}
	inside := entry{"overrides/mods/foo.jar", "foo"}
	fromProject := []packedFile{project("foo", "foo.jar", "foo")}
	fromAddress := []packedFile{packed("mods/foo.jar", "foo", trusted+"/foo.jar")}
	fromBoth := []packedFile{packed("mods/foo.jar", "foo", trusted+"/foo.jar", trusted+"/project/foo")}
	for name, test := range map[string]struct {
		before, after []packedFile
		inBefore      []entry
		inAfter       []entry
	}{
		"inside, then from a project":        {after: fromProject, inBefore: []entry{inside}},
		"from a project, then inside":        {before: fromProject, inAfter: []entry{inside}},
		"from an address, then from project": {before: fromAddress, after: fromProject},
		"from two addresses":                 {before: fromBoth, after: fromBoth},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, files)
			w.importVersion(test.before, test.inBefore...)
			w.apply(w.planUpdate(nextVersion(t, test.after, test.inAfter...), false))
			w.requireContent("mods/foo.jar", "foo")
			// The next version still finds it.
			w.apply(w.planUpdate(nextVersion(t, nil, entry{"overrides/mods/foo.jar", "foo 3"}), false))
			w.requireContent("mods/foo.jar", "foo 3")
		})
	}
}

func TestVersionChosenByTheUserStays(t *testing.T) {
	w := newUpdatableWorld(t)
	w.removeAddon("old.jar")
	w.register("sodium", "sodium 9", addon.FromModpack)
	w.register("old", "old 9", addon.FromModpack)
	planned := w.planUpdate(secondVersion(t), false)
	if planned.Count(modpack.KeptOwn) != 2 {
		t.Errorf("changes are %+v", planned.Changes)
	}
	w.apply(planned)
	w.requireContent("mods/sodium.jar", "sodium 9")
	w.requireContent("mods/old.jar", "old 9")
	w.requireAbsent("mods/sodium-2.jar")
}

func TestWhatStaysKeepsWhatItNeeds(t *testing.T) {
	files := host{trusted + "/project/map": "map", trusted + "/project/lib": "lib"}
	both := []packedFile{project("map", "map.jar", "map"), project("lib", "lib.jar", "lib")}
	t.Run("pinned", func(t *testing.T) {
		w := newWorldWith(t, files, provider{needs: map[string]string{"map": "lib"}})
		w.importVersion(both)
		w.pin("map")
		w.apply(w.planUpdate(nextVersion(t, nil), false))
		w.requireContent("mods/map.jar", "map")
		w.requireContent("mods/lib.jar", "lib")
	})
	t.Run("needed by an addon of the user", func(t *testing.T) {
		w := newWorldWith(t, files, provider{needs: map[string]string{"map": "lib", "mine": "map"}})
		w.importVersion(both)
		w.register("mine", "mine", addon.Chosen)
		w.apply(w.planUpdate(nextVersion(t, nil), false))
		w.requireContent("mods/map.jar", "map")
		w.requireContent("mods/lib.jar", "lib")
	})
	t.Run("needed by nothing", func(t *testing.T) {
		w := newWorldWith(t, files, provider{needs: map[string]string{"map": "lib"}})
		w.importVersion(both)
		w.apply(w.planUpdate(nextVersion(t, nil), false))
		w.requireAbsent("mods/map.jar")
		w.requireAbsent("mods/lib.jar")
	})
}

func TestRecognizedFilesStillBelongToTheModpack(t *testing.T) {
	t.Run("downloaded", func(t *testing.T) {
		w := newWorldWith(t, host{trusted + "/lib-1.jar": "lib 1", trusted + "/lib-2.jar": "lib 2"}, provider{knows: "lib 1"})
		w.importVersion([]packedFile{packed("mods/lib-1.jar", "lib 1", trusted+"/lib-1.jar")})
		w.recognize()
		w.apply(w.planUpdate(nextVersion(t, []packedFile{packed("mods/lib-2.jar", "lib 2", trusted+"/lib-2.jar")}), false))
		w.requireContent("mods/lib-2.jar", "lib 2")
		w.requireAbsent("mods/lib-1.jar")
	})
	t.Run("inside", func(t *testing.T) {
		w := newWorldWith(t, host{}, provider{knows: "lib 1"})
		w.importVersion(nil, entry{"overrides/mods/lib-1.jar", "lib 1"})
		w.recognize()
		w.apply(w.planUpdate(nextVersion(t, nil, entry{"overrides/mods/lib-2.jar", "lib 2"}), false))
		w.requireContent("mods/lib-2.jar", "lib 2")
		w.requireAbsent("mods/lib-1.jar")
	})
	t.Run("pinned", func(t *testing.T) {
		w := newWorldWith(t, host{}, provider{knows: "lib 1"})
		w.importVersion(nil, entry{"overrides/mods/lib.jar", "lib 1"})
		w.recognize()
		w.pin("lib")
		w.apply(w.planUpdate(nextVersion(t, nil, entry{"overrides/mods/lib.jar", "lib 2"}), true))
		w.requireContent("mods/lib.jar", "lib 1")
	})
}

func TestUndoBringsBackWholeRecords(t *testing.T) {
	address := trusted + "/project/map"
	files := host{address: "map 1", trusted + "/project/lib": "lib"}
	w := newWorldWith(t, files, provider{needs: map[string]string{"map": "lib"}})
	w.importVersion([]packedFile{packed("mods/map-1.jar", "map 1", address)})
	before := w.read("addons.conf")
	files[address] = "map 2"
	w.apply(w.planUpdate(nextVersion(t, []packedFile{packed("mods/map-2.jar", "map 2", address), project("lib", "lib.jar", "lib")}), false))
	w.undo()
	if after := w.read("addons.conf"); after != before {
		t.Errorf("records are\n%s\nwant\n%s", after, before)
	}
}

func (w world) read(path string) string {
	w.t.Helper()
	content, err := os.ReadFile(w.path(path))
	if err != nil {
		w.t.Fatal(err)
	}
	return string(content)
}

func TestLinksChangeWithTheFilesOfTheModpack(t *testing.T) {
	script, settings := entry{"overrides/kubejs/main.js", "script"}, entry{"overrides/config/video.txt", "video"}
	for name, test := range map[string]struct {
		before, after []entry
		want          bool
	}{
		"came":  {[]entry{settings}, []entry{settings, script}, true},
		"left":  {[]entry{settings, script}, []entry{settings}, true},
		"stays": {[]entry{settings, script}, []entry{script}, false},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, host{})
			w.importVersion(nil, test.before...)
			if got := w.planUpdate(nextVersion(t, nil, test.after...), false).ChangesLinks(); got != test.want {
				t.Errorf("changes links: %t", got)
			}
		})
	}
}

func TestModOfTheUserIsNotRepeated(t *testing.T) {
	w := newUpdatableWorld(t)
	w.write("mods/by-hand.jar", "new")
	w.apply(w.planUpdate(secondVersion(t), false))
	w.requireAbsent("mods/new.jar")
	w.requireContent("mods/by-hand.jar", "new")
}

func TestFileBecomesFolder(t *testing.T) {
	first, second := entry{"overrides/config/thing", "file"}, entry{"overrides/config/thing/inside.txt", "inside"}
	w := newWorld(t, host{})
	w.importVersion(nil, first)
	w.apply(w.planUpdate(nextVersion(t, nil, second), false))
	w.requireContent("config/thing/inside.txt", "inside")
	w.undo()
	w.requireContent("config/thing", "file")

	w.write("config/thing", "from the user")
	requireChanges(t, w.planUpdate(nextVersion(t, nil, second), false), "kept config/thing", "kept config/thing/inside.txt")

	w = newWorld(t, host{})
	w.importVersion(nil, second)
	requireChanges(t, w.planUpdate(nextVersion(t, nil, first), true), "kept config/thing", "removed config/thing/inside.txt")
}

func TestShaderKeepsTheSettingsOfTheUser(t *testing.T) {
	address := trusted + "/project/bsl"
	files := host{address: "bsl 1"}
	w := newWorld(t, files)
	w.importVersion([]packedFile{packed("shaderpacks/BSL_1.zip", "bsl 1", address)})
	w.write("shaderpacks/BSL_1.zip.txt", "from the user")
	files[address] = "bsl 2"
	w.apply(w.planUpdate(nextVersion(t, []packedFile{packed("shaderpacks/BSL_2.zip", "bsl 2", address)},
		entry{"overrides/shaderpacks/BSL_2.zip.txt", "from the modpack"}), false))
	w.requireContent("shaderpacks/BSL_2.zip.txt", "from the modpack")
	w.requireContent("shaderpacks/BSL_1.zip.txt", "from the user")
}

func requireDiskIgnoringCase(t *testing.T) {
	t.Helper()
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "File"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(directory, "file")); err != nil {
		t.Skip("this disk tells letter case apart")
	}
}

func TestNamesThatChangeOnlyInLetterCase(t *testing.T) {
	address := trusted + "/project/foo"
	files := host{address: "foo 1"}
	w := newWorld(t, files)
	w.importVersion([]packedFile{packed("mods/Foo.jar", "foo 1", address)},
		entry{"overrides/config/Same.txt", "same"}, entry{"overrides/config/Video.txt", "video 1"})
	files[address] = "foo 2"
	w.apply(w.planUpdate(nextVersion(t, []packedFile{packed("mods/foo.jar", "foo 2", address)},
		entry{"overrides/config/same.txt", "same"}, entry{"overrides/config/video.txt", "video 2"}), false))
	w.requireContent("mods/foo.jar", "foo 2")
	w.requireContent("config/same.txt", "same")
	w.requireContent("config/video.txt", "video 2")
	w.undo()
	w.requireContent("mods/Foo.jar", "foo 1")
	w.requireContent("config/Video.txt", "video 1")
}

func TestChoicesOfThePlayerInAnotherLetterCase(t *testing.T) {
	requireDiskIgnoringCase(t)
	w := newWorld(t, host{})
	w.importVersion(nil)
	w.write("options.txt", "from the user")
	w.apply(w.planUpdate(nextVersion(t, nil, entry{"overrides/OPTIONS.TXT", "from the modpack"}), true))
	w.requireContent("options.txt", "from the user")
}
