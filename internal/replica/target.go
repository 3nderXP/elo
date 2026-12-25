package replica

import (
	"cmp"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
)

// The mod loaders say what they start in the first lines of the log.
const beginningOfLog = 64 << 10

var (
	fabricOrQuilt = regexp.MustCompile(`Loading Minecraft (\S+) with (Fabric|Quilt) Loader (\S+)`)
	modernForge   = regexp.MustCompile(`--fml\.mcVersion, ([^,\]\s]+)`)
	forgeVersion  = regexp.MustCompile(`--fml\.(neoForge|forge)Version, ([^,\]\s]+)`)
	oldForge      = regexp.MustCompile(`Forge Mod Loader version (\S+) for Minecraft (\S+) loading`)
	release       = regexp.MustCompile(`^\d+(\.\d+)+$`)
)

// game is what the user played, with the version of the mod loader when it is known.
type game struct {
	instance.Target
	loaderVersion string
}

// detectTarget guesses what the files of the user are for. The mods decide, because the last
// game may have been with an instance. Without mods, it is the last game, and then the
// profiles of the official launcher. It is empty when nothing tells.
func detectTarget(minecraft string) instance.Target {
	played := lastGame(minecraft).Target
	if mods := modsIn(filepath.Join(minecraft, "mods")); len(mods) > 0 {
		return targetOfMods(mods, append([]instance.Target{played}, installedTargets(minecraft)...))
	}
	if played.Version != "" {
		return played
	}
	return targetInProfiles(minecraft)
}

// targetOfMods chooses what most mods accept. The first of the candidates wins a tie.
func targetOfMods(mods []installedMod, candidates []instance.Target) instance.Target {
	var best instance.Target
	most := len(mods) / 2
	for _, candidate := range candidates {
		count := 0
		for _, mod := range mods {
			if mod.supports(candidate) {
				count++
			}
		}
		if count > most {
			best, most = candidate, count
		}
	}
	return best
}

// installedTargets starts with the newest version of the game.
func installedTargets(minecraft string) []instance.Target {
	entries, _ := os.ReadDir(filepath.Join(minecraft, "versions"))
	var targets []instance.Target
	for _, entry := range entries {
		if target := targetOfVersion(minecraft, entry.Name()); target.Version != "" {
			targets = append(targets, target)
		}
	}
	slices.SortStableFunc(targets, func(first, second instance.Target) int {
		return compareVersions(string(second.Version), string(first.Version))
	})
	return targets
}

func lastGame(minecraft string) game {
	file, err := os.Open(filepath.Join(minecraft, "logs", "latest.log"))
	if err != nil {
		return game{}
	}
	defer file.Close()
	content, _ := io.ReadAll(io.LimitReader(file, beginningOfLog))
	log := string(content)
	if match := fabricOrQuilt.FindStringSubmatch(log); match != nil {
		return game{targetOf(match[1], strings.ToLower(match[2])), match[3]}
	}
	loader := forgeVersion.FindStringSubmatch(log)
	if match := modernForge.FindStringSubmatch(log); match != nil && loader != nil {
		return game{targetOf(match[1], strings.ToLower(loader[1])), loader[2]}
	}
	if match := oldForge.FindStringSubmatch(log); match != nil {
		return game{targetOf(match[2], "forge"), match[1]}
	}
	return game{}
}

// LoaderVersion is the one recorded in the instance or, if the last game was for the same
// target, the one that it used. It is empty when neither tells.
func (m Manager) LoaderVersion(name instance.Name) string {
	if recorded := m.library.LoaderVersion(name); recorded != "" {
		return recorded
	}
	found, err := m.library.Find(name)
	if err != nil {
		return ""
	}
	chosen, err := settings.Load(m.home)
	if err != nil {
		return ""
	}
	minecraft, err := chosen.MinecraftDirectory()
	if err != nil {
		return ""
	}
	if played := lastGame(minecraft); played.Target == found.Target() {
		return played.loaderVersion
	}
	return ""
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
		// Jar replaces inheritsFrom in launchers that join the two files, such as TLauncher.
		Jar string `json:"jar"`
	}
	if filepath.IsLocal(id) {
		readJSON(filepath.Join(minecraft, "versions", id, id+".json"), &installed)
	}
	game := cmp.Or(installed.Extends, installed.Jar)
	for _, loader := range []string{"neoforge", "fabric", "quilt", "forge"} {
		if game != "" && strings.Contains(strings.ToLower(id), loader) {
			return targetOf(game, loader)
		}
	}
	version := cmp.Or(game, id)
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
