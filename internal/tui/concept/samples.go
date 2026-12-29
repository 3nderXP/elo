package concept

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/picture"
)

type instance struct {
	name    string
	version string
	loader  string
	// addons is how many of the sample ones it has.
	addons int
	worlds int
	days   int // since it was played
}

func sampleInstances() []instance {
	return []instance{
		{"Cozy Valley", "1.21.1", "Fabric", len(sampleAddons), 3, 1},
		{"Steam & Gears", "1.20.1", "Forge", 11, 1, 4},
		{"Vanilla Plus", "1.21.4", "Fabric", 9, 5, 12},
		{"Sky Islands", "1.19.2", "Forge", 7, 2, 30},
		{"Dungeon Nights", "1.20.1", "NeoForge", 12, 1, 41},
		{"Old Times", "1.7.10", "Forge", 0, 1, 90},
		{"With Friends", "1.21.1", "Quilt", 8, 1, 120},
	}
}

type sampleAddon struct {
	name    string
	version string
	about   string
	kind    addon.Type
	needs   []string
	origin  addon.Origin
	state   addon.State
	// newer is the version that an update has.
	newer     string
	isPinned  bool
	kilobytes int
	downloads int // thousands
}

func (a sampleAddon) file() string {
	folder := map[addon.Type]string{addon.Mod: "mods", addon.Shader: "shaderpacks", addon.ResourcePack: "resourcepacks"}[a.kind]
	ending := map[addon.Type]string{addon.Mod: ".jar"}[a.kind]
	return folder + "/" + strings.ToLower(strings.ReplaceAll(a.name, " ", "-")) + cmp.Or(ending, ".zip")
}

// sampleAddons starts with what others need, so any part of it is complete.
var sampleAddons = []sampleAddon{
	{name: "Fabric API", version: "0.115.0", about: "Common hooks that most of the other mods use.", kind: addon.Mod, origin: addon.Needed, kilobytes: 2210, downloads: 98200},
	{name: "Sodium", version: "0.6.13", newer: "0.6.14", about: "A fast rendering engine that makes the game run smoother and fixes many graphical problems.", kind: addon.Mod, needs: []string{"Fabric API"}, origin: addon.Chosen, kilobytes: 1180, downloads: 74100},
	{name: "Iris Shaders", version: "1.8.8", about: "Loads shader packs, and works together with Sodium.", kind: addon.Mod, needs: []string{"Sodium"}, origin: addon.Chosen, kilobytes: 2730, downloads: 52800},
	{name: "Lithium", version: "0.14.3", about: "Makes the physics, the creatures, and the ticking of blocks faster, without changing how they work.", kind: addon.Mod, origin: addon.Chosen, kilobytes: 760, downloads: 44900},
	{name: "Text Placeholder API", version: "2.4.2", about: "Lets mods put values in the middle of texts.", kind: addon.Mod, needs: []string{"Fabric API"}, origin: addon.Needed, kilobytes: 160, downloads: 21300},
	{name: "Mod Menu", version: "11.0.3", about: "A list of the installed mods, with their settings.", kind: addon.Mod, needs: []string{"Fabric API", "Text Placeholder API"}, origin: addon.Chosen, kilobytes: 990, downloads: 61000},
	{name: "Just Enough Items", version: "19.21.0", about: "Shows every item and its recipes.", kind: addon.Mod, origin: addon.Chosen, isPinned: true, kilobytes: 1340, downloads: 33700},
	{name: "Balm", version: "21.0.20", about: "What the mods of the same author share.", kind: addon.Mod, needs: []string{"Fabric API"}, origin: addon.Needed, kilobytes: 540, downloads: 28400},
	{name: "Waystones", version: "21.1.17", newer: "21.1.20", about: "Stones that take you back to where you have been.", kind: addon.Mod, needs: []string{"Balm", "Fabric API"}, origin: addon.Chosen, kilobytes: 1070, downloads: 25600},
	{name: "Farmer's Delight", version: "1.2.7", about: "More things to grow, to cook, and to eat.", kind: addon.Mod, needs: []string{"Fabric API"}, origin: addon.Chosen, state: addon.Missing, kilobytes: 3820, downloads: 19800},
	{name: "My tweaks", version: "-", about: "", kind: addon.Mod, state: addon.External, kilobytes: 24},
	{name: "Complementary Shaders", version: "5.4", about: "Soft light and clear water that keep the look of the game.", kind: addon.Shader, needs: []string{"Iris Shaders"}, origin: addon.Chosen, kilobytes: 480, downloads: 31200},
	{name: "Faithful 32x", version: "1.21.1", about: "The textures of the game with twice the details.", kind: addon.ResourcePack, origin: addon.Chosen, kilobytes: 11900, downloads: 27500},
}

// samplePacks and more addons are only in the search.
var samplePacks = []sampleAddon{
	{name: "Quiet Farms", version: "3.2", about: "Farming, cooking, and decoration, without monsters at night.", kind: addon.Modpack, downloads: 1800},
	{name: "Rails and Engines", version: "1.9.4", about: "Build machines that move, and cross the map by train.", kind: addon.Modpack, downloads: 3400},
	{name: "Smooth Start", version: "7.0", about: "The game as it is, only faster and with shaders ready.", kind: addon.Modpack, downloads: 6100},
}

var sampleResults = slices.Concat([]sampleAddon{
	{name: "Xaero's Minimap", version: "25.2.0", about: "A small map at the corner, with marks where you want to come back.", kind: addon.Mod, downloads: 57300},
	{name: "Jade", version: "15.10.0", about: "Tells the name of what you are looking at.", kind: addon.Mod, downloads: 30100},
	{name: "Create Fabric", version: "0.5.1", about: "Moving machines, belts, and trains.", kind: addon.Mod, needs: []string{"Fabric API"}, downloads: 15900},
	{name: "Simple Voice Chat", version: "2.5.30", about: "Talk to who is near you in the world.", kind: addon.Mod, needs: []string{"Fabric API"}, downloads: 41700},
}, slices.DeleteFunc(slices.Clone(sampleAddons), func(a sampleAddon) bool { return a.state == addon.External }), []sampleAddon{
	{name: "Bliss Shader", version: "2.1", about: "Volumetric clouds and long sunsets.", kind: addon.Shader, needs: []string{"Iris Shaders"}, downloads: 8700},
	{name: "Fresh Animations", version: "1.9.2", about: "Creatures that move in a more natural way.", kind: addon.ResourcePack, downloads: 23100},
}, samplePacks)

func addonNamed(name string) sampleAddon {
	at := slices.IndexFunc(sampleResults, func(a sampleAddon) bool { return a.name == name })
	if at < 0 {
		return sampleAddon{name: name}
	}
	return sampleResults[at]
}

// icon has another color for each addon, as the real ones do.
func (a sampleAddon) icon() image.Image {
	tints := []string{"#E3D2AE", "#58B368", "#B58CD9", "#8E9BE8", "#F2A65A", "#5AA9E6", "#D65A5A", "#E6C229"}
	place := 0
	for _, letter := range a.name {
		place += int(letter)
	}
	art := picture.ForAddon(a.kind)
	tint := rgb(tints[place%len(tints)])
	tinted := image.NewRGBA(art.Bounds())
	for y := art.Bounds().Min.Y; y < art.Bounds().Max.Y; y++ {
		for x := art.Bounds().Min.X; x < art.Bounds().Max.X; x++ {
			pixel := color.RGBAModel.Convert(art.At(x, y)).(color.RGBA)
			if pixel.A > 0 {
				tinted.Set(x, y, mix(pixel, tint, 45))
			}
		}
	}
	return tinted
}

// relation is a branch of the tree of an addon, as in the program. A heading has no addon.
type relation struct {
	depth   int
	heading string
	name    string
}

// needsOf shows each addon once, right below what needs it.
func needsOf(selected sampleAddon, depth int, seen map[string]bool) []relation {
	var found []relation
	for _, name := range selected.needs {
		if seen[name] {
			continue
		}
		seen[name] = true
		found = append(found, relation{depth: depth, name: name})
		found = append(found, needsOf(addonNamed(name), depth+1, seen)...)
	}
	return found
}

func usersOf(name string, among []sampleAddon) []string {
	var users []string
	for _, one := range among {
		if slices.Contains(one.needs, name) {
			users = append(users, one.name)
		}
	}
	return users
}
