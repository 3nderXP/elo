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

// InstalledState mentions that an addon is off, or pinned, only when its file is there.
func InstalledState(installed addon.Installed, messages i18n.Messages) string {
	switch {
	case installed.State == addon.Missing:
		return messages.Addons.Missing
	case installed.File.IsOff():
		return messages.Switch.Off
	case installed.State == addon.Managed && installed.IsPinned:
		return messages.Addons.Pinned
	}
	return AddonState(installed.State, messages.Addons)
}

// InstalledStateInFull also tells for which version of the game an addon is off.
func InstalledStateInFull(installed addon.Installed, messages i18n.Messages) string {
	if installed.State != addon.Missing && installed.IsWaiting() {
		return messages.Switch.OffFor(string(installed.OffFor))
	}
	return InstalledState(installed, messages)
}

func AddonAction(action addon.Action, messages i18n.Messages) string {
	return map[addon.Action]string{
		addon.Download: messages.Addons.Download,
		addon.Keep:     messages.Addons.Keep,
		addon.Reuse:    messages.Addons.Reuse,
		addon.Collide:  messages.Addons.Collide,
		addon.Replace:  messages.Addons.Replace,
		addon.TurnOff:  messages.Switch.ActionOff,
		addon.TurnOn:   messages.Switch.ActionOn,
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
