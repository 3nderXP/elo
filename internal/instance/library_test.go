package instance

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

var creationTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("UTC-3", -3*60*60))

func newLibrary(t *testing.T) (Library, storage.Home) {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return NewLibrary(home, func() time.Time { return creationTime }), home
}

func create(t *testing.T, library Library, name Name) {
	t.Helper()
	if err := library.Create(name, "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
}

func TestParseName(t *testing.T) {
	for _, valid := range []string{"alpha", "Fabric-1_21", "7"} {
		if _, err := ParseName(valid); err != nil {
			t.Errorf("%q was refused: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", ".", "..", "../escape", "a/b", `a\b`, "two words", "a\n", "ação"} {
		if _, err := ParseName(invalid); err == nil {
			t.Errorf("%q was accepted", invalid)
		}
	}
}

func TestCreateWritesTheMetadataAndFolders(t *testing.T) {
	library, home := newLibrary(t)
	create(t, library, "alpha")

	directory := home.InstanceDirectory("alpha")
	got, err := os.ReadFile(filepath.Join(directory, metadataFile))
	if err != nil {
		t.Fatal(err)
	}
	want := "INSTANCE_NAME=alpha\nMINECRAFT_VERSION=1.21.1\nLOADER=fabric\nCREATED_AT=2026-01-02T06:04:05Z\nNOTES=\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, folder := range contentFolders {
		if _, err := os.Stat(filepath.Join(directory, folder)); err != nil {
			t.Error(err)
		}
	}
}

func TestCreateNeverChangesAnExistingInstance(t *testing.T) {
	library, home := newLibrary(t)
	create(t, library, "alpha")
	world := filepath.Join(home.InstanceDirectory("alpha"), "saves", "world")
	if err := os.WriteFile(world, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	err := library.Create("alpha", UnknownVersion, Vanilla)
	if _, refused := errors.AsType[AlreadyExistsError](err); !refused {
		t.Errorf("got %v, want AlreadyExistsError", err)
	}
	if _, err := os.Stat(world); err != nil {
		t.Error(err)
	}
}

func TestCreateLeavesNothingWhenAValueIsInvalid(t *testing.T) {
	library, home := newLibrary(t)
	if err := library.Create("alpha", "1.21\nLOADER=x", Vanilla); err == nil {
		t.Fatal("a version with a newline was accepted")
	}
	if _, err := os.Stat(home.InstanceDirectory("alpha")); err == nil {
		t.Error("a refused creation left a directory")
	}
}

func TestListReadsWhatIsOnDisk(t *testing.T) {
	library, home := newLibrary(t)
	create(t, library, "beta")
	create(t, library, "alpha")
	activate(t, home, "beta")
	for _, directory := range []string{"without-metadata", ".elo-mrpack-staging"} {
		if err := os.Mkdir(home.InstanceDirectory(directory), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(home.InstanceDirectory("file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := library.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []Instance{
		{Name: "alpha", MinecraftVersion: "1.21.1", Loader: "fabric"},
		{Name: "beta", MinecraftVersion: "1.21.1", Loader: "fabric", Active: true},
		{Name: "without-metadata"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestRemovalChangesNothingUntilApplied(t *testing.T) {
	library, home := newLibrary(t)
	create(t, library, "alpha")
	create(t, library, "beta")
	cache := home.AddonCacheDirectory("alpha")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}

	removal, err := library.PlanRemoval("alpha")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(home.InstanceDirectory("alpha")); err != nil {
		t.Fatal("planning removed the instance")
	}
	if err := removal.Apply(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{home.InstanceDirectory("alpha"), cache} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s still exists", path)
		}
	}
	if _, err := os.Stat(home.InstanceDirectory("beta")); err != nil {
		t.Error("another instance was removed")
	}
}

func TestRemovalRefusesTheActiveInstance(t *testing.T) {
	library, home := newLibrary(t)
	create(t, library, "alpha")
	activate(t, home, "alpha")
	_, err := library.PlanRemoval("alpha")
	if _, refused := errors.AsType[ActiveError](err); !refused {
		t.Errorf("got %v, want ActiveError", err)
	}
}

func TestRemovalRefusesAMissingInstance(t *testing.T) {
	library, _ := newLibrary(t)
	_, err := library.PlanRemoval("alpha")
	if _, refused := errors.AsType[NotFoundError](err); !refused {
		t.Errorf("got %v, want NotFoundError", err)
	}
}

func activate(t *testing.T, home storage.Home, name string) {
	t.Helper()
	config, err := storage.ReadDocument(home.ConfigFile())
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(config.Set("ACTIVE_INSTANCE", name), config.Write(home.ConfigFile())); err != nil {
		t.Fatal(err)
	}
}
