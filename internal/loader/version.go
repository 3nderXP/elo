// Package loader installs mod loaders where the launchers that share one folder of the game look
// for them.
package loader

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/manifest"
)

const versionsFolder = "versions"

var numbered = regexp.MustCompile(`^\d+(\.\d+)+$`)

// Version is one of the game that a launcher can start.
type Version struct {
	ID     string
	Target instance.Target
	// Release is the one of the loader. It is empty when the file does not tell it.
	Release string
}

// Read returns a version without a target when the file does not help. One of a mod loader tells
// the version of the game that it extends.
func Read(minecraft, id string) Version {
	var file versionFile
	if filepath.IsLocal(id) {
		readJSON(pathOf(minecraft, id), &file)
	}
	game := cmp.Or(file.Extends, file.Jar)
	for _, loader := range []instance.Loader{"neoforge", "fabric", "quilt", "forge"} {
		if game != "" && strings.Contains(strings.ToLower(id), string(loader)) {
			loader = file.renamed(loader)
			target := instance.Target{Version: instance.MinecraftVersion(game), Loader: loader}
			return Version{ID: id, Target: target, Release: file.releaseOf(target)}
		}
	}
	version := cmp.Or(game, id)
	if !numbered.MatchString(version) {
		return Version{ID: id}
	}
	return Version{ID: id, Target: instance.Target{Version: instance.MinecraftVersion(version), Loader: instance.Vanilla}}
}

// Installed leaves out what is not a version of the game.
func Installed(minecraft string) []Version {
	entries, _ := os.ReadDir(filepath.Join(minecraft, versionsFolder))
	var found []Version
	for _, entry := range entries {
		if version := Read(minecraft, entry.Name()); version.Target.Version != "" {
			found = append(found, version)
		}
	}
	return found
}

// serves accepts a newer release of the loader, and one that is not known, because Elo installs
// nothing without being sure that it is missing.
func (v Version) serves(target instance.Target, release string) bool {
	if v.Target != target {
		return false
	}
	return release == "" || v.Release == "" || compareReleases(v.Release, release) >= 0
}

// compareReleases takes what it cannot read as equal.
func compareReleases(first, second string) int {
	result, _ := manifest.Compare(first, second)
	return result
}

func pathOf(minecraft, id string) string {
	return filepath.Join(minecraft, versionsFolder, id, id+".json")
}
