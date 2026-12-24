// Package theme defines the colors of the interactive interface.
package theme

import (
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

// Scene colors the landscape behind the windows.
type Scene struct {
	SkyTop    color.Color
	SkyBottom color.Color
	Cloud     color.Color
	Surface   color.Color
	Soil      color.Color
}

// PaletteFor returns the palette that a terminal can show. With 16 colors, the
// nearest match of a theme is misleading: gold turns into red.
func (t Theme) PaletteFor(profile colorprofile.Profile) Palette {
	if profile == colorprofile.ANSI {
		return basic
	}
	return t.Palette
}
