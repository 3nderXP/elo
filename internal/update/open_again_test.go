//go:build unix

package update_test

import (
	"errors"
	"testing"
	"testing/synctest"

	"github.com/3nderXP/elo/internal/update"
)

// answeringDesktop opens a window that tells how it ended, or nothing while it is open.
type answeringDesktop struct {
	fakeDesktop
	ended  chan error
	opened []update.Terminal
}

func (d *answeringDesktop) Open(terminal update.Terminal, _ string) (<-chan error, error) {
	d.opened = append(d.opened, terminal)
	return d.ended, nil
}

func TestOpenAgainTellsWhenTheWindowDidNotOpen(t *testing.T) {
	refused := errors.New("no display")
	tests := map[string]struct {
		answers []error
		want    error
	}{
		"a window that stays open":                {nil, nil},
		"another process of the terminal has it":  {[]error{nil}, nil},
		"a terminal that could not open a window": {[]error{refused}, refused},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				desktop := &answeringDesktop{ended: make(chan error, 1)}
				for _, answer := range test.answers {
					desktop.ended <- answer
				}
				err := installedWith(t, desktop, kitty).OpenAgain(desktop, true)
				if !errors.Is(err, test.want) {
					t.Errorf("got %v, want %v", err, test.want)
				}
				if _, isTold := errors.AsType[update.WindowNotOpenedError](err); isTold != (test.want != nil) {
					t.Errorf("got %v", err)
				}
				if len(desktop.opened) != 1 || !desktop.opened[0].HidesTitleBar {
					t.Errorf("opened %+v", desktop.opened)
				}
			})
		})
	}
}
