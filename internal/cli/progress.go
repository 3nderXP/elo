package cli

import (
	"fmt"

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
		text := describe(progress.Name, number, progress.Total, 100*number/progress.Total)
		if a.Console.ShowsScreens {
			fmt.Fprint(a.Console.Stdout, clearLine, a.Messages.Prefixes.Info, " ", text)
			return
		}
		a.inform(text)
	}
}

func (a App) endProgress() {
	if a.Console.ShowsScreens {
		fmt.Fprint(a.Console.Stdout, clearLine)
	}
}
