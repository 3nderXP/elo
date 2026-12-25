package i18n

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// The terminal of the website shows the words of the program, so each one must be in the
// catalog of the same language.
func TestWebsiteTerminalUsesTheseWords(t *testing.T) {
	english, portuguese, found := strings.Cut(readFile(t, "../../site/assets/js/terminal-text.js"), "\"pt-BR\": {")
	if !found {
		t.Fatal("the website has no Portuguese text")
	}
	for catalog, texts := range map[string]string{"english.go": english, "brazilian_portuguese.go": portuguese} {
		t.Run(catalog, func(t *testing.T) {
			words := readFile(t, catalog)
			for _, phrase := range phrasesOf(texts) {
				if !strings.Contains(words, phrase) {
					t.Errorf("%q is on the website and not in the program", phrase)
				}
			}
		})
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

var (
	quoted    = regexp.MustCompile("\"[^\"\n]*\"|`[^`]*`")
	separator = regexp.MustCompile(`\$\{[^}]*\}|\\n| · `)
)

// phrasesOf returns the fixed parts of the texts, without the symbols and the names around them.
func phrasesOf(script string) []string {
	var phrases []string
	for _, text := range quoted.FindAllString(script, -1) {
		for _, part := range separator.Split(text[1:len(text)-1], -1) {
			phrase := strings.TrimFunc(part, func(r rune) bool { return !unicode.IsLetter(r) })
			if phrase != "" {
				phrases = append(phrases, phrase)
			}
		}
	}
	return phrases
}
