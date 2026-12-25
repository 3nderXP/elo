package instance

import (
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/settings"
)

// Ownership tells who has a file or folder of .minecraft beside the standard folders.
type Ownership int

const (
	// Undecided is what Elo does not know. It stays where it is until the user chooses.
	Undecided Ownership = iota
	// Own means that each instance has a separate one.
	Own
	// Common means that every instance uses the one in .minecraft.
	Common
	// Untouched belongs to the game, the launcher, or an account, and is never offered.
	Untouched
)

// ownFolders have what mods write about the worlds and the content of one instance.
var ownFolders = []string{
	"xaero", "XaeroWaypoints", "XaeroWorldMap", "journeymap", "voxelmap",
	"kubejs", "scripts", "defaultconfigs", "data", "moddata", "global_packs",
	"patchouli_books", "fancymenu_data",
}

// commonPaths are creations of the player, or copies of what servers send.
var commonPaths = []string{
	"screenshots", "schematics", "replay_recordings", "replay_videos", "flashback",
	"immersive_library", "Distant_Horizons_server_data", ".bobby",
	"hotbar.nbt", "command_history.txt", "servers.essential.dat",
}

// personalPaths tell where the player has been, or how they like to play.
var personalPaths = []string{
	"xaero", "XaeroWaypoints", "XaeroWorldMap", "journeymap", "voxelmap", "data", "moddata",
}

// IsPersonal tells what a modpack for other people should not have.
func IsPersonal(path string) bool { return IsGameFile(path) || slices.Contains(personalPaths, path) }

var untouchedPaths = []string{
	"assets", "libraries", "versions", "natives", "runtime", "bin", "webcache2",
	"logs", "crash-reports", "debug", "downloads", "server-resource-packs", "staging",
	"essential", "usercache.json", "usernamecache.json", "realms_persistence.json",
	"debug-profile.json", "treatment_tags.json", "clientId.txt", "icon.png",
}

var (
	untouchedBeginnings = []string{".", "launcher", "tlauncher", "bootstrap_log", "hs_err_pid", "replay_pid"}
	untouchedEndings    = []string{".log", ".bak", ".tmp", "_old", "_profiles.json", PreviousSuffix}
	privateWords        = []string{"account", "session", "token", "_backup"}
)

// Ownerships are what Elo knows about each path, corrected by the choices of the user.
type Ownerships struct {
	own, common []string
}

func OwnershipsIn(chosen settings.Settings) Ownerships {
	return Ownerships{own: chosen.OwnPaths(), common: chosen.CommonPaths()}
}

func (o Ownerships) Of(path string) Ownership {
	known := knownOwnership(path)
	switch {
	case known == Untouched:
		return Untouched
	case slices.Contains(o.common, path):
		return Common
	case slices.Contains(o.own, path):
		return Own
	}
	return known
}

// OwnPaths returns every path, beside the standard folders, that each instance has for
// itself.
func (o Ownerships) OwnPaths() []string {
	paths := slices.Concat(gameFiles, ownFolders, o.own)
	slices.Sort(paths)
	return slices.DeleteFunc(slices.Compact(paths), func(path string) bool { return o.Of(path) != Own })
}

func knownOwnership(path string) Ownership {
	switch {
	case slices.Contains(gameFiles, path) || slices.Contains(ownFolders, path):
		return Own
	case slices.Contains(commonPaths, path):
		return Common
	case isUntouched(path):
		return Untouched
	}
	return Undecided
}

func isUntouched(path string) bool {
	folded := strings.ToLower(path)
	hasBeginning := func(beginning string) bool { return strings.HasPrefix(folded, beginning) }
	hasEnding := func(ending string) bool { return strings.HasSuffix(folded, ending) }
	hasWord := func(word string) bool { return strings.Contains(folded, word) }
	return slices.Contains(untouchedPaths, path) ||
		slices.Contains(contentFolders, path) ||
		slices.ContainsFunc(untouchedBeginnings, hasBeginning) ||
		slices.ContainsFunc(untouchedEndings, hasEnding) ||
		slices.ContainsFunc(privateWords, hasWord)
}
