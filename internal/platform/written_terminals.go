package platform

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

// writtenTerminal reads a complete command, such as: myterm --run {cmd}. No shell runs it, so
// nothing in it is expanded.
func (d Desktop) writtenTerminal(line string) (written update.Terminal, exists bool) {
	if d.system == "windows" {
		// There it separates folders.
		line = strings.ReplaceAll(line, `\`, `\\`)
	}
	words, isComplete := shellWords(line)
	if !isComplete || len(words) < 2 || strings.Contains(words[0], programMark) {
		return update.Terminal{}, false
	}
	name := words[0]
	if inside, isInHome := strings.CutPrefix(name, "~/"); isInHome {
		name = filepath.Join(d.home(), inside)
	}
	path, exists := d.locate(name)
	if !exists {
		return update.Terminal{}, false
	}
	arguments := make([]string, 0, len(words))
	for _, word := range words[1:] {
		arguments = append(arguments, quoteWhenNeeded(word))
	}
	return update.Terminal{
		ID: update.CustomTerminal, Label: filepath.Base(name), Command: path,
		Mode: update.Written, Arguments: strings.Join(arguments, " "), IsGuess: true,
	}, true
}

// quoteWhenNeeded never uses double quotes, because a .conf file loses the ones around a value.
func quoteWhenNeeded(word string) string {
	if word != "" && !strings.ContainsAny(word, " \t'\"\\") {
		return word
	}
	return quoteForShell(word)
}

// shellWords separates words as a shell does, without expanding anything. It is not complete
// when a quote never closes.
func shellWords(line string) (words []string, isComplete bool) {
	reader := wordReader{}
	for _, letter := range line {
		reader.read(letter)
	}
	reader.finish()
	return reader.words, reader.quote == 0 && !reader.isEscaped
}

type wordReader struct {
	words     []string
	word      strings.Builder
	quote     rune
	isEscaped bool
	// isWord is also true for an empty word in quotes.
	isWord bool
}

func (r *wordReader) read(letter rune) {
	switch {
	case r.isEscaped:
		r.add(letter)
		r.isEscaped = false
	case letter == '\\' && r.quote != '\'':
		r.isEscaped = true
	case letter == r.quote:
		r.quote = 0
	case r.quote == 0 && slices.Contains([]rune{'\'', '"'}, letter):
		r.quote, r.isWord = letter, true
	case r.quote == 0 && slices.Contains([]rune{' ', '\t'}, letter):
		r.finish()
	default:
		r.add(letter)
	}
}

func (r *wordReader) add(letter rune) {
	r.word.WriteRune(letter)
	r.isWord = true
}

func (r *wordReader) finish() {
	if r.isWord {
		r.words = append(r.words, r.word.String())
	}
	r.word.Reset()
	r.isWord = false
}
