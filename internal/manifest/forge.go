package manifest

import (
	"cmp"
	"encoding/json"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	jarManifest     = "META-INF/MANIFEST.MF"
	versionOfTheJar = "${file.jarVersion}"
)

// https://docs.neoforged.net/docs/gettingstarted/modfiles
type forgeDescription struct {
	Mods []struct {
		ID       string   `toml:"modId"`
		Version  string   `toml:"version"`
		Name     string   `toml:"displayName"`
		Provides []string `toml:"provides"`
	} `toml:"mods"`
	Dependencies map[string][]forgeDependency `toml:"dependencies"`
}

type forgeDependency struct {
	ID string `toml:"modId"`
	// IsMandatory is from Forge, and Type from NeoForge.
	IsMandatory *bool  `toml:"mandatory"`
	Type        string `toml:"type"`
	Versions    string `toml:"versionRange"`
	Side        string `toml:"side"`
}

func (d forgeDependency) kind() (kind Kind, matters bool) {
	if strings.EqualFold(d.Side, "SERVER") {
		return "", false
	}
	if d.IsMandatory != nil && !*d.IsMandatory && d.Type == "" {
		return Optional, true
	}
	switch strings.ToLower(cmp.Or(d.Type, "required")) {
	case "required":
		return Required, true
	case "optional":
		return Optional, true
	case "incompatible":
		return Incompatible, true
	}
	return "", false
}

func parseForge(text []byte, archive entries) (description, error) {
	var read forgeDescription
	if err := toml.Unmarshal(text, &read); err != nil {
		return description{}, err
	}
	var found description
	for _, described := range read.Mods {
		mod := Mod{ID: described.ID, Name: described.Name, Version: described.Version, Aliases: described.Provides}
		if mod.Version == versionOfTheJar {
			mod.Version = archive.implementationVersion()
		}
		for _, dependency := range read.Dependencies[described.ID] {
			if kind, matters := dependency.kind(); matters {
				mod.Relations = append(mod.Relations, Relation{ID: dependency.ID, Kind: kind, Accepts: mavenRange(dependency.Versions)})
			}
		}
		found.mods = append(found.mods, mod)
	}
	return found, nil
}

func (e entries) implementationVersion() string {
	content, _, _ := e.read(jarManifest, largestDescription)
	for line := range strings.Lines(string(content)) {
		if version, found := strings.CutPrefix(line, "Implementation-Version:"); found {
			return strings.TrimSpace(version)
		}
	}
	return ""
}

// parseOldForge reads the file of versions before 1.13. Only its name and version help:
// the rest was in the code of the mod, and many files kept the identifier of the example.
func parseOldForge(text []byte, _ entries) (description, error) {
	type oldMod struct {
		Name    string
		Version string
	}
	var mods []oldMod
	if err := decode(text, &mods); err != nil {
		var list struct {
			Mods json.RawMessage `json:"modList"`
		}
		if err := decode(text, &list); err != nil {
			return description{}, err
		}
		if err := decode(list.Mods, &mods); err != nil {
			return description{}, err
		}
	}
	var found description
	for _, old := range mods {
		if strings.Contains(old.Version, "$") {
			old.Version = ""
		}
		found.mods = append(found.mods, Mod{Name: old.Name, Version: old.Version})
	}
	return found, nil
}
