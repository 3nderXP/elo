package tui

import (
	"context"
	"image"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
)

type (
	iconArrived struct {
		key     addon.Key
		picture image.Image
		next    tea.Cmd
	}
	iconsSettled struct{ wanted []icon.Wanted }
	// portraitRead has the image that the user chose for an instance.
	portraitRead struct {
		instance instance.Name
		chosen   chosenIcon
	}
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

func (o operations) readPortrait(name instance.Name, chosenAt time.Time) tea.Cmd {
	return func() tea.Msg {
		// The default icon stays when somebody removes or breaks the file.
		picture, err := o.core.Portraits.Read(name)
		if err != nil {
			return nil
		}
		return portraitRead{instance: name, chosen: chosenIcon{at: chosenAt, picture: picture}}
	}
}

func (o operations) chooseIcon(name instance.Name, path string) tea.Cmd {
	return attempt(func() error { return o.core.Portraits.Choose(name, path) }, o.text.Instances.IconChosen(string(name)))
}

func (o operations) removeIcon(name instance.Name) tea.Cmd {
	return attempt(func() error { return o.core.Portraits.Remove(name) }, o.text.Instances.IconRemoved(string(name)))
}
