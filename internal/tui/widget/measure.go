package widget

import (
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

const styleStart = "\x1b["

// WidthOf returns how many columns the widest line takes. Lip Gloss looks for characters
// made of several others, which is most of the time of a frame, so it only measures the
// lines that may have them.
func WidthOf(text string) int {
	widest := 0
	for line := range strings.SplitSeq(text, "\n") {
		width, isSimple := widthOfSimple(line)
		if !isSimple {
			width = lipgloss.Width(line)
		}
		widest = max(widest, width)
	}
	return widest
}

// widthOfSimple understands only text and the colors that Lip Gloss writes.
func widthOfSimple(line string) (width int, isSimple bool) {
	for at := 0; at < len(line); {
		if strings.HasPrefix(line[at:], styleStart) {
			end := endOfStyle(line, at+len(styleStart))
			if end < 0 {
				return 0, false
			}
			at = end
			continue
		}
		character, size := utf8.DecodeRuneInString(line[at:])
		if !takesOneColumn(character) {
			return 0, false
		}
		width++
		at += size
	}
	return width, true
}

// endOfStyle returns where the text continues, or -1 when something else has the start of a
// style.
func endOfStyle(line string, at int) int {
	for ; at < len(line); at++ {
		if line[at] == 'm' {
			return at + 1
		}
		if line[at] != ';' && (line[at] < '0' || line[at] > '9') {
			return -1
		}
	}
	return -1
}

// takesOneColumn accepts ASCII, the letters of European languages, what draws frames and
// pictures, the symbols of Elo, and the private characters that keep the place of something else.
func takesOneColumn(character rune) bool {
	return character >= ' ' && character <= '~' ||
		character >= '─' && character <= '◼' ||
		character >= '®' && character <= 'ɏ' ||
		character >= '‐' && character <= '‧' ||
		character >= '←' && character <= '⌙' ||
		isPrivate(character)
}
