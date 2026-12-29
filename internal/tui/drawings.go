package tui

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
)

// drawings keeps what was drawn, because a frame has only some milliseconds.
type drawings struct {
	art  map[artKey]bitmap
	rows map[rowKey]string
}

func newDrawings() drawings {
	return drawings{art: map[artKey]bitmap{}, rows: map[rowKey]string{}}
}

// sharp has eight pixels on each side, times the scale.
func (i drawings) sharp(name string, scale int, surface color.Color, source func() image.Image) widget.Block {
	key := artKey{name, scale}
	if _, isDrawn := i.art[key]; !isDrawn {
		i.art[key] = copyOf(source(), scale)
	}
	return widget.Text(i.art[key].over(surface))
}

// small has any size, for where the pixels do not fit.
func (i drawings) small(name string, size image.Point, surface color.Color, source func() image.Image) widget.Block {
	key := rowKey{name, size, surface}
	if _, isDrawn := i.rows[key]; !isDrawn {
		i.rows[key] = picture.Draw(source(), size, surface)
	}
	return widget.Text(i.rows[key])
}

var (
	// rowIcon is the smallest icon that can still be recognized in blocks.
	rowIcon = image.Pt(6, 3)
	// tightIcon needs a terminal that shows pictures, or only its colors are recognized.
	tightIcon = image.Pt(4, 2)
)

// isTight is a list with two rows for each item instead of three.
func (s *board) isTight(height int) bool {
	const roomy = 14
	return height < roomy || (s.gallery.isOpen() && s.isCompact())
}

func (s *board) listIcon(height int) image.Point {
	if s.isTight(height) {
		return tightIcon
	}
	return rowIcon
}

// icon is empty where there are no colors, or when the user turned the icons off.
func (s *board) icon(name string, scale int, surface color.Color, source func() image.Image) widget.Block {
	switch {
	case !s.icons.areShown():
		return widget.Text("")
	case s.gallery.isOpen():
		return widget.Text(s.gallery.hang(name, image.Pt(iconSide, iconSide/2).Mul(scale), pixelated(source, texturePixels)))
	}
	return s.drawings.sharp(name, scale, surface, source)
}

func (s *board) smallIcon(name string, size image.Point, surface color.Color, source func() image.Image) widget.Block {
	switch {
	case !s.icons.areShown():
		return widget.Text("")
	case s.gallery.isOpen():
		return widget.Text(s.gallery.hang(name, size, pixelated(source, texturePixels)))
	}
	return s.drawings.small(name, size, surface, source)
}

// slotIconSize is half of the usual one where a picture keeps its pixels anyway.
func (s *board) slotIconSize() image.Point {
	if s.gallery.isOpen() && s.isCompact() {
		return rowIcon
	}
	return image.Pt(iconSide, iconSide/2)
}

func (a *App) slotIcon(position int, face color.Color) []string {
	icon := a.slots[position].icon
	if a.gallery.isOpen() {
		return strings.Split(a.gallery.hang("slot"+strconv.Itoa(position), a.slotIconSize(), pixelated(icon.picture, texturePixels)), "\n")
	}
	return strings.Split(icon.over(face), "\n")
}

// photo has more pixels than an icon, because a face needs them.
func (s *board) photo(name string, size image.Point, surface color.Color, source func() image.Image) widget.Block {
	if !s.icons.areShown() {
		return widget.Block{}
	}
	if s.gallery.isOpen() {
		return widget.Text(s.gallery.hang(name, size, pixelated(source, photoPixels)))
	}
	return s.drawings.small(name, size, surface, source)
}

// large is the icon of an instance or of an addon. In blocks, one that is not made of a few pixels has
// all of the detail that fits.
func (s *board) large(subject portrait, scale int, surface color.Color) widget.Block {
	name, source := s.icons.nameOf(subject), func() image.Image { return s.icons.pictureOf(subject) }
	if source().Bounds().Dx() > iconSide {
		return s.smallIcon(name, image.Pt(iconSide, iconSide/2).Mul(scale), surface, source)
	}
	return s.icon(name, scale, surface, source)
}

func (s *board) small(subject portrait, size image.Point, surface color.Color) widget.Block {
	return s.smallIcon(s.icons.nameOf(subject), size, surface, func() image.Image { return s.icons.pictureOf(subject) })
}
