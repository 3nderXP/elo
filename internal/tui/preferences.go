package tui

import (
	"image"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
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
	options []string
	// chosen is the position of the current option.
	chosen func(settings.Preferences) int
	apply  func(chosen *settings.Preferences, position int)
	// isScenic shows each option on the screen while the user goes through them.
	isScenic bool
	// open is for what is not a choice, and is nil in the others. Its only option is what it does.
	open func() response
}

func (p preference) value(current settings.Preferences) string {
	if p.open != nil {
		return p.options[0]
	}
	return p.options[p.chosen(current)]
}

// preferencesPage changes choices that apply at once.
type preferencesPage struct {
	current     func() settings.Preferences
	preferences []preference
	explained   tip
	cursor      widget.Cursor
}

func newAppearancePage(text i18n.Messages, run operations, themes theme.Catalog, current func() settings.Preferences) *preferencesPage {
	labels := text.Settings
	return &preferencesPage{current: current, preferences: []preference{
		themePreference(labels, themes),
		languagePreference(labels),
		switchPreference(labels, labels.Animations, labels.AnimationsPurpose, func(p *settings.Preferences) *bool { return &p.Animated }),
		switchPreference(labels, labels.Icons, labels.IconsPurpose, func(p *settings.Preferences) *bool { return &p.Icons }),
		{label: labels.Code, purpose: labels.CodePurpose, options: []string{labels.TypeCode}, open: func() response {
			return response{overlay: newUnlockForm(text, run)}
		}},
	}}
}

func newAddonsPage(text i18n.Messages, current func() settings.Preferences) *preferencesPage {
	return &preferencesPage{
		current:     current,
		preferences: []preference{channelPreference(text)},
		explained:   tip{title: text.Settings.Channel, text: text.Tips.Channels},
	}
}

func channelPreference(text i18n.Messages) preference {
	channels := addon.Channels()
	names := make([]string, len(channels))
	for i, channel := range channels {
		names[i] = explain.Channel(channel, text.Updates)
	}
	return preference{
		label: text.Settings.Channel, purpose: text.Settings.ChannelPurpose, options: names,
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

		isScenic: true,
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

func switchPreference(text i18n.SettingsMessages, label, purpose string, choice func(*settings.Preferences) *bool) preference {
	return preference{
		label: label, purpose: purpose, options: []string{text.On, text.Off},
		chosen: func(current settings.Preferences) int {
			if *choice(&current) {
				return 0
			}
			return 1
		},
		apply: func(chosen *settings.Preferences, position int) { *choice(chosen) = position == 0 },
	}
}

func (p *preferencesPage) show(loaded) {}

func (p *preferencesPage) tip() tip { return p.explained }

func (p *preferencesPage) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	options := widget.Options{Cursor: &p.cursor}
	for _, one := range p.preferences {
		options.Items = append(options.Items, widget.Option{
			Label: one.label, Purpose: one.purpose, Value: one.value(p.current()), IsAction: one.open != nil,
		})
	}
	return options.Draw(palette, size, focused)
}

func (p *preferencesPage) press(key string) response {
	if rows, vertical := rowsOf(key); vertical {
		p.cursor.MoveBy(rows, len(p.preferences))
		return response{}
	}
	switch key {
	case "left":
		return p.change(-1)
	case "right", "space":
		return p.change(1)
	case "enter":
		return p.pick()
	}
	return response{}
}

func (p *preferencesPage) change(delta int) response {
	focused := p.preferences[p.cursor.Position()]
	if focused.open != nil {
		return response{}
	}
	total := len(focused.options)
	return p.choose((focused.chosen(p.current()) + delta + total) % total)
}

func (p *preferencesPage) choose(position int) response {
	chosen := p.current()
	p.preferences[p.cursor.Position()].apply(&chosen, position)
	return prefer(chosen)
}

// pick shows every option when there are more than two.
func (p *preferencesPage) pick() response {
	focused := p.preferences[p.cursor.Position()]
	if focused.open != nil {
		return focused.open()
	}
	if len(focused.options) == 2 {
		return p.change(1)
	}
	options := newPicker(focused.label, focused.options, focused.chosen(p.current()), p.choose)
	if focused.isScenic {
		options.preview, options.cancel = p.previewOf(focused), preview(p.current())
	}
	return response{overlay: options}
}

func (p *preferencesPage) previewOf(focused preference) func(position int) tea.Cmd {
	return func(position int) tea.Cmd {
		chosen := p.current()
		focused.apply(&chosen, position)
		return preview(chosen)
	}
}

func (p *preferencesPage) click(target widget.Target) response {
	actions := map[string]func() response{
		widget.OptionPrevious: func() response { return p.change(-1) },
		widget.OptionNext:     func() response { return p.change(1) },
		widget.OptionValue:    p.pick,
	}
	if target.ID == widget.OptionRow || actions[target.ID] != nil {
		p.cursor.MoveTo(target.Index, len(p.preferences))
	}
	if action, found := actions[target.ID]; found {
		return action()
	}
	return response{}
}
