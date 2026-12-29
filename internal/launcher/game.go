package launcher

import (
	"slices"

	"github.com/3nderXP/elo/internal/instance"
)

// Game is what a launcher starts: one of its versions or, in the ones that have them, one of its
// profiles. It has no name when Elo is not sure of what would start.
type Game struct {
	Name      string
	Minecraft instance.MinecraftVersion
	// Kind is what the file of a version says that it is, such as "release" or "modified".
	Kind string
}

// CanStart is only true with certainty, because a world that opens in another version of the game, or
// without its mods, can be damaged.
func (m Manager) CanStart(chosen Launcher, game Game) bool {
	return chosen.StartsGame && game.Name != "" && m.owns(chosen) && m.system.Shows(chosen, game, m.minecraft())
}

// owns tells whether the profile in use is of a launcher, because only the one that made it knows it.
func (m Manager) owns(chosen Launcher) bool {
	minecraft := m.minecraft()
	return !chosen.HasProfiles || slices.ContainsFunc(m.system.Folders(), func(folder Folder) bool {
		return folder.Path == minecraft && folder.Product == chosen.Product
	})
}

// Play opens the launcher, and asks it for the game when it can start it.
func (m Manager) Play(chosen Launcher, game Game) error {
	if err := m.open(chosen, game); err != nil {
		return NotOpenedError{Name: chosen.Name, Cause: err}
	}
	return nil
}

func (m Manager) open(chosen Launcher, game Game) error {
	if m.CanStart(chosen, game) {
		return m.system.Start(chosen, game)
	}
	return m.system.Open(chosen)
}
