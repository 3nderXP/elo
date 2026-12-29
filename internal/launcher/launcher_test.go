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
	folders   []Folder
	failure   error
	// hidden has the folders that the sandbox of a launcher does not show, and the games that are not in its
	// list.
	hidden map[string]bool
	// isStubborn keeps them hidden after the permission.
	isStubborn bool
}

func (c computer) Installed() []Launcher { return slices.Clone(c.installed) }

func (c computer) Folders() []Folder { return slices.Clone(c.folders) }

func (c computer) Find(text string) (Launcher, error) {
	index := slices.IndexFunc(c.installed, func(found Launcher) bool { return found.Path == text })
	if index < 0 {
		return Launcher{}, NotFoundError{Text: text}
	}
	return c.installed[index], nil
}

func (c computer) Open(Launcher) error { return c.failure }

func (c computer) Shows(_ Launcher, game Game, _ string) bool { return !c.hidden[game.Name] }

func (c computer) Start(_ Launcher, game Game) error { return startedError(game.Name) }

// startedError tells the tests which game was asked for.
type startedError string

func (e startedError) Error() string { return string(e) }

func (c computer) MissingPermission(chosen Launcher, folder string) Permission {
	if chosen.Flatpak == "" || !c.hidden[folder] {
		return Permission{}
	}
	return Permission{Launcher: chosen, Folder: folder, Command: "allow " + folder}
}

func (c computer) Grant(missing Permission) error {
	if c.failure == nil && !c.isStubborn {
		delete(c.hidden, missing.Folder)
	}
	return c.failure
}

type freeLock struct{}

func (freeLock) Lock(string) (func() error, error) { return func() error { return nil }, nil }

var (
	legacy   = Launcher{Name: "Legacy Launcher", Path: "/menu/legacy.desktop"}
	official = Launcher{Name: "Minecraft Launcher", Path: "/usr/bin/minecraft-launcher"}
	prism    = Launcher{Name: "Prism Launcher", Path: "/menu/prism.desktop", Product: "Prism Launcher", HasProfiles: true}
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
		"none":                       {nil, false},
		"one":                        {[]Launcher{legacy}, true},
		"one that starts from there": {[]Launcher{prism, legacy}, true},
		"one that does not":          {[]Launcher{prism}, false},
		"two":                        {[]Launcher{legacy, official}, false},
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
	err := launchers.Play(legacy, Game{})
	failure, isKnown := errors.AsType[NotOpenedError](err)
	if !isKnown || failure.Name != legacy.Name || !errors.Is(err, JavaMissingError{}) {
		t.Errorf("got %v", err)
	}
}

func TestLaunchersWithProfilesOnlyStartTheirOwn(t *testing.T) {
	const profile, usual = "/home/steve/.local/share/PrismLauncher/instances/one/minecraft", "/home/steve/.minecraft"
	if !prism.StartsFrom(profile) || prism.StartsFrom(usual) {
		t.Error("Prism Launcher starts the wrong game")
	}
	if !legacy.StartsFrom(profile) || !legacy.StartsFrom(usual) || !(Launcher{Name: "mine"}).StartsFrom(usual) {
		t.Error("a launcher without profiles was refused")
	}
	launchers := NewManager(newHome(t), computer{installed: []Launcher{prism, legacy}}, freeLock{})
	if installed := launchers.Installed(); installed[0] != legacy {
		t.Errorf("the first is %v", installed[0])
	}
}

func TestFoldersStartWithTheOnesOfTheLauncher(t *testing.T) {
	usual := Folder{Path: "/usual"}
	first, second := Folder{Path: "/first", Product: "Prism Launcher"}, Folder{Path: "/second", Product: "Prism Launcher"}
	folders := []Folder{usual, first, second}
	if got := FoldersFor(prism, folders); !slices.Equal(got, []Folder{first, second, usual}) {
		t.Errorf("got %v", got)
	}
	if got := FoldersFor(Launcher{}, folders); !slices.Equal(got, folders) {
		t.Errorf("got %v without a launcher", got)
	}
}
