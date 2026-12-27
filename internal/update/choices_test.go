//go:build unix

package update_test

import (
	"errors"
	"testing"

	"github.com/3nderXP/elo/internal/update"
)

var mine = update.Terminal{ID: update.CustomTerminal, Command: "/opt/mine", Mode: update.Written, Arguments: "--run {cmd} 'two words'"}

func installedWith(t *testing.T, desktop update.Desktop, terminal update.Terminal) update.Installation {
	t.Helper()
	found := installed(t)
	if err := found.ChangeTerminal(desktop, terminal); err != nil {
		t.Fatal(err)
	}
	return found
}

func TestWrittenCommandIsSaved(t *testing.T) {
	saved, err := installedWith(t, &fakeDesktop{}, mine).Shortcut()
	if err != nil || saved.Terminal != mine {
		t.Errorf("got %+v, %v", saved.Terminal, err)
	}
}

func TestChoicesHaveTheTerminalInUse(t *testing.T) {
	tested := kitty.In(update.AfterDashes)
	tests := map[string]struct {
		saved   update.Terminal
		current int
		count   int
	}{
		"one that was found":    {kitty, 0, 1},
		"a way that was tested": {tested, 0, 1},
		"one that nobody finds": {mine, 0, 2},
		"without a shortcut":    {update.Terminal{}, -1, 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			desktop := &fakeDesktop{}
			choices, err := installedWith(t, desktop, test.saved).Choices(desktop)
			if err != nil || choices.Current != test.current || len(choices.Terminals) != test.count {
				t.Fatalf("got %+v, %v", choices, err)
			}
			if inUse, _ := choices.InUse(); inUse != test.saved {
				t.Errorf("in use: %+v", inUse)
			}
		})
	}
}

func TestAnotherTerminalOpensWhenTheChosenOneIsGone(t *testing.T) {
	desktop := &fakeDesktop{}
	found := installedWith(t, desktop, mine)
	if lost, isLost := found.LostTerminal(desktop); !isLost || lost != mine {
		t.Errorf("lost %+v, %t", lost, isLost)
	}
	if opened, err := found.TerminalToOpen(desktop); err != nil || opened != kitty {
		t.Errorf("opens %+v, %v", opened, err)
	}
	if saved, _ := found.Shortcut(); saved.Terminal != mine {
		t.Errorf("the choice changed to %+v", saved.Terminal)
	}
	desktop.isEmpty = true
	_, err := found.TerminalToOpen(desktop)
	if missing, isMissing := errors.AsType[update.TerminalNotFoundError](err); !isMissing || missing.Command != mine.Command {
		t.Errorf("got %v", err)
	}
}

func TestNothingIsLostWithoutAShortcut(t *testing.T) {
	desktop := &fakeDesktop{isEmpty: true}
	if lost, isLost := installed(t).LostTerminal(desktop); isLost {
		t.Errorf("lost %+v", lost)
	}
}
