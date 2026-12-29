// Command elo-concept opens the sketch of the next interface, for developers.
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/concept"
	"github.com/3nderXP/elo/internal/tui/theme"
)

func main() {
	messages := i18n.MessagesIn(i18n.Detect(os.Getenv, ""))
	if _, err := tea.NewProgram(concept.New(messages, theme.All(), concept.Options{})).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
