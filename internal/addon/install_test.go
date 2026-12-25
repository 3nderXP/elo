package addon_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

func TestInstallBringsDependencies(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "library", "library.jar", project("api"))
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("library"), project("api"))

	var names []string
	err := w.plan("sodium").Apply(t.Context(), func(progress addon.Progress) { names = append(names, progress.Name) })
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"SODIUM", "LIBRARY", "API", ""}; !slices.Equal(names, want) {
		t.Errorf("progress was %q, want %q", names, want)
	}
	w.requireStates("SODIUM managed", "LIBRARY managed", "API managed")
	w.requireNoLeftovers()
}

func TestDependencyMayBeOnlyARelease(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", addon.Dependency{ReleaseID: "api-1"})
	w.install("sodium")
	w.requireStates("SODIUM managed", "API managed")
}

func TestAddonsThatNeedEachOther(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "first", "first.jar", project("second"))
	w.catalog.publish(addon.Mod, "second", "second.jar", project("first"))
	w.install("first")
	w.requireStates("FIRST managed", "SECOND managed")
}

func TestCorruptDownloadChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
	w.catalog.corrupt = "api.jar"
	requireError[addon.CorruptDownloadError](t, w.plan("sodium").Apply(t.Context(), ignoreProgress))
	w.requireStates()
	w.requireNoLeftovers()
}

func TestInterruptedDownloadChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
	w.catalog.beforeDownload = func(address string) error {
		if address == "api.jar" {
			return context.Canceled
		}
		return nil
	}
	if err := w.plan("sodium").Apply(t.Context(), ignoreProgress); !errors.Is(err, context.Canceled) {
		t.Errorf("error is %v", err)
	}
	w.requireStates()
	w.requireNoLeftovers()
}

func TestInstallNeverOverwrites(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.write("mods/sodium.jar", "from the user")
	requireError[addon.CollisionError](t, w.plan("sodium").Apply(t.Context(), ignoreProgress))
	w.requireStates("sodium.jar external")
}

func TestFileThatAppearsDuringTheDownloadIsKept(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.catalog.beforeDownload = func(string) error {
		w.write("mods/sodium.jar", "from the user")
		return nil
	}
	requireError[addon.ChangedError](t, w.plan("sodium").Apply(t.Context(), ignoreProgress))
	w.requireStates("sodium.jar external")
}

func TestTwoAddonsWithTheSameFile(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "copy", "same.jar")
	w.catalog.publish(addon.Mod, "sodium", "same.jar", project("copy"))
	requireError[addon.CollisionError](t, w.plan("sodium").Apply(t.Context(), ignoreProgress))
}

func TestFileNamesCannotLeaveTheFolder(t *testing.T) {
	for _, name := range []string{"../evil.jar", "/evil.jar", `..\evil.jar`, "..", ".", "", "a\nb.jar", "c:evil.jar"} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.catalog.publish(addon.Mod, "evil", name)
			_, err := w.manager.PlanInstallation(t.Context(), addon.Order{Instance: pack, Addon: "evil"})
			requireError[addon.CorruptDownloadError](t, err)
		})
	}
}

func TestInstallRestoresAMissingFile(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.install("sodium")
	if err := os.Remove(w.path("mods/sodium.jar")); err != nil {
		t.Fatal(err)
	}
	w.requireStates("SODIUM missing")
	w.install("sodium")
	w.requireStates("SODIUM managed")
}

func TestInstallKeepsWhatIsManaged(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "api", "api.jar")
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar", project("api"))
	w.install("sodium")
	w.write("mods/api.jar", "changed by the user")
	w.install("api")
	w.requireStates("SODIUM managed", "API modified")

	// It was asked for now, so it is not an orphan anymore.
	w.remove("sodium")
	if cleanup, err := w.manager.PlanCleanup(pack); err != nil || len(cleanup.Orphans) != 0 {
		t.Errorf("orphans are %v, %v", cleanup.Orphans, err)
	}
}

func TestLoaderDependsOnTheType(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "mod", "mod.jar")
	w.catalog.publish(addon.ResourcePack, "textures", "textures.zip")
	w.catalog.publish(addon.Shader, "shader", "shader.zip", project("mod"), project("textures"))
	order := addon.Order{Instance: pack, Addon: "shader", Platform: addon.Iris}
	planned, err := w.manager.PlanInstallation(t.Context(), order)
	if err != nil {
		t.Fatal(err)
	}
	var loaders []string
	for _, needs := range w.catalog.needs {
		loaders = append(loaders, needs.Loader)
	}
	if want := []string{"iris", "fabric", "minecraft"}; !slices.Equal(loaders, want) {
		t.Errorf("loaders are %q, want %q", loaders, want)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"shaderpacks/shader.zip", "mods/mod.jar", "resourcepacks/textures.zip"} {
		if _, err := os.Stat(w.path(file)); err != nil {
			t.Error(err)
		}
	}
}

func TestOnlyShadersHaveAPlatform(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "mod", "mod.jar")
	w.catalog.publish(addon.Shader, "shader", "shader.zip")
	w.catalog.publish(addon.Modpack, "modpack", "modpack.mrpack")
	plan := func(id string, platform addon.Platform) error {
		_, err := w.manager.PlanInstallation(t.Context(), addon.Order{Instance: pack, Addon: id, Platform: platform})
		return err
	}
	requireError[addon.ShaderPlatformNeededError](t, plan("shader", ""))
	requireError[addon.PlatformNotAllowedError](t, plan("mod", addon.Iris))
	requireError[addon.UnsupportedTypeError](t, plan("modpack", ""))
	requireError[addon.ProjectNotFoundError](t, plan("nothing", ""))
}

func TestSearchUsesTheInstance(t *testing.T) {
	w := newWorld(t)
	for kind, want := range map[addon.Type]addon.Needs{
		addon.Mod:    {MinecraftVersion: "1.21.1", Loader: "fabric"},
		addon.Shader: {MinecraftVersion: "1.21.1"},
	} {
		if _, err := w.manager.Search(t.Context(), addon.Search{Type: kind, Instance: pack, Limit: 10}); err != nil {
			t.Fatal(err)
		}
		if got := w.catalog.query.Needs; got != want {
			t.Errorf("a %s needs %+v, want %+v", kind, got, want)
		}
	}
	for _, limit := range []int{0, 101} {
		_, err := w.manager.Search(t.Context(), addon.Search{Limit: limit})
		requireError[addon.InvalidLimitError](t, err)
	}
}

func TestVanillaDoesNotLoadMods(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "sodium", "sodium.jar")
	w.catalog.publish(addon.ResourcePack, "faithful", "faithful.zip")
	if err := instance.NewLibrary(w.home, time.Now).Create("plain", "1.21.1", instance.Vanilla); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		target instance.Name
		addon  string
		want   bool
	}{{"plain", "sodium", true}, {"plain", "faithful", false}, {pack, "sodium", false}} {
		planned, err := w.manager.PlanInstallation(t.Context(), addon.Order{Instance: test.target, Addon: test.addon})
		if err != nil {
			t.Fatal(err)
		}
		if got := planned.LacksLoader(); got != test.want {
			t.Errorf("%s in %s: lacks a loader = %v", test.addon, test.target, got)
		}
	}
}

func TestInstallManagesTheVerySameFile(t *testing.T) {
	w := newWorld(t)
	api := w.release("api", "1", "")
	w.release("sodium", "1", "", project("api"))
	w.write("mods/api-1.jar", w.catalog.contents[api.File.Address])
	planned := w.plan("sodium")
	if len(planned.Steps) != 2 || planned.Steps[1].Action != addon.Reuse || len(planned.Problems) > 0 {
		t.Errorf("planned %+v with %+v", planned.Steps, planned.Problems)
	}
	w.apply(planned.Plan)
	w.requireStates("SODIUM managed", "API managed")
	if removal, err := w.manager.PlanRemoval(pack, "", "sodium"); err != nil || len(removal.Unused) > 0 {
		t.Errorf("the file of the user would leave: %v, %v", removal.Unused, err)
	}
}
