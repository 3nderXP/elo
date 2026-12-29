package loader

import (
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
)

// Game returns what a launcher has to start for an instance. It has no name when nothing there surely
// serves.
func (m Manager) Game(target instance.Target, release string, chosen launcher.Launcher) launcher.Game {
	minecraft := m.minecraft()
	if minecraft == "" || !isKnown(target.Version) {
		return launcher.Game{}
	}
	candidates := []Version{profileOf(minecraft)}
	if !chosen.HasProfiles {
		candidates = slices.DeleteFunc(Installed(minecraft), func(one Version) bool { return !one.isReady(minecraft) })
	}
	found := newestFor(candidates, target, release)
	mayBeOlder := release != "" && found.Release == ""
	if found.ID == "" || mayBeOlder {
		return launcher.Game{}
	}
	return launcher.Game{Name: found.ID, Minecraft: target.Version, Kind: read(minecraft, found.ID).Type}
}

// isReady leaves out the versions whose base is not on the disk yet. Legacy Launcher does not list them
// when it starts the game by itself, and starts another one. Without a loader only the original version
// serves, because the ones that extend it may have mods that Elo does not know.
func (v Version) isReady(minecraft string) bool {
	file := read(minecraft, v.ID)
	if v.Target.Loader == instance.Vanilla && v.ID != string(v.Target.Version) {
		return false
	}
	return file.ID == v.ID && (file.Extends == "" || read(minecraft, file.Extends).ID == file.Extends)
}
