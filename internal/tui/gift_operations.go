package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/theme"
)

// unlocked has the theme that a secret code opened.
type unlocked struct{ theme theme.Theme }

func newUnlockForm(text i18n.Messages, run operations) *form {
	code := newTextField(description{text.Settings.Code, text.Tips.SecretCode}, "")
	return newForm(text.Settings.Code, text.Gifts.Unlock, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.unlock(values[0])
	}, code)
}

func (o operations) unlock(code string) tea.Cmd {
	return func() tea.Msg {
		opened, err := o.core.Gifts.Unlock(o.work.context, code)
		if err != nil {
			return failed{problem: err}
		}
		won, err := theme.Read(opened.Content)
		if err != nil {
			return failed{problem: err}
		}
		return unlocked{theme: won}
	}
}

// themes returns the ones of the program and then the ones that the user unlocked.
func (o operations) themes() theme.Catalog {
	catalog := theme.All()
	for _, opened := range o.core.Gifts.Unlocked() {
		if won, err := theme.Read(opened.Content); err == nil {
			catalog = catalog.With(won)
		}
	}
	return catalog
}
