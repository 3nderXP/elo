package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/loader"
)

// fabricService has one release for every version of the game.
type fabricService struct {
	failure        error
	whilePreparing func()
}

func (f *fabricService) Releases(context.Context, instance.MinecraftVersion) ([]loader.Release, error) {
	return []loader.Release{{Version: "0.20.1", IsStable: true}}, f.failure
}

func (f *fabricService) Prepare(_ context.Context, wanted loader.Wanted, folder string, _ func(loader.Stage)) error {
	if f.whilePreparing != nil {
		f.whilePreparing()
	}
	game := string(wanted.Target.Version)
	return errors.Join(f.failure, loader.WriteVersion(folder, "fabric", []byte(`{"id":"fabric-loader-`+wanted.Release+`-`+game+`",
		"inheritsFrom":"`+game+`","mainClass":"Knot","libraries":[{"name":"net.fabricmc:fabric-loader:`+wanted.Release+`"}]}`)))
}

func TestPlayInstallsTheLoaderInTheSameAnswer(t *testing.T) {
	u := newUserWith(t, "first")
	listed := official
	listed.ListsInstallations = true
	u.computer.installed = []launcher.Launcher{listed}
	if err := os.WriteFile(filepath.Join(u.minecraft, "launcher_profiles.json"), []byte(`{"profiles":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	u.press("enter", "p")
	u.mustShow("Activate 'first'?", "not have Fabric for Minecraft 1.21.1", "If the launcher is open, close it", "choose fabric-loader-1.21.1")
	if len(loader.Installed(u.minecraft)) > 0 {
		t.Fatal("it was installed before the answer")
	}
	u.press("enter")
	if installed := loader.Installed(u.minecraft); len(installed) != 1 || u.active() != "first" || len(u.computer.opened) != 1 {
		t.Fatalf("installed: %v, active: %q, opened: %v", installed, u.active(), u.computer.opened)
	}
	u.press("p")
	u.mustShow("Minecraft 1.21.1 with Fabric and start the game", "If it is not in the list")
}

func TestALoaderThatCannotBeInstalledChangesNothing(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed, u.fabric.failure = []launcher.Launcher{legacy}, errors.New("no internet")
	u.press("enter", "p", "enter")
	u.mustShow("Fabric was not installed. no internet", "To play anyway, activate the instance")
	if u.active() != "" || len(u.computer.opened) > 0 {
		t.Errorf("active: %q, opened: %v", u.active(), u.computer.opened)
	}
}

func TestCancellingTheLoaderActivatesNothing(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{legacy}
	u.fabric.whilePreparing = func() { u.app.run.work.cancel() }
	u.press("enter", "p", "enter")
	if u.active() != "" || len(u.computer.opened) > 0 {
		t.Errorf("active: %q, opened: %v", u.active(), u.computer.opened)
	}
}
