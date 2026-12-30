package widget

import (
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Ink gives colors to text. A style of Lip Gloss also measures, aligns, and wraps, which took a third of the
// time of a frame.
type Ink struct {
	foreground, background color.Color
	isBold                 bool
}

func (i Ink) Foreground(c color.Color) Ink {
	i.foreground = c
	return i
}

func (i Ink) Background(c color.Color) Ink {
	i.background = c
	return i
}

func (i Ink) Bold(isBold bool) Ink {
	i.isBold = isBold
	return i
}

var withoutTabs = strings.NewReplacer("\r\n", "\n", "\t", "    ")

// Render makes every line as wide as the widest one, because what is behind the text has a color too.
func (i Ink) Render(text string) string {
	if strings.ContainsAny(text, "\t\r") {
		text = withoutTabs.Replace(text)
	}
	start, end := i.Around()
	if !strings.Contains(text, "\n") {
		return start + text + end
	}
	width, lines := WidthOf(text), strings.Split(text, "\n")
	for at, line := range lines {
		lines[at] = start + line + strings.Repeat(" ", width-WidthOf(line)) + end
	}
	return strings.Join(lines, "\n")
}

// Around returns what goes before and after a text. Both are empty where there are no colors.
func (i Ink) Around() (start, end string) {
	const longest = len("\x1b[1;38;2;255;255;255;48;2;255;255;255m")
	codes := make([]byte, 0, longest)
	if i.isBold {
		codes = append(codes, ";1"...)
	}
	codes = appendColor(codes, "38", i.foreground, ansi.Style.ForegroundColor)
	codes = appendColor(codes, "48", i.background, ansi.Style.BackgroundColor)
	if len(codes) == 0 {
		return "", ""
	}
	return "\x1b[" + string(codes[1:]) + "m", ansi.ResetStyle
}

// appendColor asks the library only for the colors of a terminal with few of them.
func appendColor(codes []byte, layer string, wanted color.Color, named func(ansi.Style, ansi.Color) ansi.Style) []byte {
	if wanted == nil || wanted == (lipgloss.NoColor{}) {
		return codes
	}
	mixed, isMixed := wanted.(color.RGBA)
	if !isMixed {
		return append(append(codes, ';'), strings.Join(named(nil, wanted), ";")...)
	}
	codes = append(append(append(codes, ';'), layer...), ";2"...)
	for _, channel := range []uint8{mixed.R, mixed.G, mixed.B} {
		codes = strconv.AppendUint(append(codes, ';'), uint64(channel), 10)
	}
	return codes
}
