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
	landscape *lipgloss.Canvas // nil when the terminal has too few colors
}

func newLook() look {
	return look{theme: theme.All()[0], profile: colorprofile.TrueColor}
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

func (l *look) useNextTheme() {
	themes := theme.All()
	for i, candidate := range themes {
		if candidate.Name == l.theme.Name {
			l.theme = themes[(i+1)%len(themes)]
			break
		}
	}
	l.drawLandscape()
}

// The landscape is kept because drawing it is slow compared to the windows.
func (l *look) drawLandscape() {
	l.landscape = nil
	if l.profile >= colorprofile.ANSI256 {
		l.landscape = lipgloss.NewCanvas(l.size.X, l.size.Y)
		l.landscape.Compose(lipgloss.NewLayer(scene.Draw(l.theme.Scene, l.size)))
	}
}
