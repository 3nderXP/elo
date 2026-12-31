package cli

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

const clearLine = "\r\x1b[2K"

// progressReporter shows the running download, always on the same line of a terminal.
func (a App) progressReporter(describe i18n.ProgressText) func(addon.Progress) {
	return func(progress addon.Progress) {
		if progress.Done >= progress.Total {
			return
		}
		number := progress.Done + 1
		percent := 100 * number / progress.Total
		text := describe(progress.Name, number, progress.Total, percent)
		if a.Console.Stdout.IsTerminal {
			a.Console.Stdout.advance(percent, text)
			return
		}
		a.inform(text)
	}
}

const barWidth = 20

// advance cuts the text, because only one line can be cleared.
func (o Output) advance(percent int, text string) {
	if o.Width > 0 {
		text = ansi.Truncate(text, max(o.Width-barWidth-len("[] ")-1, 0), "…")
	}
	fmt.Fprint(o, clearLine, o.bar(percent), " ", text)
}

func (o Output) bar(percent int) string {
	full := barWidth * min(percent, 100) / 100
	return "[" + o.paint(strings.Repeat("#", full), good) + o.paint(strings.Repeat("-", barWidth-full), faint) + "]"
}

func (a App) endProgress() {
	if a.Console.Stdout.IsTerminal {
		fmt.Fprint(a.Console.Stdout, clearLine)
	}
}
