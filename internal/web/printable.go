package web

import (
	"strings"
	"unicode"
)

// Printable drops what could control the terminal or break a line of a .conf file.
// Anyone can choose the name of a project.
func Printable(text string) string {
	return strings.TrimSpace(strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) {
			return -1
		}
		return character
	}, text))
}

// PrintableLines keeps the lines of a longer text.
func PrintableLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		// Lists of changes use the spaces at the start.
		indentation := line[:len(line)-len(strings.TrimLeft(line, " "))]
		lines[i] = indentation + Printable(line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
