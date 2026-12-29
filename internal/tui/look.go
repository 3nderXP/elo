package tui

import (
	"image"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/tui/scene"
	"github.com/3nderXP/elo/internal/tui/theme"
)

// look is the chosen theme, adapted to what the terminal can show.
type look struct {
	theme     theme.Theme
	profile   colorprofile.Profile
	size      image.Point
	wind      int              // how far the clouds went
	landscape *lipgloss.Canvas // nil when the terminal has too few colors
}

func newLook(chosen theme.Theme) look {
	return look{theme: chosen, profile: colorprofile.TrueColor}
}

func (l *look) palette() theme.Palette { return l.theme.PaletteFor(l.profile) }

func (l *look) resize(size image.Point) {
	l.size = size
	l.drawLandscape()
}

func (l *look) adaptTo(profile colorprofile.Profile) {
	l.profile = profile
	l.drawLandscape()
}

func (l *look) dress(chosen theme.Theme) {
	l.theme = chosen
	l.drawLandscape()
}

func (l *look) blow() {
	l.wind++
	l.drawLandscape()
}

// twinkles is true during one breeze of several.
func (l *look) twinkles() bool {
	const pause = 6
	return l.wind%pause == pause-1
}

// The landscape is kept because drawing it is slow compared to the windows.
func (l *look) drawLandscape() {
	l.landscape = nil
	if l.profile >= colorprofile.ANSI256 {
		l.landscape = scene.Draw(l.theme.Scene, l.size, l.wind)
	}
}
