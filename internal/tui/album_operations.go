package tui

import (
	"context"
	"image"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
)

type (
	// picturesFound has no key for an addon without pictures.
	picturesFound struct {
		asked []addon.Key
		found map[addon.Key][]addon.Picture
	}
	pictureArrived struct {
		address string
		picture image.Image // nil when it cannot be shown
		next    tea.Cmd
	}
)

func (o operations) findPictures(keys []addon.Key) tea.Cmd {
	return func() tea.Msg {
		// Without an answer there is no button, so there is nothing to tell the user.
		found, _ := o.core.Albums.Find(context.Background(), keys)
		return picturesFound{asked: keys, found: found}
	}
}

// fetchPictures delivers each picture as soon as it is there.
func (o operations) fetchPictures(key addon.Key, addresses []string) tea.Cmd {
	return func() tea.Msg {
		arriving := make(chan tea.Msg)
		next := func() tea.Msg { return <-arriving }
		go func() {
			o.core.Albums.Fetch(context.Background(), key, addresses, func(address string, arrived image.Image) {
				arriving <- pictureArrived{address: address, picture: arrived, next: next}
			})
			close(arriving)
		}()
		return next()
	}
}
