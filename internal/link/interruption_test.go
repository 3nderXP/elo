package link_test

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/platform"
)

var errPowerCut = errors.New("power cut")

// failingFiles stops working at one operation, either just before or just after
// doing it, like a computer that is turned off.
type failingFiles struct {
	platform.Files
	remaining int
	afterwork bool
}

func (f *failingFiles) attempt(work func() error) error {
	f.remaining--
	if f.remaining > 0 {
		return work()
	}
	if f.remaining == 0 && f.afterwork {
		return errors.Join(work(), errPowerCut)
	}
	return errPowerCut
}

func (f *failingFiles) Link(target, path string) error {
	return f.attempt(func() error { return f.Files.Link(target, path) })
}

func (f *failingFiles) Unlink(path string) error {
	return f.attempt(func() error { return f.Files.Unlink(path) })
}

func (f *failingFiles) Move(source, destination string) error {
	return f.attempt(func() error { return f.Files.Move(source, destination) })
}

func (f *failingFiles) Copy(source, destination string) error {
	return f.attempt(func() error { return f.Files.Copy(source, destination) })
}

func (f *failingFiles) Delete(path string) error {
	return f.attempt(func() error { return f.Files.Delete(path) })
}

// eachInterruption runs an operation once for every point where it can stop. The
// check receives a world that was just interrupted and works again.
func eachInterruption(t *testing.T, prepare func(*world), operate func(*world) error, check func(*world)) {
	for _, afterwork := range []bool{false, true} {
		for point := 1; ; point++ {
			finished := false
			t.Run(fmt.Sprintf("operation %d, after=%v", point, afterwork), func(t *testing.T) {
				w := newWorld(t)
				prepare(w)
				w.files = &failingFiles{remaining: point, afterwork: afterwork}
				err := operate(w)
				w.files = platform.Files{}
				if finished = err == nil; finished {
					return
				}
				if !errors.Is(err, errPowerCut) {
					t.Fatalf("got %v, want the power cut", err)
				}
				if _, incomplete := errors.AsType[link.IncompleteError](err); !incomplete {
					t.Errorf("%v does not say that the operation is incomplete", err)
				}
				check(w)
			})
			if finished {
				if point < 5 {
					t.Fatalf("only %d operations were interrupted", point-1)
				}
				break
			}
			if t.Failed() {
				return
			}
		}
	}
}

func TestInterruptedOperationsCanBeRepeatedOrReset(t *testing.T) {
	nothingBefore := func(*world) {}
	alphaBefore := func(w *world) { w.must(w.activate("alpha", link.Backup)) }
	savedByTheGame := func(w *world) {
		alphaBefore(w)
		w.rewriteOptions()
	}
	sharedBefore := func(w *world) {
		w.createGamma()
		w.must(os.Remove(w.inMinecraft("options.txt")))
		w.must(w.activate("beta", link.Backup))
		writeFile(w.t, w.inMinecraft("options.txt"), "used by beta")
		w.original["options.txt"] = "used by beta"
	}
	createdByAMod := func(w *world) {
		w.must(w.activate("beta", link.Backup))
		writeFile(w.t, w.inMinecraft(modMaps), "beta maps")
	}
	mapsBefore := func(w *world) {
		w.createGamma()
		writeFile(w.t, w.inMinecraft(modMaps), "original maps")
		w.original = w.snapshot()
		w.must(w.activate("beta", link.Backup))
		writeFile(w.t, w.inMinecraft(modMaps), "beta maps")
	}
	activate := func(name instance.Name) func(*world) error {
		return func(w *world) error { return w.activate(name, link.Backup) }
	}

	operations := map[string]struct {
		prepare func(*world)
		operate func(*world) error
		done    func(*world)
	}{
		"first activation": {nothingBefore, activate("alpha"), func(w *world) { w.requireActive("alpha") }},
		"switch":           {alphaBefore, activate("beta"), func(w *world) { w.requireActive("beta") }},
		"switch after playing": {savedByTheGame, activate("beta"), func(w *world) {
			w.requireActive("beta")
			w.requireCollectedOptions()
		}},
		"switch with a shared file": {sharedBefore, activate("gamma"), func(w *world) {
			w.requireActive("gamma")
			w.requireContent(w.inInstance("beta", "options.txt"), "used by beta")
			w.requireContent(w.inInstance("gamma", "options.txt"), "used by beta")
		}},
		"switch after a mod created maps": {createdByAMod, activate("alpha"), func(w *world) {
			w.requireActive("alpha")
			w.requireContent(w.inInstance("beta", modMaps), "beta maps")
		}},
		"switch with maps from before": {mapsBefore, activate("gamma"), func(w *world) {
			w.requireActive("gamma")
			w.requireContent(w.inInstance("beta", modMaps), "beta maps")
			w.requireContent(w.inInstance("gamma", modMaps), "original maps")
		}},
		"reset after a mod created maps": {createdByAMod, (*world).reset, func(w *world) {
			w.requireOriginal()
			w.requireContent(w.inInstance("beta", modMaps), "beta maps")
		}},
		"reset after playing": {savedByTheGame, (*world).reset, func(w *world) {
			w.requireOriginal()
			w.requireCollectedOptions()
		}},
		"reset": {alphaBefore, (*world).reset, (*world).requireOriginal},
	}
	for name, operation := range operations {
		t.Run(name+", repeated", func(t *testing.T) {
			t.Parallel()
			eachInterruption(t, operation.prepare, operation.operate, func(w *world) {
				w.must(operation.operate(w))
				operation.done(w)
				w.must(w.reset())
				w.requireOriginal()
			})
		})
		t.Run(name+", reset", func(t *testing.T) {
			t.Parallel()
			eachInterruption(t, operation.prepare, operation.operate, func(w *world) {
				w.must(w.reset())
				w.requireOriginal()
			})
		})
	}
}

func TestInterruptedInstanceCannotBeRemoved(t *testing.T) {
	w := newWorld(t)
	w.files = &failingFiles{remaining: 4}
	if err := w.activate("alpha", link.Backup); err == nil {
		t.Fatal("the activation was not interrupted")
	}
	_, err := w.manager().PlanRemoval("alpha")
	if _, refused := errors.AsType[instance.ActiveError](err); !refused {
		t.Errorf("got %v, want ActiveError: .minecraft still has links to alpha", err)
	}
}
