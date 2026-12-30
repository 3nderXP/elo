package settings

import (
	"errors"

	"github.com/3nderXP/elo/internal/storage"
)

const (
	keyLanguage   = "LANGUAGE"
	keyTheme      = "THEME"
	keyAnimations = "ANIMATIONS"
	keyIcons      = "ICONS"
	keyNames      = "HOTBAR_NAMES"
	keyTitleBar   = "TITLE_BAR"

	keyCloseAfterPlay = "CLOSE_AFTER_PLAY"
	keyTestVersions   = "TEST_VERSIONS"

	keyInstanceOrder = "INSTANCE_ORDER"
	keyAddonOrder    = "ADDON_ORDER"
	keySearchOrder   = "SEARCH_ORDER"

	on  = "on"
	off = "off"
)

// Preferences are the choices that the interface applies at once.
type Preferences struct {
	// Language is a code such as "pt-BR". Empty follows the system.
	Language string
	// Theme is empty for the default one.
	Theme    string
	Animated bool
	Icons    bool
	// HotbarNames are below the icons of the hotbar.
	HotbarNames bool
	// TitleBar is the one of the terminal that the shortcut opens. It is off until the user
	// chooses it, because the interface has its own way to leave.
	TitleBar bool
	// ClosesAfterPlay is off until the user chooses it, because Elo always stayed open.
	ClosesAfterPlay bool
	// TestVersions of Elo are offered too. They are off until the user chooses them, because they may
	// have problems.
	TestVersions bool
	// Channel is empty until the user chooses one.
	Channel string
	// The orders of the lists are empty until the user chooses them.
	InstanceOrder string
	AddonOrder    string
	SearchOrder   string
}

// PreferencesIn returns the defaults for what was never chosen or cannot be read,
// because none of it is worth stopping the program.
func PreferencesIn(home storage.Home) Preferences {
	current, _ := Load(home)
	return Preferences{
		Language:    current.document.Value(keyLanguage),
		Theme:       current.document.Value(keyTheme),
		Animated:    current.document.Value(keyAnimations) != off,
		Icons:       current.document.Value(keyIcons) != off,
		HotbarNames: current.document.Value(keyNames) != off,
		TitleBar:    current.document.Value(keyTitleBar) == on,
		Channel:     current.PreferredChannel(),

		ClosesAfterPlay: current.document.Value(keyCloseAfterPlay) == on,
		TestVersions:    current.document.Value(keyTestVersions) == on,

		InstanceOrder: current.document.Value(keyInstanceOrder),
		AddonOrder:    current.document.Value(keyAddonOrder),
		SearchOrder:   current.document.Value(keySearchOrder),
	}
}

// HasPreferences tells whether they were ever chosen. The commands and the Bash version
// do not ask for them.
func HasPreferences(home storage.Home) bool {
	current, _ := Load(home)
	return current.document.Value(keyAnimations) != ""
}

// SetPreferences writes all of them at once. The caller must have the lock.
func SetPreferences(home storage.Home, chosen Preferences) error {
	current, err := Load(home)
	if err != nil {
		return err
	}
	err = errors.Join(
		current.document.Set(keyLanguage, chosen.Language),
		current.document.Set(keyTheme, chosen.Theme),
		current.document.Set(keyAnimations, switched(chosen.Animated)),
		current.document.Set(keyIcons, switched(chosen.Icons)),
		current.document.Set(keyNames, switched(chosen.HotbarNames)),
		current.document.Set(keyTitleBar, switched(chosen.TitleBar)),
		current.document.Set(keyCloseAfterPlay, switched(chosen.ClosesAfterPlay)),
		current.document.Set(keyTestVersions, switched(chosen.TestVersions)),
		current.document.Set(keyPreferredChannel, chosen.Channel),
		current.document.Set(keyInstanceOrder, chosen.InstanceOrder),
		current.document.Set(keyAddonOrder, chosen.AddonOrder),
		current.document.Set(keySearchOrder, chosen.SearchOrder),
	)
	if err != nil {
		return err
	}
	return current.document.Write(current.file)
}

func switched(isOn bool) string {
	if isOn {
		return on
	}
	return off
}
