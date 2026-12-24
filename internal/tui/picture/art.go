package picture

import (
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"

	"github.com/3nderXP/elo/internal/addon"
)

// The art is original. Each letter is a color of the block, and a dot is empty.
var addonArt = map[addon.Type][]string{
	addon.Mod: { // a cube
		"...aa...",
		".aaaaaa.",
		"baaaaaac",
		"bbbaaccc",
		"bbbbcccc",
		"bbbbcccc",
		".bbbccc.",
		"...bc...",
	},
	addon.ResourcePack: { // a painting
		"cccccccc",
		"caaaabbc",
		"caaaabbc",
		"caadaaac",
		"cadddaac",
		"cdddddac",
		"cddddddc",
		"cccccccc",
	},
	addon.Shader: { // a sun
		"a..aa..a",
		".a....a.",
		"..bbbb..",
		"a.bbbb.a",
		"a.bbbb.a",
		"..bbbb..",
		".a....a.",
		"a..aa..a",
	},
	addon.Modpack: { // a chest
		".cccccc.",
		"caaaaaac",
		"caaaaaac",
		"cccddccc",
		"cbbddbbc",
		"cbbbbbbc",
		"cbbbbbbc",
		"cccccccc",
	},
}

var addonColors = map[addon.Type]map[rune]color.RGBA{
	addon.Mod:          {'a': rgb(0xBCD0DB), 'b': rgb(0x7F9AA9), 'c': rgb(0x526976)},
	addon.ResourcePack: {'a': rgb(0x8FC3EA), 'b': rgb(0xF6D365), 'c': rgb(0x8A5A33), 'd': rgb(0x5E9C3F)},
	addon.Shader:       {'a': rgb(0xF2A23A), 'b': rgb(0xFFD95C)},
	addon.Modpack:      {'a': rgb(0xC98B45), 'b': rgb(0xA66E31), 'c': rgb(0x5B3A1C), 'd': rgb(0xD9D9D9)},
}

// ForAddon is the icon of an addon that has none.
func ForAddon(kind addon.Type) image.Image {
	art, known := addonArt[kind]
	if !known {
		return ForAddon(addon.Mod)
	}
	return paint(art, addonColors[kind])
}

// blockArt is a block of the landscape: a layer over a body with some spots.
var blockArt = []string{
	"abaaaaba",
	"aaaabaaa",
	"aacaaaca",
	"cacccacc",
	"ccccdccc",
	"cdcccccc",
	"ccccccdc",
	"cccdcccc",
}

var blockColors = []map[rune]color.RGBA{
	{'a': rgb(0x6FAE45), 'b': rgb(0x8CCB5E), 'c': rgb(0x8A5E3C), 'd': rgb(0x6B4529)}, // grass
	{'a': rgb(0xF4F8FC), 'b': rgb(0xD5E4F0), 'c': rgb(0x7FA9C9), 'd': rgb(0x5F88A8)}, // snow
	{'a': rgb(0xB03A3A), 'b': rgb(0xD45A4A), 'c': rgb(0x5E2327), 'd': rgb(0x431619)}, // fungus
	{'a': rgb(0xE8D9A0), 'b': rgb(0xF5EBC2), 'c': rgb(0xC9A867), 'd': rgb(0xA98849)}, // sand
	{'a': rgb(0x2FA89A), 'b': rgb(0x54CCBC), 'c': rgb(0x35506B), 'd': rgb(0x253A50)}, // reef
	{'a': rgb(0x9A6FD0), 'b': rgb(0xBD98EA), 'c': rgb(0x4B3A66), 'd': rgb(0x35284A)}, // crystal
	{'a': rgb(0xF08A2C), 'b': rgb(0xFFC04D), 'c': rgb(0x4A4246), 'd': rgb(0x332D31)}, // ember
	{'a': rgb(0xE58FB2), 'b': rgb(0xF7B8D0), 'c': rgb(0x8E6B5A), 'd': rgb(0x6E5042)}, // blossom
}

// ForInstance is the icon of an instance that has none. The name chooses the block, so
// it never changes and helps to tell the instances apart.
func ForInstance(name string) image.Image {
	hash := fnv.New32a()
	hash.Write([]byte(name))
	return paint(blockArt, blockColors[hash.Sum32()%uint32(len(blockColors))])
}

// paint makes each letter larger than any pixel of the screen, so that small sizes mix
// the colors instead of losing whole lines.
func paint(art []string, colors map[rune]color.RGBA) image.Image {
	const side = 8
	painted := image.NewRGBA(image.Rect(0, 0, len(art[0])*side, len(art)*side))
	for y, line := range art {
		for x, letter := range line {
			square := image.Rect(x*side, y*side, (x+1)*side, (y+1)*side)
			draw.Draw(painted, square, image.NewUniform(colors[letter]), image.Point{}, draw.Src)
		}
	}
	return painted
}

func rgb(value uint32) color.RGBA {
	return color.RGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}
