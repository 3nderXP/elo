package concept

import (
	"image"
	"image/color"
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/picture"
)

// instance is sample content. Nothing here comes from the computer of the user.
type instance struct {
	name    string
	version string
	loader  string
	addons  int
	worlds  int
}

var sampleInstances = []instance{
	{"Cozy Valley", "1.21.1", "Fabric", 84, 3},
	{"Steam & Gears", "1.20.1", "Forge", 212, 1},
	{"Vanilla Plus", "1.21.4", "Fabric", 31, 5},
	{"Sky Islands", "1.19.2", "Forge", 147, 2},
	{"Dungeon Nights", "1.20.1", "NeoForge", 176, 1},
	{"Old Times", "1.7.10", "Forge", 58, 4},
	{"With Friends", "1.21.1", "Quilt", 40, 1},
}

type sampleAddon struct {
	name    string
	version string
	about   string
	kind    addon.Type
}

var sampleAddons = []sampleAddon{
	{"Sodium", "0.6.13", "A fast rendering engine that makes the game run smoother and fixes many graphical problems.", addon.Mod},
	{"Lithium", "0.14.3", "Makes the physics, the creatures, and the ticking of blocks faster, without changing how they work.", addon.Mod},
	{"Iris Shaders", "1.8.8", "Loads shader packs, and works together with Sodium.", addon.Mod},
	{"Just Enough Items", "19.21.0", "Shows every item and its recipes.", addon.Mod},
	{"Farmer's Delight", "1.2.7", "More things to grow, to cook, and to eat.", addon.Mod},
	{"Complementary Shaders", "5.4", "Soft light and clear water that keep the look of the game.", addon.Shader},
	{"Faithful 32x", "1.21.1", "The textures of the game with twice the details.", addon.ResourcePack},
	{"Mod Menu", "11.0.3", "A list of the installed mods, with their settings.", addon.Mod},
	{"Waystones", "21.1.17", "Stones that take you back to where you have been.", addon.Mod},
}

// icon has another color for each addon, as the real ones do.
func (a sampleAddon) icon() image.Image {
	tints := []string{"#58B368", "#B58CD9", "#F2A65A", "#5AA9E6", "#D65A5A", "#E6C229"}
	art := picture.ForAddon(a.kind)
	tint := rgb(tints[slices.Index(sampleAddons, a)%len(tints)])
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
