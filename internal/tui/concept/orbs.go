package concept

import (
	"image"
	"image/color"
	"math"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"

	"github.com/3nderXP/elo/internal/tui/motion"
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

func (o orbs) draw(canvas *lipgloss.Canvas, colors ...color.Color) {
	for i, one := range o {
		at := image.Pt(int(math.Round(one.Position().X)), int(math.Round(one.Position().Y)))
		if !at.In(canvas.Bounds()) {
			continue
		}
		cell := canvas.CellAt(at.X, at.Y)
		cell.Content, cell.Style.Fg = "●", colors[i%len(colors)]
	}
}

// celebrate needs a window, where the download was shown.
func (c *Concept) celebrate() {
	if c.isHome() || c.values[animationSetting] != 0 {
		return
	}
	window := c.windowArea()
	c.orbs = burst(image.Pt(window.Max.X-8, window.Max.Y-2))
}
