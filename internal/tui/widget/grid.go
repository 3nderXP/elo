package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Tile is an item with a large picture above its name.
type Tile struct {
	Picture func() string // called only for what is visible
	Title   string
	Detail  string
}

// Grid shows tiles side by side, as many as fit.
type Grid struct {
	ID      string
	Items   []Tile
	Picture image.Point
	Cursor  *Cursor
}

const (
	narrowestTile = 18
	tileMargin    = 2
	tileLines     = 3 // a line above the picture, the title, and the detail
)

func (g Grid) tileSize() image.Point {
	return image.Pt(max(narrowestTile, g.Picture.X+2*tileMargin), g.Picture.Y+tileLines)
}

func (g Grid) columns(width int) int { return max(1, (width-1)/g.tileSize().X) }

// Rows tells how many rows of tiles there are and how many fit.
func (g Grid) Rows(size image.Point) (total, visible int) {
	columns := g.columns(size.X)
	return (len(g.Items) + columns - 1) / columns, size.Y / g.tileSize().Y
}

func (g Grid) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	tile, columns := g.tileSize(), g.columns(size.X)
	_, visible := g.Rows(size)
	g.Cursor.fitColumns(len(g.Items), visible, columns)

	rows := make([]Block, 0, visible)
	for row := g.Cursor.first; row < g.Cursor.End(); row++ {
		var tiles []Block
		for i := row * columns; i < min((row+1)*columns, len(g.Items)); i++ {
			text := g.drawTile(palette, g.Items[i], i == g.Cursor.position, focused)
			tiles = append(tiles, Block{Text: text, Targets: []Target{{ID: g.ID, Index: i, Area: image.Rectangle{Max: tile}}}})
		}
		rows = append(rows, Row(0, tiles...))
	}
	return g.Cursor.drawBar(palette, Stack(rows...), image.Pt(size.X, max(1, visible*tile.Y)))
}

func (g Grid) drawTile(palette theme.Palette, item Tile, selected, focused bool) string {
	size := g.tileSize()
	title, detail, surface := palette.Text, palette.Muted, palette.Panel
	name := item.Title
	if selected {
		title, detail, surface = palette.Selection, palette.Text, palette.Stone
		name = "▸ " + name
	}
	if selected && focused {
		title, detail, surface = palette.Ink, palette.Ink, palette.Selection
	}
	center := func(style lipgloss.Style, text string) string {
		return style.Render(lipgloss.PlaceHorizontal(size.X, lipgloss.Center, strings.TrimRight(fit(text, size.X-2), " ")))
	}
	margin := (size.X - g.Picture.X) / 2
	lines := []string{""}
	for line := range strings.SplitSeq(item.Picture(), "\n") {
		lines = append(lines, strings.Repeat(" ", margin)+line)
	}
	base := lipgloss.NewStyle().Background(surface)
	lines = append(lines, center(base.Foreground(title).Bold(true), name), center(base.Foreground(detail), item.Detail))
	return paint(strings.Join(lines, "\n"), size, palette.Text, surface)
}
