//go:build unix

package update_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/3nderXP/elo/internal/update"
)

// window is how a terminal answers in one mode.
type window struct {
	after   time.Duration // until the window opens, or never when it is zero
	failure error
}

// tryingDesktop opens windows only in some modes.
type tryingDesktop struct {
	fakeDesktop
	known   update.LaunchMode
	windows map[update.LaunchMode]window
	opened  []update.LaunchMode
}

func (d *tryingDesktop) WaysToOpen(terminal update.Terminal) []update.Terminal {
	var ways []update.Terminal
	for _, mode := range []update.LaunchMode{update.AfterE, update.AfterDashes, update.Direct} {
		way := terminal.In(mode)
		way.IsGuess = mode != d.known
		ways = append(ways, way)
	}
	return ways
}

func (d *tryingDesktop) Open(terminal update.Terminal, program string) (<-chan error, error) {
	d.opened = append(d.opened, terminal.Mode)
	answer, ended := d.windows[terminal.Mode], make(chan error, 1)
	ended <- answer.failure
	if answer.after > 0 {
		// The program leaves this file when somebody can see it.
		time.AfterFunc(answer.after, func() { _ = os.WriteFile(filepath.Join(filepath.Dir(program), "opened"), nil, 0o600) })
	}
	return ended, nil
}

func newTrial(t *testing.T, desktop update.Desktop) *update.Trial {
	t.Helper()
	trial, err := installed(t).NewTrial(desktop, kitty, "It worked!")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := trial.End(); err != nil {
			t.Error(err)
		}
	})
	return trial
}

func TestTrialFindsTheWaysThatOpenAWindow(t *testing.T) {
	refused := errors.New("unknown option")
	tests := map[string]struct {
		windows map[update.LaunchMode]window
		want    []update.LaunchMode // one for each time that the user says no
	}{
		"the first one":                {map[update.LaunchMode]window{update.AfterE: {after: time.Second}}, []update.LaunchMode{update.AfterE}},
		"after a failure":              {map[update.LaunchMode]window{update.AfterE: {failure: refused}, update.AfterDashes: {after: time.Second}}, []update.LaunchMode{update.AfterDashes}},
		"a window without programs":    {map[update.LaunchMode]window{update.Direct: {after: time.Second}}, []update.LaunchMode{update.Direct}},
		"more than one":                {map[update.LaunchMode]window{update.AfterE: {after: time.Second}, update.Direct: {after: time.Second}}, []update.LaunchMode{update.AfterE, update.Direct}},
		"a slow window":                {map[update.LaunchMode]window{update.AfterE: {after: 10 * time.Second}}, []update.LaunchMode{update.AfterE}},
		"a slow last one":              {map[update.LaunchMode]window{update.Direct: {after: 8 * time.Second}}, []update.LaunchMode{update.Direct}},
		"slower than the last failure": {map[update.LaunchMode]window{update.AfterDashes: {after: 14 * time.Second}, update.Direct: {failure: refused}}, []update.LaunchMode{update.AfterDashes}},
		"it opens and says no":         {map[update.LaunchMode]window{update.AfterE: {after: time.Millisecond, failure: refused}}, []update.LaunchMode{update.AfterE}},
		"none":                         {nil, nil},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newTrial(t, &tryingDesktop{windows: test.windows})
				var found []update.LaunchMode
				for {
					way, isFound, err := trial.Next(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					if !isFound {
						break
					}
					found = append(found, way.Mode)
				}
				if !slices.Equal(found, test.want) {
					t.Errorf("found %v, want %v", found, test.want)
				}
			})
		})
	}
}

// Some terminals ask before they run a program.
func TestKnownWayHasTimeForAnAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desktop := &tryingDesktop{known: update.AfterE, windows: map[update.LaunchMode]window{update.AfterE: {after: 25 * time.Second}}}
		if way, _, err := newTrial(t, desktop).Next(t.Context()); err != nil || way.Mode != update.AfterE || len(desktop.opened) != 1 {
			t.Errorf("found %+v, %v, after opening %v", way, err, desktop.opened)
		}
	})
}

func TestFailuresDoNotMakeTheUserWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failure := window{failure: errors.New("unknown option")}
		desktop := &tryingDesktop{windows: map[update.LaunchMode]window{update.AfterE: failure, update.AfterDashes: failure, update.Direct: failure}}
		start := time.Now()
		if _, isFound, err := newTrial(t, desktop).Next(t.Context()); isFound || err != nil {
			t.Errorf("found: %t, %v", isFound, err)
		}
		if waited := time.Since(start); waited > 2*time.Second {
			t.Errorf("waited %s", waited)
		}
	})
}

func TestTrialCanBeCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	desktop := &tryingDesktop{}
	if _, _, err := newTrial(t, desktop).Next(ctx); !errors.Is(err, context.Canceled) || len(desktop.opened) != 1 {
		t.Errorf("got %v after opening %v", err, desktop.opened)
	}
}

func TestTrialLeavesNothing(t *testing.T) {
	where := newPlace(t)
	found, err := update.Locate(where.setUp(t).Command)
	if err != nil {
		t.Fatal(err)
	}
	trials := func() []string {
		left, _ := filepath.Glob(filepath.Join(where.request.Root, ".trial-*"))
		return left
	}
	for range 2 {
		if _, err := found.NewTrial(where.desktop, kitty, "It worked!"); err != nil {
			t.Fatal(err)
		}
	}
	if len(trials()) != 1 {
		t.Errorf("an interrupted trial is still there: %v", trials())
	}
	removal, err := found.PlanRemoval(newData(t, t.TempDir()), false, where.desktop)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := removal.Apply(); err != nil || exists(where.request.Root) {
		t.Errorf("left %v, %v", trials(), err)
	}
}
