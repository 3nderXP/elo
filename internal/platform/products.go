package platform

import (
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/launcher"
)

// product is a launcher that Elo recognizes.
type product struct {
	name string
	// aliases are other names in the menu of the system.
	aliases []string
	// command is empty when it has none.
	command string
	// hasProfiles is true for the ones with one folder of the game for each profile.
	hasProfiles bool
	// listsInstallations is true for the ones that read launcher_profiles.json. See
	// https://docs.skmedix.pl/modding/mod-loaders/fabric
	listsInstallations bool
}

var products = []product{
	{name: "Minecraft Launcher", aliases: []string{"Minecraft"}, command: "minecraft-launcher", listsInstallations: true},
	{name: "Legacy Launcher", command: "legacylauncher"},
	{name: "TLauncher", command: "tlauncher"},
	{name: "SKlauncher", command: "sklauncher", listsInstallations: true},
	{name: "Shiginima Launcher"},
	{name: "HMCL", aliases: []string{"Hello Minecraft! Launcher"}, command: "hmcl"},
	{name: "Prism Launcher", command: "prismlauncher", hasProfiles: true},
	{name: "PolyMC", command: "polymc", hasProfiles: true},
	{name: "MultiMC", command: "multimc", hasProfiles: true},
	{name: "ATLauncher", command: "atlauncher", hasProfiles: true},
	{name: "GDLauncher", command: "gdlauncher", hasProfiles: true},
	{name: "Modrinth App", command: "modrinth-app", hasProfiles: true},
	{name: "CurseForge", command: "curseforge", hasProfiles: true},
}

func (p product) at(path, name string) launcher.Launcher {
	return launcher.Launcher{
		Name: name, Path: path, Product: p.name, HasProfiles: p.hasProfiles, ListsInstallations: p.listsInstallations,
	}
}

func (p product) isCalled(name string) bool {
	return slices.ContainsFunc(append([]string{p.name}, p.aliases...), func(known string) bool {
		return launcher.Simplified(known) == launcher.Simplified(name)
	})
}

// begins recognizes a file that also has a version in its name, such as TLauncher-2.9.jar.
func (p product) begins(name string) bool {
	simplified := launcher.Simplified(name)
	isInstaller := strings.Contains(simplified, "setup") || strings.Contains(simplified, "installer")
	return !isInstaller && strings.HasPrefix(simplified, launcher.Simplified(p.name))
}

func productWhere(isIt func(product) bool) (found product, exists bool) {
	index := slices.IndexFunc(products, isIt)
	if index < 0 {
		return product{}, false
	}
	return products[index], true
}

func recognize(name string) (found product, exists bool) {
	return productWhere(func(one product) bool { return one.isCalled(name) || one.begins(name) })
}
