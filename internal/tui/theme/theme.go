// Package theme defines the colors of the interactive interface.
package theme

import (
	"image"
	"image/color"

	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

type Theme struct {
	Name    string
	Palette Palette
	Scene   Scene
}

// Palette names colors by their purpose, so widgets work with every theme.
type Palette struct {
	Text      color.Color
	Muted     color.Color
	Accent    color.Color // focus and actions
	Structure color.Color // headers and labels
	Selection color.Color
	Alert     color.Color
	Ink       color.Color // text over Accent, Selection, and window controls
	Panel     color.Color // inside of windows
	Stone     color.Color // title bars and idle buttons
	StoneLit  color.Color
	StoneDark color.Color
	Wood      color.Color // corners of windows
	WoodLit   color.Color
	WoodDark  color.Color
	Controls  Controls
}

// Controls are the buttons in the title bar of a window.
type Controls struct {
	Minimize color.Color
	Maximize color.Color
	Close    color.Color
}

// Scene is the landscape behind the windows. What is empty is not in it, and lists go from the
// farthest to the nearest.
type Scene struct {
	SkyTop    color.Color
	SkyBottom color.Color
	// Sky has what passes behind the hills, such as clouds.
	Sky    []Thing
	Hills  []Land
	Motes  Motes
	Things []Thing
	Ground Land
	// Ceiling closes the landscape above, as in a cave. It is land upside down.
	Ceiling Land
}

// Land is made of blocks.
type Land struct {
	Shape terrain.Shape
	// Below is where land that floats ends.
	Below   terrain.Shape
	Surface color.Color
	Soil    color.Color
	// Cover is how many blocks deep the surface is.
	Cover float64
	// Glow is the light of a few pixels of the soil.
	Glow   color.Color
	Liquid Liquid
}

// Liquid fills what is lower than its level, which is in blocks.
type Liquid struct {
	Color color.Color
	Level float64
}

// Motes float in the air, such as petals, bubbles, and fireflies.
type Motes struct {
	Color color.Color
	// Drift has the pixels that they move in each breeze.
	Drift image.Point
}

// PixelsInBlock tells how big a pixel of the art is: a tree is about four blocks tall.
const PixelsInBlock = 4

// Thing is a picture that repeats along the landscape, such as a tree.
type Thing struct {
	// Art has a letter of Colors for each pixel, and a dot where there is nothing.
	Art      string
	Colors   map[rune]color.Color
	Position Position
	// Finer is the same picture with pixels half as big, for who needs more details than the
	// landscape. A small terminal cannot show them, and has the first art.
	Finer string
	// Spacing has the pixels from one to the next, more or less.
	Spacing int
	// At is the part of the width where the middle of something is, such as 0.5, when it appears
	// only once. Without it, the thing repeats.
	At float64
	// Room keeps others that also have it this many pixels away, so they never overlap.
	Room int
	Stem Stem
	// Distance is 0 for what is near. Creatures may stand on something Distant that has it.
	Distance int
	// Smaller has finer art of a creature that teleports, for where it is too far for the pixels
	// of the landscape. Its pixels are half as wide, and the first art is the bigger one.
	Smaller []string
}

// Stem is a part that may repeat, so the things of a kind have different heights.
type Stem struct {
	// Rows is how many rows it has, and Above how many are below it.
	Rows, Above int
	// Most is how many times it may repeat.
	Most int
}

type Position int

const (
	Standing Position = iota // on the ground
	Hanging                  // from the ceiling
	Floating                 // in the air, going with the wind
	Afloat                   // on the liquid
	Distant                  // in the air, too far to be seen moving
)

// PaletteFor returns the palette that a terminal can show. With 16 colors, the
// nearest match of a theme is misleading: gold turns into red.
func (t Theme) PaletteFor(profile colorprofile.Profile) Palette {
	if profile == colorprofile.ANSI {
		return basic
	}
	return t.Palette
}
