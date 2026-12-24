package tui

import (
	"context"
	"image"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/icon"
)

type (
	iconArrived struct {
		key     addon.Key
		picture image.Image
		next    tea.Cmd
	}
	iconsSettled struct{ wanted []icon.Wanted }
)

// fetchIcons delivers each icon as soon as it is there.
func (o operations) fetchIcons(wanted []icon.Wanted) tea.Cmd {
	return func() tea.Msg {
		arriving := make(chan tea.Msg)
		next := func() tea.Msg { return <-arriving }
		go func() {
			// Without an icon the default one stays, so there is nothing to tell the user.
			_ = o.core.Icons.Fetch(context.Background(), wanted, func(key addon.Key, arrived image.Image) {
				arriving <- iconArrived{key: key, picture: arrived, next: next}
			})
			arriving <- iconsSettled{wanted: wanted}
		}()
		return next()
	}
}
