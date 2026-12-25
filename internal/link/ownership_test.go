package link_test

import (
	"os"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
)

const modMaps = "xaero/minimap/World.txt"

func (w *world) requireMissing(path string) {
	w.t.Helper()
	if _, err := os.Lstat(path); err == nil {
		w.t.Errorf("%s exists", path)
	}
}

// forgetMissing leaves the records like a version before v0.8.
func (w *world) forgetMissing() {
	w.t.Helper()
	var kept []string
	for line := range strings.Lines(readFile(w.t, w.home.StateFile())) {
		if !strings.HasPrefix(line, "MISSING_") {
			kept = append(kept, line)
		}
	}
	writeFile(w.t, w.home.StateFile(), strings.Join(kept, ""))
}

func TestWhatAModCreatesStaysInItsInstance(t *testing.T) {
	w := newWorld(t)
	w.createGamma()
	w.must(w.activate("beta", link.Backup))
	writeFile(t, w.inMinecraft(modMaps), "beta maps")
	if got := w.stateOf("xaero"); got != link.Rewritten {
		t.Errorf("state = %v, want Rewritten", got)
	}

	w.must(w.activate("gamma", link.Backup))
	w.requireContent(w.inInstance("beta", modMaps), "beta maps")
	w.requireMissing(w.inMinecraft("xaero"))
	w.requireMissing(w.inInstance("gamma", "xaero"))
	writeFile(t, w.inMinecraft(modMaps), "gamma maps")

	w.must(w.activate("beta", link.Backup))
	w.requireContent(w.inMinecraft(modMaps), "beta maps")
	w.requireContent(w.inInstance("gamma", modMaps), "gamma maps")
	w.must(w.reset())
	w.requireOriginal()
}

func TestActivatingAgainLinksWhatAModCreated(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("beta", link.Backup))
	writeFile(t, w.inMinecraft(modMaps), "beta maps")
	w.must(w.activate("beta", link.Backup))
	if got := w.stateOf("xaero"); got != link.Linked {
		t.Errorf("state = %v, want Linked", got)
	}
	w.requireContent(w.inMinecraft(modMaps), "beta maps")
	w.must(w.reset())
	w.requireOriginal()
}

func TestMapsFromBeforeEloGoToEveryInstance(t *testing.T) {
	w := newWorld(t)
	w.createGamma()
	writeFile(t, w.inMinecraft(modMaps), "original maps")
	w.original = w.snapshot()
	w.must(w.activate("beta", link.Backup))
	w.requireContent(w.inMinecraft(modMaps), "original maps")
	writeFile(t, w.inMinecraft(modMaps), "beta maps")

	w.must(w.activate("gamma", link.Backup))
	w.requireContent(w.inMinecraft(modMaps), "original maps")
	w.requireContent(w.inInstance("beta", modMaps), "beta maps")
	w.must(w.reset())
	w.requireOriginal()
}

// Before v0.8, every instance used the same maps, and nobody may lose them.
func TestSharedMapsAreKeptByBothInstances(t *testing.T) {
	w := newWorld(t)
	w.createGamma()
	w.must(w.activate("beta", link.Backup))
	w.forgetMissing()
	writeFile(t, w.inMinecraft(modMaps), "maps of everyone")
	if got := w.stateOf("xaero"); got != link.Shared {
		t.Errorf("state = %v, want Shared", got)
	}
	w.must(w.activate("gamma", link.Backup))
	w.requireContent(w.inInstance("beta", modMaps), "maps of everyone")
	w.requireContent(w.inInstance("gamma", modMaps), "maps of everyone")
	w.must(w.reset())
	w.requireContent(w.inMinecraft(modMaps), "maps of everyone")
}

func TestSharedChoiceUsesTheOneOfTheUser(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	w.must(w.manager().ChooseOwnership("options.txt", false))
	w.must(w.activate("beta", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "original options")
	w.must(w.activate("alpha", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "original options")
	w.requireContent(w.inInstance("alpha", "options.txt"), "alpha options")

	w.must(w.manager().ChooseOwnership("options.txt", true))
	w.must(w.activate("alpha", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "alpha options")
	w.must(w.reset())
	w.requireOriginal()
}

func TestSharingWhatTheUserNeverHadKeepsTheOneInUse(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("beta", link.Backup))
	writeFile(t, w.inMinecraft(modMaps), "beta maps")
	w.must(w.activate("beta", link.Backup))
	w.must(w.manager().ChooseOwnership("xaero", false))
	w.must(w.activate("alpha", link.Backup))
	w.requireContent(w.inMinecraft(modMaps), "beta maps")
	w.requireContent(w.inInstance("beta", modMaps), "beta maps")
	w.requireMissing(w.inInstance("alpha", "xaero"))
}

func TestSharingWhatAModJustCreatedDoesNotMoveIt(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("beta", link.Backup))
	writeFile(t, w.inMinecraft(modMaps), "beta maps")
	w.must(w.manager().ChooseOwnership("xaero", false))
	w.must(w.activate("alpha", link.Backup))
	w.requireContent(w.inMinecraft(modMaps), "beta maps")
	w.must(w.reset())
	w.requireContent(w.inMinecraft(modMaps), "beta maps")
}

func TestExtraFilesLeaveOutWhatIsNotOfThePlayer(t *testing.T) {
	w := newWorld(t)
	writeFile(t, w.inMinecraft("new_mod/data.txt"), "unknown")
	writeFile(t, w.inMinecraft("screenshots/one.png"), "image")
	writeFile(t, w.inMinecraft("launcher_accounts.json"), "secret")
	writeFile(t, w.inInstance("beta", modMaps), "beta maps")
	found, err := w.manager().ExtraFiles()
	w.must(err)
	want := []link.ExtraFile{
		{Path: "new_mod", Ownership: instance.Undecided},
		{Path: "options.txt", Ownership: instance.Own},
		{Path: "xaero", Ownership: instance.Own},
		{Path: "screenshots", Ownership: instance.Common},
	}
	if len(found) != len(want) {
		t.Fatalf("got %+v, want %+v", found, want)
	}
	for i := range want {
		if found[i] != want[i] {
			t.Errorf("got %+v, want %+v", found[i], want[i])
		}
	}
	for _, path := range []string{"mods", "saves", "launcher_accounts.json", "assets", "xaero/minimap", "../escape", "a,b"} {
		if err := w.manager().ChooseOwnership(path, true); err == nil {
			t.Errorf("%s was accepted", path)
		}
	}
}

// A version before v0.7 could link one file of a folder and leave its backup.
func TestABackupInsideAFolderGoesBackFirst(t *testing.T) {
	w := newWorld(t)
	writeFile(t, w.inMinecraft("scripts/start.js"), "original script")
	w.original = w.snapshot()
	w.backUpLikeBash("scripts/start.js")

	w.must(w.activate("alpha", link.Backup))
	w.requireContent(w.inInstance("alpha", "scripts/start.js"), "original script")
	w.must(w.reset())
	w.requireOriginal()
}
