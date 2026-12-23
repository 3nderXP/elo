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
