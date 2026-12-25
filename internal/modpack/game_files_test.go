package modpack_test

import (
	"os"
	"testing"
)

func (w world) installOver(path string) {
	w.t.Helper()
	planned, err := w.manager.PlanInstallation(adventure, w.open(path))
	if err == nil {
		err = planned.Apply(w.t.Context(), ignoreProgress)
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func TestModpackBringsItsChoicesToAnEmptyInstance(t *testing.T) {
	w := newWorld(t, host{})
	w.create("1.21.1", "fabric")
	w.write("options.txt", "mine")
	w.installOver(archive(t, validIndex(), entry{"overrides/options.txt", "of the modpack"}))
	w.requireContent("options.txt", "of the modpack")
	w.requireContent("options.txt.previous", "mine")
}

func TestModpackKeepsTheChoicesOfAnInstanceInUse(t *testing.T) {
	w := newWorld(t, host{})
	w.create("1.21.1", "fabric")
	w.write("mods/mine.jar", "mine")
	w.write("options.txt", "mine")
	w.installOver(archive(t, validIndex(),
		entry{"overrides/options.txt", "of the modpack"}, entry{"overrides/config/a.txt", "a"}))
	w.requireContent("options.txt", "mine")
	w.requireContent("config/a.txt", "a")
	w.requireAbsent("options.txt.previous")
}

func TestFailedModpackGivesTheChoicesBack(t *testing.T) {
	w := newWorld(t, host{})
	w.create("1.21.1", "fabric")
	w.write("options.txt", "mine")
	planned, err := w.manager.PlanInstallation(adventure, w.open(archive(t, validIndex(),
		entry{"overrides/options.txt", "of the modpack"}, entry{"overrides/shaderpacks/a.zip", "a"})))
	if err != nil {
		t.Fatal(err)
	}
	// Nothing can be created through a broken link.
	if err := os.Remove(w.path("shaderpacks")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(w.path("nowhere/at-all"), w.path("shaderpacks")); err != nil {
		t.Skip(err)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err == nil {
		t.Fatal("the installation should fail")
	}
	w.requireContent("options.txt", "mine")
	w.requireAbsent("options.txt.previous")
}
