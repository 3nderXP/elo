package tui

import (
	"cmp"
	"fmt"
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// progressed tells how far a long operation is. next waits for its next message.
type progressed struct {
	addon.Progress
	heading string // "Downloading" when empty
	next    tea.Cmd
}

// drawProgress has a bar as the experience of the game, and a way to stop.
func (a *App) drawProgress() widget.Placed {
	const widest = 60
	b, text := a.brush(), a.text.Interface
	width := min(widest, a.size.X-4)
	inner, shown := width-2*padding, a.progress
	amount := fmt.Sprintf("%d%%", a.percent())
	if !shown.IsPercent {
		amount = fmt.Sprintf("%d/%d  %s", shown.Done, shown.Total, amount)
	}
	filled := inner * a.percent() / 100
	bar := ink(b.Accent).Render(strings.Repeat("▄", filled)) + ink(b.StoneDark).Render(strings.Repeat("▄", inner-filled))
	if !b.hasColor {
		bar = strings.Repeat("█", filled) + strings.Repeat("░", inner-filled)
	}
	b.focus = spot{id: cancelButton}
	content := widget.Stack(
		b.boxOf(widget.Text(between(b.title(shown.Name), b.quiet(amount), inner)+"\n"+bar), width),
		b.row(width, button{id: cancelButton, symbol: closeSymbol, label: text.Cancel}),
	)
	window := widget.Window{
		Title: cmp.Or(shown.heading, text.Downloading), Focused: true, Controls: widget.OnlyClose, Material: widget.Wood, Footer: a.drawDialogFooter,
		IsTall: a.hasTallBars(),
	}
	return placeInTheMiddle(window.Around(image.Pt(width, sizeOf(content).Y)).Draw(b.Palette, content), a.workspace())
}
