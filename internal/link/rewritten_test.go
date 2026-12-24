package link_test

import (
	"os"
	"testing"

	"github.com/3nderXP/elo/internal/link"
)

// rewriteOptions saves options.txt as the game saves servers.dat: a new file takes the
// place of the link.
func (w *world) rewriteOptions() {
	w.t.Helper()
	w.must(os.Remove(w.inMinecraft("options.txt")))
	writeFile(w.t, w.inMinecraft("options.txt"), "saved by the game")
}

func (w *world) requireCollectedOptions() {
	w.t.Helper()
	if got := readFile(w.t, w.inInstance("alpha", "options.txt")); got != "saved by the game" {
		w.t.Errorf("options.txt of alpha has %q", got)
	}
	if got := readFile(w.t, w.inInstance("alpha", "options.txt.previous")); got != "alpha options" {
		w.t.Errorf("the previous options.txt of alpha has %q", got)
	}
}

func TestFileSavedByTheGameReturnsToItsInstance(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	w.rewriteOptions()
	if got := w.stateOf("options.txt"); got != link.Rewritten {
		t.Errorf("state = %v, want Rewritten", got)
	}

	w.must(w.activate("alpha", link.Backup))
	w.requireActive("alpha")
	w.requireCollectedOptions()
	if got := w.stateOf("options.txt"); got != link.Linked {
		t.Errorf("state = %v, want Linked", got)
	}

	w.must(w.reset())
	w.requireOriginal()
}

func TestCollectionContinuesAfterThePreviousFileMoved(t *testing.T) {
	w := newWorld(t)
	w.must(w.activate("alpha", link.Backup))
	w.rewriteOptions()
	w.must(os.Rename(w.inInstance("alpha", "options.txt"), w.inInstance("alpha", "options.txt.previous")))

	w.must(w.activate("alpha", link.Backup))
	w.requireActive("alpha")
	w.requireCollectedOptions()
}
