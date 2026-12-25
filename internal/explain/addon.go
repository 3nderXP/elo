package explain

import (
	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

func AddonState(state addon.State, text i18n.AddonMessages) string {
	return map[addon.State]string{
		addon.Managed:  text.Managed,
		addon.Modified: text.Modified,
		addon.Missing:  text.Missing,
		addon.External: text.External,
	}[state]
}

func AddonAction(action addon.Action, text i18n.AddonMessages) string {
	return map[addon.Action]string{
		addon.Download: text.Download,
		addon.Keep:     text.Keep,
		addon.Reuse:    text.Reuse,
		addon.Collide:  text.Collide,
	}[action]
}
