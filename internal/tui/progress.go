package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// progressed tells how far a long operation is. next waits for its next message.
type progressed struct {
	addon.Progress
	heading string // "Downloading" when empty
	next    tea.Cmd
}

func (p progressed) draw(palette theme.Palette, title, cancel string, width int) widget.Block {
	return widget.ProgressDialog{
		Title:    title,
		Progress: widget.Progress{Label: p.Name, Done: p.Done, Total: p.Total, IsPercent: p.IsPercent},
		Cancel:   widget.Button{ID: cancelButton, Label: cancel, Focused: true},
	}.Draw(palette, width)
}
