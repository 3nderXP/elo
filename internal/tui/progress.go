package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// progressed tells how far a long operation is. next waits for its next message.
type progressed struct {
	addon.Progress
	next   tea.Cmd
	cancel context.CancelFunc
}

type longWork func(ctx context.Context, report func(addon.Progress)) tea.Msg

// watch runs long work and delivers its progress, one message at a time, and then its
// result.
func watch(work longWork) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithCancel(context.Background())
		messages := make(chan tea.Msg)
		next := func() tea.Msg { return <-messages }
		go func() {
			defer cancel()
			messages <- work(ctx, func(progress addon.Progress) {
				messages <- progressed{Progress: progress, next: next, cancel: cancel}
			})
		}()
		return next()
	}
}

func (p progressed) draw(palette theme.Palette, title, cancel string, width int) widget.Block {
	return widget.ProgressDialog{
		Title:    title,
		Progress: widget.Progress{Label: p.Name, Done: p.Done, Total: p.Total},
		Cancel:   widget.Button{ID: cancelButton, Label: cancel, Focused: true},
	}.Draw(palette, width)
}
