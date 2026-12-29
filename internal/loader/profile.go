package loader

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
)

// profileOf reads which version the profile of a launcher starts, from the folder where it has the
// game. The ID is the name of the folder of the profile, which is how the launchers call it.
func profileOf(minecraft string) Version {
	profile := minecraft
	if slices.Contains([]string{"minecraft", ".minecraft"}, filepath.Base(minecraft)) {
		profile = filepath.Dir(minecraft)
	}
	found := cmp.Or(readComponents(profile), readInstance(profile))
	found.ID = filepath.Base(profile)
	return found
}

// components are the names of the loaders in https://meta.prismlauncher.org
var components = map[string]instance.Loader{
	"net.fabricmc.fabric-loader": "fabric",
	"org.quiltmc.quilt-loader":   "quilt",
	"net.minecraftforge":         "forge",
	"net.neoforged":              "neoforge",
}

// readComponents is for Prism Launcher, PolyMC, and MultiMC.
func readComponents(profile string) Version {
	var file struct {
		Components []struct {
			ID         string `json:"uid"`
			Version    string `json:"version"`
			IsDisabled bool   `json:"disabled"`
		} `json:"components"`
	}
	readJSON(filepath.Join(profile, "mmc-pack.json"), &file)
	found := Version{Target: instance.Target{Loader: instance.Vanilla}}
	for _, component := range file.Components {
		loader, isLoader := components[component.ID]
		if component.ID == "net.minecraft" {
			found.Target.Version = instance.MinecraftVersion(component.Version)
		}
		if isLoader && !component.IsDisabled {
			found.Target.Loader, found.Release = loader, component.Version
		}
	}
	if found.Target.Version == "" || changesVersion(profile) {
		return Version{}
	}
	return found
}

// changesVersion is about a choice of Prism Launcher, which goes to the newest version of the game when
// it starts.
func changesVersion(profile string) bool {
	content, _ := os.ReadFile(filepath.Join(profile, "instance.cfg"))
	return slices.Contains(strings.Fields(string(content)), "UseLatestMinecraftVersion=true")
}

// readInstance is for ATLauncher.
func readInstance(profile string) Version {
	var file struct {
		Minecraft string `json:"id"`
		Launcher  struct {
			Loader struct {
				Name    string `json:"type"`
				Version string `json:"version"`
			} `json:"loaderVersion"`
		} `json:"launcher"`
	}
	readJSON(filepath.Join(profile, "instance.json"), &file)
	if file.Minecraft == "" {
		return Version{}
	}
	loader := cmp.Or(instance.Loader(strings.ToLower(file.Launcher.Loader.Name)), instance.Vanilla)
	return Version{
		Target:  instance.Target{Version: instance.MinecraftVersion(file.Minecraft), Loader: loader},
		Release: file.Launcher.Loader.Version,
	}
}
