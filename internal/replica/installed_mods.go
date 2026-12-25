package replica

import (
	"archive/zip"
	"encoding/json"
	"io"
	"path/filepath"
	"regexp"

	"github.com/3nderXP/elo/internal/instance"
)

const largestDescription = 1 << 20

var (
	tomlSection   = regexp.MustCompile(`(?m)^\s*\[\[`)
	aboutTheGame  = regexp.MustCompile(`(?m)^\s*modId\s*=\s*["']minecraft["']`)
	rangeOfTheMod = regexp.MustCompile(`(?m)^\s*versionRange\s*=\s*["']([^"']+)["']`)
)

// installedMod has what one mod requires of the game in each mod loader.
type installedMod map[instance.Loader]requirement

// supports knows that Quilt also runs the mods of Fabric.
func (m installedMod) supports(target instance.Target) bool {
	loader := target.Loader
	if loader == "quilt" {
		loader = "fabric"
	}
	accepts, isKnown := m[loader]
	return isKnown && accepts(string(target.Version))
}

// modsIn leaves out the mods that do not tell which game they need.
func modsIn(folder string) []installedMod {
	paths, _ := filepath.Glob(filepath.Join(folder, "*.jar"))
	var mods []installedMod
	for _, path := range paths {
		if mod := readMod(path); len(mod) > 0 {
			mods = append(mods, mod)
		}
	}
	return mods
}

func readMod(path string) installedMod {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer archive.Close()
	mod := installedMod{}
	if required := requiredByFabric(contentOf(archive, "fabric.mod.json")); required != nil {
		mod["fabric"] = required
	}
	if required := requiredByForge(contentOf(archive, "META-INF/mods.toml")); required != nil {
		mod["forge"], mod["neoforge"] = required, required
	}
	if required := requiredByForge(contentOf(archive, "META-INF/neoforge.mods.toml")); required != nil {
		mod["neoforge"] = required
	}
	return mod
}

func contentOf(archive *zip.ReadCloser, name string) []byte {
	file, err := archive.Open(name)
	if err != nil {
		return nil
	}
	defer file.Close()
	content, _ := io.ReadAll(io.LimitReader(file, largestDescription))
	return content
}

func requiredByFabric(description []byte) requirement {
	var mod struct {
		Depends struct {
			Minecraft any `json:"minecraft"`
		} `json:"depends"`
	}
	if err := json.Unmarshal(description, &mod); err != nil {
		return nil
	}
	switch required := mod.Depends.Minecraft.(type) {
	case string:
		return fabricRequirement(required)
	case []any:
		var alternatives []requirement
		for _, alternative := range required {
			text, _ := alternative.(string)
			alternatives = append(alternatives, fabricRequirement(text))
		}
		return anyOf(alternatives)
	}
	return nil
}

func requiredByForge(description []byte) requirement {
	for _, section := range tomlSection.Split(string(description), -1) {
		found := rangeOfTheMod.FindStringSubmatch(section)
		if found != nil && aboutTheGame.MatchString(section) {
			return forgeRequirement(found[1])
		}
	}
	return nil
}
