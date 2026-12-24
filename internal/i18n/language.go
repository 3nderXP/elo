// Package i18n holds every text Elo shows to the user, in each supported language.
package i18n

import "strings"

type Language string

const (
	English             Language = "en"
	BrazilianPortuguese Language = "pt-BR"
)

var languagesByCode = map[string]Language{
	"en": English,
	"pt": BrazilianPortuguese,
}

// Languages returns what the user can choose, in alphabetical order of their names.
func Languages() []Language { return []Language{English, BrazilianPortuguese} }

// Name is how people who speak the language call it.
func (l Language) Name() string {
	return map[Language]string{English: "English", BrazilianPortuguese: "Português (Brasil)"}[l]
}

// ELO_LANG comes first; the others follow the POSIX order of precedence.
var languageVariables = []string{"ELO_LANG", "LC_ALL", "LC_MESSAGES", "LANG"}

// Detect returns the language requested by the environment, or English when it
// requests none or one that Elo does not support.
func Detect(getenv func(string) string) Language {
	for _, variable := range languageVariables {
		if locale := getenv(variable); locale != "" {
			return parseLocale(locale)
		}
	}
	return English
}

// Choose prefers the variable of Elo, then what the user saved, then the system.
func Choose(getenv func(string) string, saved string) Language {
	if saved == "" || getenv(languageVariables[0]) != "" {
		return Detect(getenv)
	}
	return parseLocale(saved)
}

func parseLocale(locale string) Language {
	code := locale
	if end := strings.IndexAny(locale, "_-.@"); end >= 0 {
		code = locale[:end]
	}
	if language, supported := languagesByCode[strings.ToLower(code)]; supported {
		return language
	}
	return English
}
