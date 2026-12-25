package replica

import (
	"cmp"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/3nderXP/elo/internal/instance"
)

// The mod loaders say what they start in the first lines of the log.
const beginningOfLog = 64 << 10

var (
	fabricOrQuilt = regexp.MustCompile(`Loading Minecraft (\S+) with (Fabric|Quilt) Loader`)
	modernForge   = regexp.MustCompile(`--fml\.mcVersion, ([^,\]\s]+)`)
	oldForge      = regexp.MustCompile(`Forge Mod Loader version \S+ for Minecraft (\S+) loading`)
	release       = regexp.MustCompile(`^\d+(\.\d+)+$`)
)

const neoForgeArgument = "--fml.neoForgeVersion"

// detectTarget guesses what the user plays from the last game, and then from the profiles
// of the official launcher. It is empty when neither tells.
func detectTarget(minecraft string) instance.Target {
	played := targetInLog(filepath.Join(minecraft, "logs", "latest.log"))
	if played.Version != "" {
		return played
	}
	return targetInProfiles(minecraft)
}

func targetInLog(path string) instance.Target {
	file, err := os.Open(path)
	if err != nil {
		return instance.Target{}
	}
	defer file.Close()
	content, _ := io.ReadAll(io.LimitReader(file, beginningOfLog))
	log := string(content)
	if match := fabricOrQuilt.FindStringSubmatch(log); match != nil {
		return targetOf(match[1], strings.ToLower(match[2]))
	}
	if match := modernForge.FindStringSubmatch(log); match != nil {
		if strings.Contains(log, neoForgeArgument) {
			return targetOf(match[1], "neoforge")
		}
		return targetOf(match[1], "forge")
	}
	if match := oldForge.FindStringSubmatch(log); match != nil {
		return targetOf(match[1], "forge")
	}
	return instance.Target{}
}

func targetOf(version, loader string) instance.Target {
	return instance.Target{Version: instance.MinecraftVersion(version), Loader: instance.Loader(loader)}
}

type profile struct {
	Version  string    `json:"lastVersionId"`
	LastUsed time.Time `json:"lastUsed"`
}

func targetInProfiles(minecraft string) instance.Target {
	var launcher struct {
		Profiles map[string]profile `json:"profiles"`
	}
	readJSON(filepath.Join(minecraft, "launcher_profiles.json"), &launcher)
	var last profile
	for _, found := range launcher.Profiles {
		if found.LastUsed.After(last.LastUsed) {
			last = found
		}
	}
	return targetOfVersion(minecraft, last.Version)
}

// targetOfVersion reads the file of an installed version. One of a mod loader tells the
// version of the game that it extends.
func targetOfVersion(minecraft, id string) instance.Target {
	var installed struct {
		Extends string `json:"inheritsFrom"`
	}
	if filepath.IsLocal(id) {
		readJSON(filepath.Join(minecraft, "versions", id, id+".json"), &installed)
	}
	for _, loader := range []string{"neoforge", "fabric", "quilt", "forge"} {
		if installed.Extends != "" && strings.Contains(strings.ToLower(id), loader) {
			return targetOf(installed.Extends, loader)
		}
	}
	version := cmp.Or(installed.Extends, id)
	if !release.MatchString(version) {
		return instance.Target{}
	}
	return targetOf(version, string(instance.Vanilla))
}

// readJSON leaves the value empty when the file does not help.
func readJSON(path string, value any) {
	content, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(content, value)
	}
}
