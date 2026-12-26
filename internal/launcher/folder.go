package launcher

import (
	"cmp"
	"slices"
)

// Folder is a place where a launcher keeps the game.
type Folder struct {
	Path string
	// Product is the launcher that made it. It is empty for the folder of the official
	// launcher, which many others use too.
	Product string
	// Profile is the name of the profile, in launchers that have one folder for each.
	Profile string
}

func (m Manager) Folders() []Folder { return m.system.Folders() }

// FoldersFor starts with the ones that a launcher made.
func FoldersFor(chosen Launcher, folders []Folder) []Folder {
	distance := func(folder Folder) int {
		if chosen.Product != "" && folder.Product == chosen.Product {
			return 0
		}
		return 1
	}
	return slices.SortedStableFunc(slices.Values(folders), func(first, second Folder) int {
		return cmp.Compare(distance(first), distance(second))
	})
}
