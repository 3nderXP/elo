package modpack_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modpack"
)

func TestImportCreatesACompleteInstance(t *testing.T) {
	w := newWorld(t, host{
		trusted + "/project/sodium": "sodium",
		trusted + "/textures.zip":   "textures",
		trusted + "/tags.json":      "tags",
	})
	path := archive(t, validIndex(
		packed("mods/sodium.jar", "sodium", trusted+"/missing.jar", trusted+"/project/sodium"),
		packed("resourcepacks/textures.zip", "textures", trusted+"/textures.zip").with("env", onClient("optional")),
		packed("data/tags.json", "tags", trusted+"/tags.json"),
		packed("mods/server.jar", "server", trusted+"/server.jar").with("env", onClient("unsupported")),
	),
		entry{"client-overrides/config/video.txt", "client"},
		entry{"overrides/config/video.txt", "base"},
		entry{"overrides/options.txt", "options"},
		entry{"overrides/kubejs/data/tags/a,b.json", "a"},
		entry{"overrides/kubejs/startup_scripts/main.js", "script"},
		entry{"overrides/versions/1.21.1/game.jar", "ignored"},
		entry{"overrides/instance.conf", "ignored"},
		entry{"server-overrides/config/server.txt", "server"},
	)
	pack := w.open(path)
	if pack.OptionalFiles() != 1 || !pack.HasServerFiles || !slices.Equal(pack.Ignored, []string{"versions", "instance.conf"}) {
		t.Errorf("pack is %+v", pack)
	}
	if err := w.importPack(path); err != nil {
		t.Fatal(err)
	}
	w.requireContent("mods/sodium.jar", "sodium")
	w.requireContent("resourcepacks/textures.zip", "textures")
	w.requireContent("data/tags.json", "tags")
	w.requireContent("config/video.txt", "client")
	w.requireAbsent("mods/server.jar")
	w.requireContent("options.txt", "options")
	w.requireContent("kubejs/startup_scripts/main.js", "script")
	w.requireAbsent("versions")
	w.requireAbsent("config/server.txt")
	w.requireNoLeftovers()

	created, err := w.library.Find(adventure)
	if err != nil || created.MinecraftVersion != "1.21.1" || created.Loader != "fabric" {
		t.Errorf("instance is %+v, %v", created, err)
	}
	want := []string{"data", "options.txt", "kubejs"}
	if extras, err := w.library.ManagedPaths(adventure); err != nil || !slices.Equal(extras, want) {
		t.Errorf("extra paths are %q, %v", extras, err)
	}
	installed, err := w.addons.List(adventure)
	if err != nil || len(installed) != 2 {
		t.Fatalf("addons are %+v, %v", installed, err)
	}
	for _, found := range installed {
		if found.State != addon.Managed {
			t.Errorf("%s is %s", found.Name, found.State)
		}
	}
}

func TestWrongContentIsRefused(t *testing.T) {
	address := trusted + "/mod.jar"
	for name, file := range map[string]packedFile{
		"hash":              packed("mods/mod.jar", "other", address),
		"longer than said":  packed("mods/mod.jar", "content", address).with("fileSize", 3),
		"shorter than said": packed("mods/mod.jar", "content", address).with("fileSize", 300),
		"missing":           packed("mods/mod.jar", "content", trusted+"/missing.jar"),
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, host{address: "content"})
			requireError[modpack.CorruptFileError](t, w.importPack(archive(t, validIndex(file))))
			w.requireAbsent("")
			w.requireNoLeftovers()
		})
	}
}

func TestInstallationKeepsWhatIsThereAndBringsTheRest(t *testing.T) {
	w := newWorld(t, host{trusted + "/other.jar": "other", trusted + "/project/sodium": "new sodium"})
	w.create("1.21.1", "fabric")
	w.write("mods/mod.jar", "mine")
	w.write("mods/same.jar", "same")
	w.write("mods/renamed.jar", "renamed")
	w.write("config/video.txt", "my choice")
	w.manage("modrinth:sodium", "mods/old-sodium.jar", "old sodium")
	planned, err := w.manager.PlanInstallation(adventure, w.open(archive(t, validIndex(
		packed("mods/mod.jar", "content", trusted+"/mod.jar"),
		packed("mods/same.jar", "same", trusted+"/project/same"),
		packed("mods/original-name.jar", "renamed", trusted+"/project/renamed"),
		packed("mods/new-sodium.jar", "new sodium", trusted+"/project/sodium"),
		packed("mods/other.jar", "other", trusted+"/other.jar"),
	), entry{"overrides/config/video.txt", "theirs"}, entry{"overrides/config/audio.txt", "theirs"})))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"mod.jar", "sodium", "config/video.txt"}; planned.IsEmpty || !slices.Equal(planned.Kept(), want) || planned.Downloads() != 1 {
		t.Errorf("keeps %q and downloads %d; want %q", planned.Kept(), planned.Downloads(), want)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}
	w.requireContent("mods/mod.jar", "mine")
	w.requireContent("mods/old-sodium.jar", "old sodium")
	w.requireContent("config/video.txt", "my choice")
	w.requireContent("mods/other.jar", "other")
	w.requireContent("config/audio.txt", "theirs")
	w.requireAbsent("mods/new-sodium.jar")
	w.requireAbsent("mods/original-name.jar")
	w.requireNoLeftovers()
	origins := map[string]addon.Origin{"mods/same.jar": addon.Chosen, "mods/renamed.jar": addon.Chosen, "mods/old-sodium.jar": addon.Chosen, "mods/other.jar": addon.FromModpack, "mods/mod.jar": ""}
	installed, err := w.addons.List(adventure)
	if err != nil || len(installed) != len(origins) {
		t.Errorf("addons are %+v, %v", installed, err)
	}
	for _, found := range installed {
		if found.Origin != origins[found.File.String()] {
			t.Errorf("%s came from %q", found.File, found.Origin)
		}
	}
}

func TestInstallationBringsBackAMissingAddon(t *testing.T) {
	w := newWorld(t, host{trusted + "/project/sodium": "new sodium"})
	w.create("1.21.1", "fabric")
	w.write("mods/mine.jar", "mine")
	w.manage("modrinth:sodium", "mods/old-sodium.jar", "old sodium")
	if err := os.Remove(w.path("mods/old-sodium.jar")); err != nil {
		t.Fatal(err)
	}
	pack := w.open(archive(t, validIndex(packed("mods/new-sodium.jar", "new sodium", trusted+"/project/sodium"))))
	planned, err := w.manager.PlanInstallation(adventure, pack)
	if err != nil {
		t.Fatal(err)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}
	w.requireContent("mods/new-sodium.jar", "new sodium")
	installed, err := w.addons.List(adventure)
	if err != nil || len(installed) != 2 || installed[0].State != addon.Managed || installed[0].Origin != addon.Chosen {
		t.Errorf("addons are %+v, %v", installed, err)
	}
}

func TestInstallationNeverMixesWorlds(t *testing.T) {
	w := newWorld(t, host{})
	w.create("1.21.1", "fabric")
	if err := os.MkdirAll(w.path("saves/Spawn"), 0o755); err != nil {
		t.Fatal(err)
	}
	w.write("saves/Spawn/level.dat", "mine")
	planned, err := w.manager.PlanInstallation(adventure, w.open(archive(t, validIndex(),
		entry{"overrides/saves/Spawn/level.dat", "theirs"}, entry{"overrides/saves/Spawn/region/a.mca", "theirs"},
		entry{"overrides/saves/Lobby/level.dat", "theirs"})))
	if err != nil {
		t.Fatal(err)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(planned.Kept(), []string{"saves/Spawn"}) {
		t.Errorf("keeps %q", planned.Kept())
	}
	w.requireContent("saves/Spawn/level.dat", "mine")
	w.requireAbsent("saves/Spawn/region")
	w.requireContent("saves/Lobby/level.dat", "theirs")
}

func TestModpackTellsWhatAnInstanceIsFor(t *testing.T) {
	w := newWorld(t, host{trusted + "/a.jar": "a"})
	w.create("unknown", "fabric")
	w.write("mods/mine.jar", "mine")
	planned, err := w.manager.PlanInstallation(adventure, w.open(archive(t, validIndex(packed("mods/a.jar", "a", trusted+"/a.jar")))))
	if err == nil {
		err = planned.Apply(t.Context(), ignoreProgress)
	}
	if err != nil {
		t.Fatal(err)
	}
	found, err := w.library.Find(adventure)
	if want := planned.Pack.Target; err != nil || found.Target() != want {
		t.Errorf("the instance is for %v, %v, want %v", found.Target(), err, want)
	}
}

func TestInstanceIsCheckedAgainBeforeTheChange(t *testing.T) {
	w := newWorld(t, host{trusted + "/a.jar": "a", trusted + "/b.jar": "b"})
	w.create("unknown", "unknown")
	pack := w.open(archive(t, validIndex(
		packed("mods/a.jar", "a", trusted+"/a.jar"), packed("mods/b.jar", "b", trusted+"/b.jar"))))
	planned, err := w.manager.PlanInstallation(adventure, pack)
	if err != nil {
		t.Fatal(err)
	}
	w.write("mods/b.jar", "mine")
	requireError[modpack.ChangedError](t, planned.Apply(t.Context(), ignoreProgress))
	w.requireContent("mods/b.jar", "mine")
	w.requireAbsent("mods/a.jar")
	w.requireNoLeftovers()
}

func TestFailureTakesBackWhatWasMoved(t *testing.T) {
	w := newWorld(t, host{trusted + "/a.jar": "a", trusted + "/b.zip": "b"})
	w.create("1.21.1", "fabric")
	pack := w.open(archive(t, validIndex(
		packed("mods/a.jar", "a", trusted+"/a.jar"), packed("shaderpacks/b.zip", "b", trusted+"/b.zip"))))
	if err := os.Remove(w.path("shaderpacks")); err != nil {
		t.Fatal(err)
	}
	planned, err := w.manager.PlanInstallation(adventure, pack)
	if err != nil {
		t.Fatal(err)
	}
	// Links are followed by the check, but nothing can be created through a broken one.
	if err := os.Symlink(w.path("nowhere/at-all"), w.path("shaderpacks")); err != nil {
		t.Skip(err)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err == nil {
		t.Fatal("the installation should fail")
	}
	w.requireAbsent("mods/a.jar")
}

func TestFirstContentDecidesTheTarget(t *testing.T) {
	w := newWorld(t, host{trusted + "/a.jar": "a"})
	w.create("1.20.1", "forge")
	path := archive(t, validIndex(packed("mods/a.jar", "a", trusted+"/a.jar")))
	planned, err := w.manager.PlanInstallation(adventure, w.open(path))
	if err != nil {
		t.Fatal(err)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}
	if found, err := w.library.Find(adventure); err != nil || found.MinecraftVersion != "1.21.1" || found.Loader != "fabric" {
		t.Errorf("instance is %+v, %v", found, err)
	}
}

func TestInstanceWithContentMustBeForTheSameGame(t *testing.T) {
	w := newWorld(t, host{})
	w.create("1.20.1", "forge")
	w.write("mods/mine.jar", "mine")
	_, err := w.manager.PlanInstallation(adventure, w.open(archive(t, validIndex())))
	requireError[modpack.IncompatibleError](t, err)
}

func TestCancelledImportCreatesNothing(t *testing.T) {
	w := newWorld(t, host{trusted + "/a.jar": "a"})
	pack := w.open(archive(t, validIndex(packed("mods/a.jar", "a", trusted+"/a.jar"))))
	planned, err := w.manager.PlanImport(adventure, pack)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := planned.Apply(ctx, ignoreProgress); !errors.Is(err, context.Canceled) {
		t.Errorf("error is %v", err)
	}
	w.requireAbsent("")
	w.requireNoLeftovers()
}

func TestProjectComesFromTheAddressThatWorked(t *testing.T) {
	w := newWorld(t, host{trusted + "/a.jar": "a"})
	path := archive(t, validIndex(packed("mods/a.jar", "a", trusted+"/project/missing", trusted+"/a.jar")))
	if err := w.importPack(path); err != nil {
		t.Fatal(err)
	}
	installed, err := w.addons.List(adventure)
	if err != nil || len(installed) != 1 || !strings.HasPrefix(string(installed[0].Key), "local:") {
		t.Errorf("addons are %+v, %v", installed, err)
	}
}

func TestFileInThePlaceOfAFolderStays(t *testing.T) {
	w := newWorld(t, host{})
	w.create("1.21.1", "fabric")
	w.write("config/video", "mine")
	pack := w.open(archive(t, validIndex(), entry{"overrides/config/video/a.txt", "a"}, entry{"overrides/config/b.txt", "b"}))
	planned, err := w.manager.PlanInstallation(adventure, pack)
	if err != nil {
		t.Fatal(err)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}
	w.requireContent("config/video", "mine")
	w.requireContent("config/b.txt", "b")
}

func TestFailureLeavesNoFolders(t *testing.T) {
	w := newWorld(t, host{trusted + "/b.zip": "b"})
	w.create("1.21.1", "fabric")
	if err := os.Remove(w.path("shaderpacks")); err != nil {
		t.Fatal(err)
	}
	pack := w.open(archive(t, validIndex(packed("shaderpacks/b.zip", "b", trusted+"/b.zip")),
		entry{"overrides/config/deep/er/a.txt", "a"}))
	planned, err := w.manager.PlanInstallation(adventure, pack)
	if err != nil {
		t.Fatal(err)
	}
	w.write("shaderpacks", "a file")
	if err := planned.Apply(t.Context(), ignoreProgress); err == nil {
		t.Fatal("the installation should fail")
	}
	w.requireAbsent("config/deep")
}
