package tui

import (
	"image"
	"image/color"
	"math"

	"github.com/charmbracelet/harmonica"

	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// orbs jump from where a download was shown and fall in the hotbar, as the experience of the game.
type orbs []*harmonica.Projectile

// burst always throws them in the same way, so nobody sees a worse one.
func burst(from image.Point) orbs {
	const count, gravity = 14, 70 // cells for each second, twice
	thrown := make(orbs, count)
	for i := range thrown {
		speed := harmonica.Vector{X: -6 - 5*float64(i), Y: -22 - 5*float64(i*5%7)}
		thrown[i] = harmonica.NewProjectile(motion.Frame.Seconds(), harmonica.Point{X: float64(from.X), Y: float64(from.Y)}, speed, harmonica.Vector{Y: gravity})
	}
	return thrown
}

// step leaves out the ones that arrived.
func (o orbs) step(floor int) orbs {
	var flying orbs
	for _, one := range o {
		if one.Update().Y < float64(floor) {
			flying = append(flying, one)
		}
	}
	return flying
}

func (o orbs) dots(colors ...color.Color) []widget.Dot {
	dots := make([]widget.Dot, len(o))
	for i, one := range o {
		dots[i] = widget.Dot{At: image.Pt(int(math.Round(one.Position().X)), int(math.Round(one.Position().Y))), Color: colors[i%len(colors)]}
	}
	return dots
}

// celebrate needs a window, where the download was shown.
func (a *App) celebrate() {
	if a.isHome() || !a.isAnimated() {
		return
	}
	window := a.windowArea()
	a.orbs = burst(image.Pt(window.Max.X-8, window.Max.Y-2))
}
