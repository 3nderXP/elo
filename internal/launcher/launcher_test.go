package launcher

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

type computer struct {
	installed []Launcher
	failure   error
}

func (c computer) Installed(string) []Launcher { return c.installed }

func (c computer) Find(text string) (Launcher, error) {
	index := slices.IndexFunc(c.installed, func(found Launcher) bool { return found.Path == text })
	if index < 0 {
		return Launcher{}, NotFoundError{Text: text}
	}
	return c.installed[index], nil
}

func (c computer) Open(Launcher) error { return c.failure }

type freeLock struct{}

func (freeLock) Lock(string) (func() error, error) { return func() error { return nil }, nil }

var (
	legacy   = Launcher{Name: "Legacy Launcher", Path: "/menu/legacy.desktop"}
	official = Launcher{Name: "Minecraft Launcher", Path: "/usr/bin/minecraft-launcher"}
)

func newHome(t *testing.T) storage.Home {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return home
}

func TestTheOnlyLauncherNeedsNoChoice(t *testing.T) {
	home := newHome(t)
	for name, test := range map[string]struct {
		installed []Launcher
		isKnown   bool
	}{
		"none": {nil, false},
		"one":  {[]Launcher{legacy}, true},
		"two":  {[]Launcher{legacy, official}, false},
	} {
		if _, isKnown := NewManager(home, computer{installed: test.installed}, freeLock{}).Usual(); isKnown != test.isKnown {
			t.Errorf("%s: got %v", name, isKnown)
		}
	}
}

func TestTheChoiceIsRememberedWhileItExists(t *testing.T) {
	home := newHome(t)
	launchers := NewManager(home, computer{installed: []Launcher{legacy, official}}, freeLock{})
	if _, err := launchers.Choose(official.Path); err != nil {
		t.Fatal(err)
	}
	if usual, isKnown := launchers.Usual(); !isKnown || usual != official {
		t.Errorf("got %v, %v", usual, isKnown)
	}
	uninstalled := NewManager(home, computer{installed: []Launcher{legacy}}, freeLock{})
	if usual, isKnown := uninstalled.Usual(); isKnown {
		t.Errorf("%v took the place of the chosen one without asking", usual)
	}
}

func TestAMistakeKeepsTheChoice(t *testing.T) {
	launchers := NewManager(newHome(t), computer{installed: []Launcher{legacy, official}}, freeLock{})
	if _, err := launchers.Choose(official.Path); err != nil {
		t.Fatal(err)
	}
	_, err := launchers.Choose("typo")
	if _, isMissing := errors.AsType[NotFoundError](err); !isMissing {
		t.Errorf("got %v, want NotFoundError", err)
	}
	if usual, _ := launchers.Usual(); usual != official {
		t.Errorf("got %v", usual)
	}
}

func TestAFailureSaysWhichLauncherDidNotOpen(t *testing.T) {
	launchers := NewManager(newHome(t), computer{failure: JavaMissingError{}}, freeLock{})
	err := launchers.Open(legacy)
	failure, isKnown := errors.AsType[NotOpenedError](err)
	if !isKnown || failure.Name != legacy.Name || !errors.Is(err, JavaMissingError{}) {
		t.Errorf("got %v", err)
	}
}
