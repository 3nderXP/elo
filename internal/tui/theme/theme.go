// Package theme defines the colors of the interactive interface.
package theme

import (
	"image"
	"image/color"

	"github.com/charmbracelet/colorprofile"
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

// Scene is the landscape behind the windows. What is nil is not in it.
type Scene struct {
	SkyTop    color.Color
	SkyBottom color.Color
	Cloud     color.Color
	Surface   color.Color
	Soil      color.Color
	// Ceiling closes the landscape above, as in a cave.
	Ceiling color.Color
	// Glow is the light of a few pixels of the ceiling and of the ground.
	Glow color.Color
	// Things go from the farthest to the nearest.
	Things []Thing
	Motes  Motes
}

// Motes float in the air, such as petals, bubbles, and fireflies.
type Motes struct {
	Color color.Color
	// Drift has the pixels that they move in each breeze.
	Drift image.Point
}

// Thing is a small picture that repeats along the landscape, such as a tree.
type Thing struct {
	// Art has a letter of Colors for each pixel, and a dot where there is nothing.
	Art      string
	Colors   map[rune]color.Color
	Position Position
	// Spacing has the pixels from one to the next, more or less.
	Spacing int
}

type Position int

const (
	Standing Position = iota // on the ground
	Hanging                  // from the ceiling
	Floating                 // in the air, going with the wind
)

// PaletteFor returns the palette that a terminal can show. With 16 colors, the
// nearest match of a theme is misleading: gold turns into red.
func (t Theme) PaletteFor(profile colorprofile.Profile) Palette {
	if profile == colorprofile.ANSI {
		return basic
	}
	return t.Palette
}
