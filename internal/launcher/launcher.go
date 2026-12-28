// Package launcher remembers and opens the program that starts the game.
package launcher

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

type Launcher struct {
	Name string
	// Path is a program, or a file that opens one, such as an entry of the menu.
	Path string
	// Product is the launcher that Elo recognized. It is empty for any other program.
	Product string
	// HasProfiles is true when it keeps the game in one folder for each profile, and does
	// not use the folder of the official launcher.
	HasProfiles bool
	// ListsInstallations is true when it only shows the versions of the game that are in its list
	// of installations.
	ListsInstallations bool
	// StartsGame is true when a command can ask it to start a game. In the others, the user does it.
	StartsGame bool
	// IsInMenu tells that the menu of the system has it, so its name is enough to know it.
	IsInMenu bool
	// Flatpak is its name there. It is empty for a program that did not come from it.
	Flatpak string
}

// StartsFrom tells whether it can start the game that is in a folder. Any program can,
// except the ones that only see their own profiles.
func (l Launcher) StartsFrom(minecraft string) bool {
	return !l.HasProfiles || strings.Contains(Simplified(minecraft), Simplified(l.Product))
}

// Simplified has only the letters and numbers of a name, so that "Prism Launcher" matches
// "PrismLauncher".
func Simplified(name string) string {
	return strings.Map(func(letter rune) rune {
		if unicode.IsLetter(letter) || unicode.IsDigit(letter) {
			return unicode.ToLower(letter)
		}
		return -1
	}, name)
}

// System finds and opens the launchers of this computer. Find also accepts the name of a
// command, and fails with NotFoundError, NotProgramError, or NotExecutableError.
type System interface {
	Installed() []Launcher
	Folders() []Folder
	Find(text string) (Launcher, error)
	Open(chosen Launcher) error
	// Shows tells whether a game is in the list of a launcher, which may hide some.
	Shows(chosen Launcher, game Game, minecraft string) bool
	Start(chosen Launcher, game Game) error
	MissingPermission(chosen Launcher, folder string) Permission
	Grant(missing Permission) error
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

// Installed returns every launcher of this computer, starting with the ones that start the
// game from the Minecraft directory in use.
func (m Manager) Installed() []Launcher {
	found, minecraft := m.system.Installed(), m.minecraft()
	isLast := func(one Launcher) int {
		if one.StartsFrom(minecraft) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(found, func(first, second Launcher) int { return cmp.Compare(isLast(first), isLast(second)) })
	return found
}

// StartsHere tells whether a launcher starts the game from the Minecraft directory in use.
func (m Manager) StartsHere(chosen Launcher) bool { return chosen.StartsFrom(m.minecraft()) }

// ProfileOf returns the profile of a launcher whose folder Elo uses. It is empty in the launchers
// that have none.
func (m Manager) ProfileOf(chosen Launcher) string {
	if !chosen.HasProfiles {
		return ""
	}
	minecraft, folders := m.minecraft(), m.system.Folders()
	index := slices.IndexFunc(folders, func(folder Folder) bool { return folder.Path == minecraft })
	if index < 0 {
		return ""
	}
	return folders[index].Profile
}

// Suitable leaves out the launchers that cannot start the game from there.
func (m Manager) Suitable() []Launcher {
	minecraft := m.minecraft()
	return slices.DeleteFunc(m.system.Installed(), func(found Launcher) bool { return !found.StartsFrom(minecraft) })
}

// minecraft is empty while there is no directory, and then only the launchers with profiles
// are left out.
func (m Manager) minecraft() string {
	current, _ := settings.Load(m.home)
	minecraft, _ := current.MinecraftDirectory()
	return minecraft
}

// Chosen is the path that the user chose, even when it is gone.
func (m Manager) Chosen() string {
	current, _ := settings.Load(m.home)
	return current.Launcher()
}

// Usual returns the one that the user chose, or the only one there is. It is not known
// when the user still has to choose, also because the chosen one is gone.
func (m Manager) Usual() (usual Launcher, isKnown bool) {
	current, _ := settings.Load(m.home)
	if path := current.Launcher(); path != "" {
		chosen, err := m.system.Find(path)
		return chosen, err == nil
	}
	suitable := m.Suitable()
	if len(suitable) != 1 {
		return Launcher{}, false
	}
	return suitable[0], true
}

// Find accepts a path, the name of a command, or a name in the menu.
func (m Manager) Find(text string) (Launcher, error) { return m.system.Find(text) }

// Choose remembers what Find returns.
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
