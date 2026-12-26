package replica

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

type place struct {
	*testing.T
	home      storage.Home
	minecraft string
	library   instance.Library
	links     link.Manager
	manager   Manager
}

func newPlace(t *testing.T) place {
	t.Helper()
	home, minecraft := storage.Home(filepath.Join(t.TempDir(), "elo")), t.TempDir()
	if _, err := settings.Initialize(home, minecraft); err != nil {
		t.Fatal(err)
	}
	library := instance.NewLibrary(home, time.Now)
	links := link.NewManager(home, library, platform.Files{})
	return place{t, home, minecraft, library, links, NewManager(home, library, links, platform.Files{})}
}

func (p place) must(err error) {
	p.Helper()
	if err != nil {
		p.Fatal(err)
	}
}

func (p place) put(directory, path, content string) {
	p.Helper()
	target := filepath.Join(directory, filepath.FromSlash(path))
	p.must(os.MkdirAll(filepath.Dir(target), 0o755))
	p.must(os.WriteFile(target, []byte(content), 0o644))
}

func (p place) requireContent(directory, path, want string) {
	p.Helper()
	content, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(path)))
	if err != nil || string(content) != want {
		p.Errorf("%s has %q, %v, want %q", path, content, err, want)
	}
}

func (p place) requireMissing(directory, path string) {
	p.Helper()
	if _, err := os.Lstat(filepath.Join(directory, path)); err == nil {
		p.Errorf("%s exists", path)
	}
}

func (p place) instance(name string) string { return p.home.InstanceDirectory(name) }

func (p place) activate(name instance.Name) {
	p.Helper()
	activation, err := p.links.PlanActivation(name, link.Backup)
	p.must(err)
	p.must(activation.Apply())
}

func apply(planned Replica, err error) error {
	if err != nil {
		return err
	}
	return planned.Apply(context.Background(), func(addon.Progress) {})
}

func (p place) fillMinecraft() {
	p.Helper()
	p.put(p.minecraft, "mods/a.jar", "mod")
	p.put(p.minecraft, "saves/world/level.dat", "world")
	p.put(p.minecraft, "options.txt", "mine")
	p.put(p.minecraft, "xaero/map", "map")
	p.put(p.minecraft, "strange/data", "unknown")
	p.put(p.minecraft, "screenshots/a.png", "picture")
	p.put(p.minecraft, "launcher_accounts.json", "secret")
	p.put(p.minecraft, "logs/latest.log", "[07:20:25] [main/INFO]: Loading Minecraft 1.21.1 with Fabric Loader 0.16.5\n")
}

func TestFoundTellsEverythingBeforeTheCopy(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	found, err := p.manager.FindInMinecraft()
	p.must(err)
	items := []Item{{"mods", 1, 3}, {"saves", 1, 5}, {"options.txt", 1, 4}, {"xaero", 1, 3}}
	requireEqual(t, found.Items, items)
	requireEqual(t, found.Unknown, []Item{{"strange", 1, 7}})
	requireEqual(t, found.Shared, []string{"screenshots"})
	if want := (instance.Target{Version: "1.21.1", Loader: "fabric"}); found.Target != want {
		t.Errorf("detected %v", found.Target)
	}
}

func requireEqual[E comparable](t *testing.T, got, want []E) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got[i], want[i])
		}
	}
}

func TestCopyOfMinecraftLeavesTheOriginals(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	target := instance.Target{Version: "1.21.1", Loader: "fabric"}
	p.must(apply(p.manager.PlanFromMinecraft(Choice{Name: "mine", Target: target})))

	p.put(p.instance("mine"), "saves/world/level.dat", "played")
	p.requireContent(p.minecraft, "saves/world/level.dat", "world")
	p.requireContent(p.instance("mine"), "mods/a.jar", "mod")
	p.requireContent(p.instance("mine"), "options.txt", "mine")
	for _, path := range []string{"strange", "screenshots", "launcher_accounts.json", "logs"} {
		p.requireMissing(p.instance("mine"), path)
	}
	made, err := p.library.Find("mine")
	if err != nil || made.Target() != target {
		t.Errorf("made %+v, %v", made, err)
	}
}

func TestIncludedUnknownFilesBelongToTheInstance(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	p.must(apply(p.manager.PlanFromMinecraft(Choice{Name: "mine", IncludesUnknown: true})))
	p.activate("mine")
	p.put(p.minecraft, "strange/data", "changed")
	p.requireContent(p.instance("mine"), "strange/data", "changed")
	reset, err := p.links.PlanReset()
	p.must(err)
	p.must(reset.Apply())
	p.requireContent(p.minecraft, "strange/data", "unknown")
}

func TestLinksBecomeSeparateFiles(t *testing.T) {
	p := newPlace(t)
	elsewhere := t.TempDir()
	p.put(elsewhere, "level.dat", "world")
	p.must(os.MkdirAll(filepath.Join(p.minecraft, "saves"), 0o755))
	p.must(os.Symlink(elsewhere, filepath.Join(p.minecraft, "saves", "world")))
	p.must(os.Symlink(p.minecraft, filepath.Join(p.minecraft, "saves", "loop")))
	p.must(os.Symlink("missing", filepath.Join(p.minecraft, "saves", "broken")))
	p.must(apply(p.manager.PlanFromMinecraft(Choice{Name: "mine"})))
	p.put(p.instance("mine"), "saves/world/level.dat", "played")
	p.requireContent(elsewhere, "level.dat", "world")
}

func TestMinecraftOfAnInstanceIsNotCopied(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	p.must(p.library.Create("other", "1.21.1", "fabric"))
	planned, err := p.manager.PlanFromMinecraft(Choice{Name: "mine"})
	p.must(err)
	p.activate("other")
	if _, inUse := errors.AsType[InUseError](apply(planned, nil)); !inUse {
		t.Error("copied the files of the active instance")
	}
	p.requireMissing(p.instance("mine"), "")
}

func TestEmptyMinecraftIsRefused(t *testing.T) {
	p := newPlace(t)
	_, err := p.manager.FindInMinecraft()
	if _, isEmpty := errors.AsType[NothingFoundError](err); !isEmpty {
		t.Errorf("got %v", err)
	}
}

func TestCancelledCopyLeavesNothing(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	planned, err := p.manager.PlanFromMinecraft(Choice{Name: "mine"})
	p.must(err)
	ctx, cancel := context.WithCancel(context.Background())
	if err := planned.Apply(ctx, func(addon.Progress) { cancel() }); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	p.requireEmptyLibrary()
}

func (p place) requireEmptyLibrary() {
	p.Helper()
	entries, err := os.ReadDir(p.home.InstancesDirectory())
	if err != nil || len(entries) > 0 {
		p.Errorf("left %v, %v", entries, err)
	}
}

func TestFileThatChangesDuringTheCopyIsRefused(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	planned, err := p.manager.PlanFromMinecraft(Choice{Name: "mine"})
	p.must(err)
	err = planned.Apply(context.Background(), func(addon.Progress) {
		p.put(p.minecraft, "saves/world/level.dat", "saved by the game")
	})
	if _, changed := errors.AsType[link.ChangedError](err); !changed {
		t.Errorf("got %v", err)
	}
	p.requireEmptyLibrary()
}

func TestAbandonedCopiesAreDeleted(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	p.put(p.instance(stagingPrefix+"old"), "mods/a.jar", "half")
	p.must(apply(p.manager.PlanFromMinecraft(Choice{Name: "mine"})))
	p.requireMissing(p.home.InstancesDirectory(), stagingPrefix+"old")
}

func TestDuplicateHasEverythingOfTheOriginal(t *testing.T) {
	p := newPlace(t)
	p.must(p.library.Create("first", "1.21.1", "fabric"))
	p.put(p.instance("first"), "mods/a.jar", "mod")
	p.put(p.instance("first"), "addons.conf", "records")
	p.put(p.instance("first"), "icon.png", "icon")
	p.put(p.instance("first"), ".elo-modpack.json", "brought")
	p.put(p.instance("first"), "options.txt.previous", "old")
	p.must(apply(p.manager.PlanDuplicate("first", "second")))

	p.put(p.instance("second"), "mods/a.jar", "changed")
	p.requireContent(p.instance("first"), "mods/a.jar", "mod")
	p.requireContent(p.instance("second"), "addons.conf", "records")
	p.requireContent(p.instance("second"), "icon.png", "icon")
	p.requireContent(p.instance("second"), ".elo-modpack.json", "brought")
	p.requireMissing(p.instance("second"), "options.txt.previous")
	made, err := p.library.Find("second")
	if want := (instance.Instance{Name: "second", MinecraftVersion: "1.21.1", Loader: "fabric", CreatedAt: made.CreatedAt}); err != nil || made != want {
		t.Errorf("made %+v, %v", made, err)
	}
	metadata, err := storage.ReadDocument(p.library.MetadataFile("second"))
	if err != nil || metadata.Value("INSTANCE_NAME") != "second" {
		t.Errorf("recorded %q, %v", metadata.Value("INSTANCE_NAME"), err)
	}
}

func TestDuplicateOfTheActiveInstanceHasTheNewestFiles(t *testing.T) {
	p := newPlace(t)
	p.must(p.library.Create("first", "1.21.1", "fabric"))
	p.put(p.instance("first"), "servers.dat", "old")
	p.activate("first")
	p.must(os.Remove(filepath.Join(p.minecraft, "servers.dat")))
	p.put(p.minecraft, "servers.dat", "saved by the game")
	p.put(p.minecraft, "xaero/map", "made by a mod")
	p.must(apply(p.manager.PlanDuplicate("first", "second")))
	p.requireContent(p.instance("second"), "servers.dat", "saved by the game")
	p.requireContent(p.instance("second"), "xaero/map", "made by a mod")
	p.requireContent(p.minecraft, "xaero/map", "made by a mod")
}

func TestNameInUseIsRefused(t *testing.T) {
	p := newPlace(t)
	p.fillMinecraft()
	p.must(p.library.Create("taken", "", ""))
	_, fromMinecraft := p.manager.PlanFromMinecraft(Choice{Name: "taken"})
	_, duplicate := p.manager.PlanDuplicate("taken", "taken")
	for _, err := range []error{fromMinecraft, duplicate} {
		if _, exists := errors.AsType[instance.AlreadyExistsError](err); !exists {
			t.Errorf("got %v", err)
		}
	}
}
