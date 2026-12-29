package concept

import (
	"image"
	"image/color"

	"github.com/3nderXP/elo/internal/tui/picture"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

type (
	artKey struct {
		name  string
		scale int
	}
	rowKey struct {
		name    string
		size    image.Point
		surface color.Color
	}
	logoKey struct{ theme, scale int }
)

// icons keeps what was drawn, because a frame has only some milliseconds.
type icons struct {
	art   map[artKey]bitmap
	rows  map[rowKey]string
	logos map[logoKey]bitmap
}

func newIcons() icons {
	return icons{art: map[artKey]bitmap{}, rows: map[rowKey]string{}, logos: map[logoKey]bitmap{}}
}

func (i icons) copied(name string, scale int, source func() image.Image) bitmap {
	key := artKey{name, scale}
	if _, isDrawn := i.art[key]; !isDrawn {
		i.art[key] = copyOf(source(), scale)
	}
	return i.art[key]
}

// ofInstance has eight pixels on each side, times the scale.
func (i icons) ofInstance(shown instance, scale int, surface color.Color) widget.Block {
	art := i.copied(shown.name, scale, func() image.Image { return picture.ForInstance(shown.name) })
	return widget.Text(art.over(surface))
}

func (i icons) ofAddon(shown sampleAddon, scale int, surface color.Color) widget.Block {
	return widget.Text(i.copied(shown.name, scale, shown.icon).over(surface))
}

// ofRow has any size, as the icons of real addons need.
func (i icons) ofRow(shown sampleAddon, size image.Point, surface color.Color) widget.Block {
	key := rowKey{shown.name, size, surface}
	if _, isDrawn := i.rows[key]; !isDrawn {
		i.rows[key] = picture.Draw(shown.icon(), size, surface)
	}
	return widget.Text(i.rows[key])
}

func (i icons) logo(palette theme.Palette, position, scale int) bitmap {
	key := logoKey{position, scale}
	if _, isDrawn := i.logos[key]; !isDrawn {
		i.logos[key] = drawLogo(palette, scale)
	}
	return i.logos[key]
}
