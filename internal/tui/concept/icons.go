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

// sharp has eight pixels on each side, times the scale.
func (i icons) sharp(name string, scale int, surface color.Color, source func() image.Image) widget.Block {
	key := artKey{name, scale}
	if _, isDrawn := i.art[key]; !isDrawn {
		i.art[key] = copyOf(source(), scale)
	}
	return widget.Text(i.art[key].over(surface))
}

// small has any size, for where the pixels do not fit.
func (i icons) small(name string, size image.Point, surface color.Color, source func() image.Image) widget.Block {
	key := rowKey{name, size, surface}
	if _, isDrawn := i.rows[key]; !isDrawn {
		i.rows[key] = picture.Draw(source(), size, surface)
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

// rowIcon is the smallest icon that can still be recognized.
var rowIcon = image.Pt(6, 3)

func (one instance) picture() image.Image { return picture.ForInstance(one.name) }
