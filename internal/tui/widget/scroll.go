package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	// ScrollBar is the target that drags the rows it belongs to.
	ScrollBar = "scroll:bar"
	// ScrollArea is everything that the wheel moves, below the rows.
	ScrollArea = "scroll:area"
)

// Scroll is the visible part of some rows. Drawing tells how many there are and how many
// fit, so whoever moves it does not have to know.
type Scroll struct {
	first   int
	visible int
	total   int
}

// By moves the view, and not what is selected.
func (s *Scroll) By(rows int) { s.to(s.first + rows) }

// Turn moves the view by notches of the wheel, a few rows at a time.
func (s *Scroll) Turn(notches int) {
	const fraction, most = 4, 3
	s.By(notches * max(1, min(s.visible/fraction, most)))
}

// End returns the row after the last visible one.
func (s *Scroll) End() int { return min(s.first+s.visible, s.total) }

func (s *Scroll) to(first int) { s.first = max(0, min(first, s.total-s.visible)) }

func (s *Scroll) fit(total, visible int) {
	s.total, s.visible = total, max(0, visible)
	s.to(s.first)
}

func (s *Scroll) overflows() bool { return s.total > s.visible }

// thumb returns the part of a bar that stands for the visible rows.
func (s *Scroll) thumb(height int) (start, length int) {
	hidden := s.total - s.visible
	if hidden <= 0 {
		return 0, height
	}
	length = max(1, height*s.visible/s.total)
	return (s.first*(height-length) + hidden/2) / hidden, length
}

// drawBar puts the bar beside some lines, and makes all of it react to the mouse.
func (s *Scroll) drawBar(palette theme.Palette, block Block, size image.Point) Block {
	whole := image.Rectangle{Max: size}
	block.Targets = append([]Target{{ID: ScrollArea, Area: whole, Scroll: s}}, block.Targets...)
	if !s.overflows() {
		return block
	}
	bar := s.Bar(palette, size.Y)
	lines, drawn := strings.Split(block.Text, "\n"), strings.Split(bar.Text, "\n")
	for i := range drawn {
		drawn[i] = fit(lineAt(lines, i), size.X-1) + drawn[i]
	}
	block.Text = strings.Join(drawn, "\n")
	block.Targets = append(block.Targets, bar.targetsMovedBy(image.Pt(size.X-1, 0))...)
	return block
}

// Bar draws the scroll bar alone, for rows that are not in a widget.
func (s *Scroll) Bar(palette theme.Palette, height int) Block {
	start, length := s.thumb(height)
	track := lipgloss.NewStyle().Foreground(palette.Stone).Render("│")
	thumb := lipgloss.NewStyle().Foreground(palette.StoneLit).Render("█")
	lines := make([]string, height)
	for i := range lines {
		lines[i] = track
		if i >= start && i < start+length {
			lines[i] = thumb
		}
	}
	return Block{
		Text: strings.Join(lines, "\n"),
		// The column before it is empty, and makes the bar easier to grab.
		Targets: []Target{{ID: ScrollBar, Area: image.Rect(-1, 0, 1, height), Scroll: s}},
	}
}

// ScrollDrag moves a view while the mouse holds its bar.
type ScrollDrag struct {
	scroll  *Scroll
	bar     image.Rectangle
	grabbed int // line of the thumb under the mouse
}

// Grab takes the bar of a target. Outside of the thumb, the thumb jumps to the mouse.
func (t Target) Grab(point image.Point) (ScrollDrag, bool) {
	if t.ID != ScrollBar || t.Scroll == nil {
		return ScrollDrag{}, false
	}
	start, length := t.Scroll.thumb(t.Area.Dy())
	drag := ScrollDrag{scroll: t.Scroll, bar: t.Area, grabbed: point.Y - t.Area.Min.Y - start}
	if drag.grabbed < 0 || drag.grabbed >= length {
		drag.grabbed = length / 2
	}
	drag.To(point)
	return drag, true
}

func (d ScrollDrag) To(point image.Point) {
	_, length := d.scroll.thumb(d.bar.Dy())
	free := d.bar.Dy() - length
	if free <= 0 {
		return
	}
	hidden := d.scroll.total - d.scroll.visible
	line := max(0, min(point.Y-d.bar.Min.Y-d.grabbed, free))
	d.scroll.to((line*hidden + free/2) / free)
}
