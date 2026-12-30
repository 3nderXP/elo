package tui

import (
	"cmp"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
)

// preferred has choices that apply at once.
type preferred struct{ chosen settings.Preferences }

func prefer(chosen settings.Preferences) response {
	return response{effect: func() tea.Msg { return preferred{chosen: chosen} }}
}

// preference is one choice of the page.
type preference struct {
	label   string
	purpose string
	// tip explains more than the purpose, which has only one line. It may be empty.
	tip     string
	options []string
	// isSwitch is for two opposite options, with the one that is on first.
	isSwitch bool
	// chosen is the position of the current option.
	chosen func(settings.Preferences) int
	apply  func(chosen *settings.Preferences, position int)
	// hasThemes shows each option in the preview while the user goes through them.
	hasThemes bool
	// limit says why the choice changes nothing now, if that is so. It may be nil.
	limit func(loaded) string
	// window is for a choice that needs more than a row, and inUse tells the current one. They take
	// the place of the options.
	window tea.Cmd
	inUse  func(loaded) string
}

func (p preference) value(current settings.Preferences, data loaded) string {
	if p.window != nil {
		return p.inUse(data)
	}
	return p.options[p.chosen(current)]
}

func (p preference) describe(data loaded) string {
	if p.limit == nil {
		return p.purpose
	}
	return cmp.Or(p.limit(data), p.purpose)
}

func channelPreference(text i18n.Messages) preference {
	channels := addon.Channels()
	names := make([]string, len(channels))
	for i, channel := range channels {
		names[i] = explain.Channel(channel, text.Updates)
	}
	return preference{
		label: text.Settings.Channel, purpose: text.Settings.ChannelPurpose, tip: text.Tips.Channels, options: names,
		chosen: func(current settings.Preferences) int {
			return max(0, slices.Index(channels, addon.Channel(current.Channel)))
		},
		apply: func(chosen *settings.Preferences, position int) { chosen.Channel = string(channels[position]) },
	}
}

func themePreference(text i18n.SettingsMessages, themes theme.Catalog) preference {
	names := themes.Names()
	return preference{
		label: text.Theme, purpose: text.ThemePurpose, options: names,
		chosen: func(current settings.Preferences) int { return slices.Index(names, themes.Named(current.Theme).Name) },
		apply:  func(chosen *settings.Preferences, position int) { chosen.Theme = strings.ToLower(names[position]) },

		hasThemes: true,
	}
}

func languagePreference(text i18n.SettingsMessages) preference {
	languages := i18n.Languages()
	names := []string{text.SystemLanguage}
	for _, language := range languages {
		names = append(names, language.Name())
	}
	return preference{
		label: text.Language, purpose: text.LanguagePurpose, options: names,
		chosen: func(current settings.Preferences) int {
			return slices.Index(languages, i18n.Language(current.Language)) + 1
		},
		apply: func(chosen *settings.Preferences, position int) {
			chosen.Language = ""
			if position > 0 {
				chosen.Language = string(languages[position-1])
			}
		},
	}
}

func titleBarPreference(text i18n.SettingsMessages) preference {
	created := switchPreference(text, text.TitleBar, text.TitleBarPurpose, func(p *settings.Preferences) *bool { return &p.TitleBar })
	created.limit = func(data loaded) string {
		if !data.shortcut.keepsTitleBar {
			return ""
		}
		return text.TitleBarStays(data.shortcut.terminal)
	}
	return created
}

// namesPreference shows or hides the names of the hotbar.
func namesPreference(text i18n.Messages) preference {
	created := switchPreference(text.Settings, text.Pages.HotbarNames, text.Pages.HotbarNamesPurpose, func(p *settings.Preferences) *bool { return &p.HotbarNames })
	created.tip = text.Pages.HotbarNamesTip
	return created
}

func shortcutPreference(text i18n.Messages, run operations) preference {
	return preference{
		label: text.Shortcut.Title, purpose: text.Settings.ShortcutPurpose, tip: text.Guide.TerminalPurpose,
		window: run.changeShortcut,
		inUse:  func(data loaded) string { return cmp.Or(data.shortcut.terminal, text.Settings.NoShortcut) },
	}
}

func testVersionsPreference(text i18n.Messages) preference {
	created := switchPreference(text.Settings, text.Settings.TestVersions, text.Settings.TestVersionsPurpose, func(p *settings.Preferences) *bool { return &p.TestVersions })
	created.tip = text.Tips.TestVersions
	return created
}

func afterPlayPreference(text i18n.SettingsMessages) preference {
	const closes = 1
	return preference{
		label: text.AfterPlay, purpose: text.AfterPlayPurpose, options: []string{text.StaysOpen, text.Closes},
		chosen: func(current settings.Preferences) int {
			if current.ClosesAfterPlay {
				return closes
			}
			return 0
		},
		apply: func(chosen *settings.Preferences, position int) { chosen.ClosesAfterPlay = position == closes },
	}
}

func switchPreference(text i18n.SettingsMessages, label, purpose string, choice func(*settings.Preferences) *bool) preference {
	return preference{
		label: label, purpose: purpose, options: []string{text.On, text.Off}, isSwitch: true,
		chosen: func(current settings.Preferences) int {
			if *choice(&current) {
				return isOn
			}
			return isOff
		},
		apply: func(chosen *settings.Preferences, position int) { *choice(chosen) = position == isOn },
	}
}
