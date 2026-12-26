// Package launcher remembers and opens the program where the user starts the game.
package launcher

import (
	"errors"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

type Launcher struct {
	Name string
	// Path is a program, or a file that opens one, such as an entry of the menu.
	Path string
}

// System finds and opens the launchers of this computer. Find also accepts the name of a
// command, and fails with NotFoundError.
type System interface {
	Installed(minecraft string) []Launcher
	Find(text string) (Launcher, error)
	Open(chosen Launcher) error
}

// Locker fails when another process of Elo is changing something.
type Locker interface {
	Lock(path string) (unlock func() error, err error)
}

type Manager struct {
	home   storage.Home
	system System
	locker Locker
}

func NewManager(home storage.Home, system System, locker Locker) Manager {
	return Manager{home: home, system: system, locker: locker}
}

// Installed returns the ones that start the game from the Minecraft directory in use.
func (m Manager) Installed() []Launcher {
	// Without a directory, the ones that depend on it are not offered.
	current, _ := settings.Load(m.home)
	minecraft, _ := current.MinecraftDirectory()
	return m.system.Installed(minecraft)
}

// Usual returns the one that the user chose, or the only one there is. It is not known
// when the user still has to choose, also because the chosen one is gone.
func (m Manager) Usual() (usual Launcher, isKnown bool) {
	current, _ := settings.Load(m.home)
	if path := current.Launcher(); path != "" {
		chosen, err := m.system.Find(path)
		return chosen, err == nil
	}
	installed := m.Installed()
	if len(installed) != 1 {
		return Launcher{}, false
	}
	return installed[0], true
}

// Choose remembers a launcher by its path, the name of its command, or its name in the menu.
func (m Manager) Choose(text string) (Launcher, error) {
	chosen, err := m.system.Find(text)
	if err != nil {
		return Launcher{}, err
	}
	unlock, err := m.locker.Lock(m.home.LockFile())
	if err != nil {
		return Launcher{}, err
	}
	return chosen, errors.Join(settings.SetLauncher(m.home, chosen.Path), unlock())
}

func (m Manager) Open(chosen Launcher) error {
	if err := m.system.Open(chosen); err != nil {
		return NotOpenedError{Name: chosen.Name, Cause: err}
	}
	return nil
}
