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

// InstalledState mentions a pinned addon only when nothing is wrong with its file.
func InstalledState(installed addon.Installed, text i18n.AddonMessages) string {
	if installed.State == addon.Managed && installed.IsPinned {
		return text.Pinned
	}
	return AddonState(installed.State, text)
}

func AddonAction(action addon.Action, text i18n.AddonMessages) string {
	return map[addon.Action]string{
		addon.Download: text.Download,
		addon.Keep:     text.Keep,
		addon.Reuse:    text.Reuse,
		addon.Collide:  text.Collide,
		addon.Replace:  text.Replace,
	}[action]
}

// Verdict never calls safe what could not be checked.
func Verdict(update addon.Upgrade, text i18n.UpdateMessages) string {
	if update.IsUnverified && update.Verdict == addon.Safe {
		return text.NotChecked
	}
	return map[addon.Verdict]string{
		addon.Safe:        text.Safe,
		addon.NeedsOthers: text.NeedsOthers,
		addon.Breaks:      text.Breaks,
	}[update.Verdict]
}

// WhatBreaks tells why an update is not a good idea.
func WhatBreaks(update addon.Upgrade, messages i18n.Messages) []string {
	if update.Obstacle != nil {
		return []string{Error(update.Obstacle, messages)}
	}
	return Problems(update.Problems, messages.Problems)
}

func Channel(channel addon.Channel, text i18n.UpdateMessages) string {
	return map[addon.Channel]string{
		addon.Stable: text.Stable,
		addon.Beta:   text.Beta,
		addon.Alpha:  text.Alpha,
	}[channel]
}

// Names returns how the user knows each addon.
func Names(records []addon.Record) []string {
	names := make([]string, len(records))
	for i, record := range records {
		names[i] = record.Name
	}
	return names
}
