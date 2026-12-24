package link_test

import (
	"os"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
)

func (w *world) requireContent(path, want string) {
	w.t.Helper()
	if got := readFile(w.t, path); got != want {
		w.t.Errorf("%s has %q, want %q", path, got, want)
	}
}

func (w *world) createGamma() {
	w.t.Helper()
	w.must(w.library.Create("gamma", instance.UnknownVersion, instance.Vanilla))
	writeFile(w.t, w.inInstance("gamma", "mods/gamma.jar"), "gamma")
}

func TestEachInstanceKeepsItsOwnChoices(t *testing.T) {
	w := newWorld(t)
	w.createGamma()
	w.must(w.activate("beta", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "original options")
	writeFile(t, w.inMinecraft("options.txt"), "beta options")

	w.must(w.activate("gamma", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "beta options")
	writeFile(t, w.inMinecraft("options.txt"), "gamma options")

	w.must(w.activate("beta", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "beta options")
	w.must(w.activate("gamma", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "gamma options")

	w.must(w.reset())
	w.requireOriginal()
}

// Versions before v0.7 left one options.txt for every instance.
func TestSharedFileStaysWithTheActiveInstance(t *testing.T) {
	w := newWorld(t)
	w.createGamma()
	w.must(os.Remove(w.inMinecraft("options.txt")))
	w.must(w.activate("beta", link.Backup))
	writeFile(t, w.inMinecraft("options.txt"), "used by beta")
	if got := w.stateOf("options.txt"); got != link.Shared {
		t.Errorf("state = %v, want Shared", got)
	}

	w.must(w.activate("gamma", link.Backup))
	writeFile(t, w.inMinecraft("options.txt"), "used by gamma")
	w.requireContent(w.inInstance("beta", "options.txt"), "used by beta")
	w.requireContent(w.inInstance("gamma", "options.txt"), "used by gamma")

	w.must(w.reset())
	w.requireContent(w.inMinecraft("options.txt"), "used by beta")
}

func TestModpackChoicesDoNotReplaceTheOnesOfTheActiveInstance(t *testing.T) {
	w := newWorld(t)
	w.must(os.Remove(w.inMinecraft("options.txt")))
	w.must(w.activate("beta", link.Backup))
	writeFile(t, w.inMinecraft("options.txt"), "used by beta")

	w.must(w.activate("alpha", link.Backup))
	w.requireContent(w.inMinecraft("options.txt"), "alpha options")
	w.requireContent(w.inInstance("beta", "options.txt"), "used by beta")
}

func TestFileLinkedByTheUserStaysShared(t *testing.T) {
	w := newWorld(t)
	shared := w.inMinecraft("my-options.txt")
	w.must(os.Rename(w.inMinecraft("options.txt"), shared))
	if err := os.Symlink(shared, w.inMinecraft("options.txt")); err != nil {
		t.Skip(err)
	}
	w.original = w.snapshot()
	w.must(w.activate("beta", link.Backup))
	if target, err := os.Readlink(w.inMinecraft("options.txt")); err != nil || target != shared {
		t.Errorf("options.txt leads to %q, %v", target, err)
	}
	w.must(w.reset())
	w.requireOriginal()
}

// The game renames servers.dat to servers.dat_old, and then saves a new one.
func TestOldLinkOfTheGameDoesNotStay(t *testing.T) {
	w := newWorld(t)
	writeFile(t, w.inMinecraft("servers.dat"), "original servers")
	w.original = w.snapshot()
	w.must(w.activate("beta", link.Backup))
	w.must(os.Rename(w.inMinecraft("servers.dat"), w.inMinecraft("servers.dat_old")))
	writeFile(t, w.inMinecraft("servers.dat"), "beta servers")

	w.must(w.reset())
	w.requireOriginal()
	w.requireContent(w.inInstance("beta", "servers.dat"), "beta servers")
}

func TestFilesThatTheGameNeverSavedAreNotListed(t *testing.T) {
	w := newWorld(t)
	status, err := w.manager().Status()
	w.must(err)
	for _, listed := range status.Paths {
		if listed.Path == "servers.dat" || listed.Path == "optionsof.txt" {
			t.Errorf("%s is listed", listed.Path)
		}
	}
}
