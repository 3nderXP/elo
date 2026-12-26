package manifest

import (
	"strings"
	"unicode"
)

// printable drops what could control the terminal, because anyone can write these texts.
func printable(text string) string {
	return strings.TrimSpace(strings.Map(func(character rune) rune {
		if isInvisible(character) {
			return -1
		}
		return character
	}, text))
}

func isInvisible(character rune) bool {
	return unicode.IsControl(character) || unicode.Is(unicode.Cf, character)
}

func (m Mod) printable() Mod {
	clean := Mod{ID: printable(m.ID), Name: printable(m.Name), Version: printable(m.Version)}
	for _, alias := range m.Aliases {
		clean.Aliases = append(clean.Aliases, printable(alias))
	}
	for _, relation := range m.Relations {
		relation.ID, relation.Accepts = printable(relation.ID), relation.Accepts.printable()
		clean.Relations = append(clean.Relations, relation)
	}
	return clean
}

// printable does not guess what a range with invisible characters means.
func (r Range) printable() Range {
	for _, limits := range r.alternatives {
		for _, limit := range limits {
			if strings.ContainsFunc(limit.Version, isInvisible) {
				return Range{isUnclear: true}
			}
		}
	}
	return r
}
