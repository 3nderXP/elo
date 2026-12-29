package concept

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/3nderXP/elo/internal/tui/picture"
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
	logoKey struct {
		name  string
		cells image.Point
	}
)

// icons keeps what was drawn, because a frame has only some milliseconds.
type icons struct {
	art   map[artKey]bitmap
	rows  map[rowKey]string
	logos map[logoKey]mosaic
}

func newIcons() icons {
	return icons{art: map[artKey]bitmap{}, rows: map[rowKey]string{}, logos: map[logoKey]mosaic{}}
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

func (i icons) mosaic(shown logo) mosaic {
	key := logoKey{shown.name, shown.cells}
	if _, isDrawn := i.logos[key]; !isDrawn {
		i.logos[key] = newMosaic(shown.art, shown.cells)
	}
	return i.logos[key]
}

// mosaicOver is kept as the other icons, by its surface.
func (i icons) mosaicOver(shown logo, surface color.Color) string {
	key := rowKey{shown.name, shown.cells, surface}
	if _, isDrawn := i.rows[key]; !isDrawn {
		i.rows[key] = i.mosaic(shown).over(surface)
	}
	return i.rows[key]
}

var (
	// rowIcon is the smallest icon that can still be recognized in blocks.
	rowIcon = image.Pt(6, 3)
	// tightIcon needs a terminal that shows pictures, or only its colors are recognized.
	tightIcon = image.Pt(4, 2)
)

// isTight is a list with two rows for each item instead of three.
func (c *Concept) isTight(height int) bool {
	const roomy = 14
	return height < roomy || (c.gallery.isOpen() && c.isCompact())
}

func (c *Concept) listIcon(height int) image.Point {
	if c.isTight(height) {
		return tightIcon
	}
	return rowIcon
}

func (one instance) picture() image.Image { return picture.ForInstance(one.name) }

// icon is empty where there are no colors, or when the user turned the icons off.
func (c *Concept) icon(name string, scale int, surface color.Color, source func() image.Image) widget.Block {
	switch {
	case !c.hasIcons():
		return widget.Text("")
	case c.gallery.isOpen():
		return widget.Text(c.gallery.hang(name, image.Pt(iconSide, iconSide/2).Mul(scale), pixelated(source)))
	}
	return c.icons.sharp(name, scale, surface, source)
}

func (c *Concept) smallIcon(name string, size image.Point, surface color.Color, source func() image.Image) widget.Block {
	switch {
	case !c.hasIcons():
		return widget.Text("")
	case c.gallery.isOpen():
		return widget.Text(c.gallery.hang(name, size, pixelated(source)))
	}
	return c.icons.small(name, size, surface, source)
}

// slotIconSize is half of the usual one where a picture keeps its pixels anyway.
func (c *Concept) slotIconSize() image.Point {
	if c.gallery.isOpen() && c.isCompact() {
		return rowIcon
	}
	return image.Pt(iconSide, iconSide/2)
}

func (c *Concept) slotIcon(position int, face color.Color) []string {
	icon := c.slots[position].icon
	if c.gallery.isOpen() {
		return strings.Split(c.gallery.hang("slot"+strconv.Itoa(position), c.slotIconSize(), pixelated(icon.picture)), "\n")
	}
	return strings.Split(icon.over(face), "\n")
}
