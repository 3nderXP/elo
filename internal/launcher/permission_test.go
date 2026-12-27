package launcher

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

func TestAsksOnlyForTheFolderOfTheInstances(t *testing.T) {
	home := newHome(t)
	sandboxed := prism
	sandboxed.Flatpak = "org.prismlauncher.PrismLauncher"
	system := computer{hidden: map[string]bool{home.InstancesDirectory(): true}}
	manager := NewManager(home, system, freeLock{})
	if manager.MissingPermission(prism).IsMissing() {
		t.Error("a launcher without a sandbox needs no permission")
	}
	missing := manager.MissingPermission(sandboxed)
	if missing.Folder != home.InstancesDirectory() {
		t.Fatalf("got %+v", missing)
	}
	if err := manager.Grant(missing); err != nil || manager.MissingPermission(sandboxed).IsMissing() {
		t.Errorf("got %v, and the instances may still be hidden", err)
	}
}

func TestTellsWhenThePermissionDidNotWork(t *testing.T) {
	home := newHome(t)
	sandboxed := prism
	sandboxed.Flatpak = "org.prismlauncher.PrismLauncher"
	broken := errors.New("exit status 1")
	for name, system := range map[string]computer{
		"the command fails":        {failure: broken},
		"another rule still hides": {isStubborn: true},
	} {
		system.hidden = map[string]bool{home.InstancesDirectory(): true}
		manager := NewManager(home, system, freeLock{})
		missing := manager.MissingPermission(sandboxed)
		err := manager.Grant(missing)
		hidden, isHidden := errors.AsType[HiddenInstancesError](err)
		if !isHidden || hidden.Command != missing.Command || !errors.Is(err, system.failure) && system.failure != nil {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestTellsTheProfileOfTheFolderInUse(t *testing.T) {
	minecraft := t.TempDir()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, minecraft); err != nil {
		t.Fatal(err)
	}
	current, _ := settings.Load(home)
	inUse, _ := current.MinecraftDirectory()
	manager := NewManager(home, computer{folders: []Folder{{Path: "/other", Profile: "other"}, {Path: inUse, Profile: "mine"}}}, freeLock{})
	if got := manager.ProfileOf(prism); got != "mine" {
		t.Errorf("got %q", got)
	}
	if got := manager.ProfileOf(legacy); got != "" {
		t.Errorf("got %q for a launcher without profiles", got)
	}
}
