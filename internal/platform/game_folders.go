package platform

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/launcher"
)

// Folders returns the places of the game that exist, starting with the usual one.
func (l Launchers) Folders() []launcher.Folder {
	var found []launcher.Folder
	for _, candidate := range slices.Concat(l.usualFolders(), l.configuredFolders(), l.sandboxedFolders(), l.profileFolders()) {
		path, err := filepath.EvalSymlinks(candidate.Path)
		if err != nil || !isFolder(path) {
			continue
		}
		candidate.Path = path
		if !slices.ContainsFunc(found, func(other launcher.Folder) bool { return other.Path == path }) {
			found = append(found, candidate)
		}
	}
	return found
}

func isFolder(path string) bool {
	description, err := os.Stat(path)
	return err == nil && description.IsDir()
}

// usualFolders has the one of the official launcher. See
// https://minecraft.wiki/w/.minecraft
func (l Launchers) usualFolders() []launcher.Folder {
	switch l.desktop.system {
	case "darwin":
		return []launcher.Folder{{Path: filepath.Join(l.desktop.programData(), "minecraft")}}
	case "windows":
		return []launcher.Folder{{Path: filepath.Join(l.desktop.programData(), ".minecraft")}}
	}
	return []launcher.Folder{{Path: filepath.Join(l.desktop.home(), ".minecraft")}}
}

// configuredFolders are the ones that the user chose in Legacy Launcher and TLauncher, which
// share the place of their settings.
func (l Launchers) configuredFolders() []launcher.Folder {
	var found []launcher.Folder
	for _, folder := range []string{l.desktop.home(), l.desktop.programData()} {
		files, _ := filepath.Glob(filepath.Join(folder, ".tlauncher", "*.properties"))
		for _, file := range files {
			path, exists := valueIn(file, "minecraft.gamedir")
			if !exists {
				continue
			}
			product := "TLauncher"
			if strings.HasPrefix(filepath.Base(file), "legacy") {
				product = "Legacy Launcher"
			}
			found = append(found, launcher.Folder{Path: escapedPath.Replace(path), Product: product})
		}
	}
	return found
}

// escapedPath undoes what a .properties file of Java does to a path of Windows.
var escapedPath = strings.NewReplacer(`\\`, `\`, `\:`, ":", `\ `, " ")

// sandboxedFolders are of programs that came from Flatpak.
func (l Launchers) sandboxedFolders() []launcher.Folder {
	programs := filepath.Join(l.desktop.home(), ".var", "app")
	found := []launcher.Folder{{Path: filepath.Join(programs, "ch.tlaun.TL", "data", "game"), Product: "Legacy Launcher"}}
	paths, _ := filepath.Glob(filepath.Join(programs, "*", ".minecraft"))
	for _, path := range paths {
		program := filepath.Base(filepath.Dir(path))
		name := program[strings.LastIndex(program, ".")+1:]
		if known, exists := recognize(name); exists {
			name = known.name
		}
		found = append(found, launcher.Folder{Path: path, Product: name})
	}
	return found
}

// profileLayout is where a launcher keeps its profiles, inside the data of the programs.
type profileLayout struct {
	product string
	// flatpak is the name of the program there, if it exists.
	flatpak string
	path    string
}

var profileLayouts = []profileLayout{
	{product: "Prism Launcher", flatpak: "org.prismlauncher.PrismLauncher", path: "PrismLauncher/instances"},
	{product: "PolyMC", flatpak: "org.polymc.PolyMC", path: "PolyMC/instances"},
	{product: "MultiMC", path: "multimc/instances"},
	{product: "Modrinth App", flatpak: "com.modrinth.ModrinthApp", path: "ModrinthApp/profiles"},
	// https://gdlauncher.com/docs/runtime-path-vs-app-data
	{product: "GDLauncher", path: "gdlauncher_carbon/data/instances"},
	{product: "ATLauncher", flatpak: "com.atlauncher.ATLauncher", path: "ATLauncher/instances"},
}

func (l Launchers) profileFolders() []launcher.Folder {
	var found []launcher.Folder
	for _, layout := range profileLayouts {
		found = append(found, profilesIn(filepath.Join(l.desktop.programData(), layout.path), layout.product)...)
		if layout.flatpak != "" {
			sandbox := filepath.Join(l.desktop.home(), ".var", "app", layout.flatpak, "data")
			found = append(found, profilesIn(filepath.Join(sandbox, layout.path), layout.product)...)
		}
	}
	for _, parent := range []string{l.desktop.home(), l.desktop.userFolder("Documents")} {
		found = append(found, profilesIn(filepath.Join(parent, "curseforge", "minecraft", "Instances"), "CurseForge")...)
	}
	for _, portable := range l.portable() {
		if portable.HasProfiles {
			found = append(found, profilesIn(filepath.Join(filepath.Dir(portable.Path), "instances"), portable.Product)...)
		}
	}
	return found
}

func profilesIn(parent, product string) []launcher.Folder {
	entries, _ := os.ReadDir(parent)
	var found []launcher.Folder
	for _, entry := range entries {
		profile := filepath.Join(parent, entry.Name())
		if strings.HasPrefix(entry.Name(), ".") || strings.HasPrefix(entry.Name(), "_") || !isFolder(profile) {
			continue
		}
		found = append(found, launcher.Folder{Path: gameInside(profile), Product: product, Profile: nameOfProfile(profile)})
	}
	return found
}

// gameInside returns the profile itself in the launchers that have the game right there.
func gameInside(profile string) string {
	for _, name := range []string{"minecraft", ".minecraft", "instance"} {
		if path := filepath.Join(profile, name); isFolder(path) {
			return path
		}
	}
	return profile
}

// nameOfProfile is the name of the folder where the launcher does not have another one.
func nameOfProfile(profile string) string {
	if name, exists := valueIn(filepath.Join(profile, "instance.cfg"), "name"); exists && name != "" {
		return name
	}
	return filepath.Base(profile)
}
