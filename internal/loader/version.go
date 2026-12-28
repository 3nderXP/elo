// Package loader installs mod loaders where the launchers that share one folder of the game look
// for them.
package loader

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/3nderXP/elo/internal/instance"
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
			target := instance.Target{Version: instance.MinecraftVersion(game), Loader: loader}
			return Version{ID: id, Target: target, Release: file.releaseOf(loader)}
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

func compareReleases(first, second string) int { return semver.Compare("v"+first, "v"+second) }

func pathOf(minecraft, id string) string {
	return filepath.Join(minecraft, versionsFolder, id, id+".json")
}

type versionFile struct {
	ID        string `json:"id"`
	MainClass string `json:"mainClass"`
	Extends   string `json:"inheritsFrom"`
	// Jar replaces inheritsFrom in launchers that join the two files, such as TLauncher.
	Jar       string `json:"jar"`
	Libraries []struct {
		Name string `json:"name"`
	} `json:"libraries"`
}

var libraries = map[instance.Loader]string{
	"fabric": "net.fabricmc:fabric-loader:",
	"quilt":  "org.quiltmc:quilt-loader:",
}

// CanInstall is false for the loaders that need a program of their own to be installed.
func CanInstall(loader instance.Loader) bool {
	_, isKnown := libraries[loader]
	return isKnown
}

func (f versionFile) releaseOf(loader instance.Loader) string {
	name, isKnown := libraries[loader]
	if !isKnown {
		return ""
	}
	for _, library := range f.Libraries {
		if release, isLoader := strings.CutPrefix(library.Name, name); isLoader {
			return release
		}
	}
	return ""
}

// readJSON leaves the value empty when the file does not help.
func readJSON(path string, value any) {
	content, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(content, value)
	}
}
