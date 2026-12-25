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
	// Channel is empty until the user chooses one.
	Channel string
}

// PreferencesIn returns the defaults for what was never chosen or cannot be read,
// because none of it is worth stopping the program.
func PreferencesIn(home storage.Home) Preferences {
	current, _ := Load(home)
	return Preferences{
		Language: current.document.Value(keyLanguage),
		Theme:    current.document.Value(keyTheme),
		Animated: current.document.Value(keyAnimations) != off,
		Icons:    current.document.Value(keyIcons) != off,
		Channel:  current.PreferredChannel(),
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
		current.document.Set(keyPreferredChannel, chosen.Channel),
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
