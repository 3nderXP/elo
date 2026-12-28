package loader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
)

type versionFile struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	MainClass string `json:"mainClass"`
	Extends   string `json:"inheritsFrom"`
	// Jar replaces inheritsFrom in launchers that join the two files, such as TLauncher.
	Jar       string `json:"jar"`
	Libraries []struct {
		Name string `json:"name"`
	} `json:"libraries"`
	Arguments struct {
		// Game also has objects, for what only some computers need.
		Game []any `json:"game"`
	} `json:"arguments"`
}

// mark is how a loader shows its release in the file of a version.
type mark struct {
	libraries []string
	// startsWithGame is true when the library has "1.20.1-47.4.32", and not only the release.
	startsWithGame bool
	arguments      []string
	hasInstaller   bool
}

var marks = map[instance.Loader]mark{
	"fabric": {libraries: []string{"net.fabricmc:fabric-loader:"}},
	"quilt":  {libraries: []string{"org.quiltmc:quilt-loader:"}},
	"forge": {
		libraries:      []string{"net.minecraftforge:forge:", "net.minecraftforge:fmlloader:"},
		startsWithGame: true, arguments: []string{"--fml.forgeVersion"}, hasInstaller: true,
	},
	// Its first versions, for Minecraft 1.20.1, still had the names of Forge.
	"neoforge": {arguments: []string{"--fml.neoForgeVersion", "--fml.forgeVersion"}, hasInstaller: true},
}

// CanInstall is false for a loader that Elo does not know.
func CanInstall(loader instance.Loader) bool {
	_, isKnown := marks[loader]
	return isKnown
}

// renamed recognizes the first versions of NeoForge.
func (f versionFile) renamed(loader instance.Loader) instance.Loader {
	if loader == "forge" && f.release([]string{"net.neoforged.fancymodloader:loader:"}) != "" {
		return "neoforge"
	}
	return loader
}

func (f versionFile) releaseOf(target instance.Target) string {
	known := marks[target.Loader]
	for _, name := range known.arguments {
		if release := f.argument(name); release != "" {
			return release
		}
	}
	release := f.release(known.libraries)
	if !known.startsWithGame {
		return release
	}
	release, _ = strings.CutPrefix(release, string(target.Version)+"-")
	release, _, _ = strings.Cut(release, ":")
	release, _, _ = strings.Cut(release, "-")
	return release
}

func (f versionFile) release(names []string) string {
	for _, library := range f.Libraries {
		for _, name := range names {
			if release, isLoader := strings.CutPrefix(library.Name, name); isLoader {
				return release
			}
		}
	}
	return ""
}

func (f versionFile) argument(name string) string {
	position := slices.Index(f.Arguments.Game, any(name))
	if position < 0 || position+1 >= len(f.Arguments.Game) {
		return ""
	}
	value, _ := f.Arguments.Game[position+1].(string)
	return value
}

func read(minecraft, id string) versionFile {
	var file versionFile
	if filepath.IsLocal(id) {
		readJSON(pathOf(minecraft, id), &file)
	}
	return file
}

// readJSON leaves the value empty when the file does not help.
func readJSON(path string, value any) {
	content, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(content, value)
	}
}
