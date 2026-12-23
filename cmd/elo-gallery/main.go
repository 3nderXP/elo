package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/gallery"
)

func main() {
	if _, err := tea.NewProgram(gallery.New()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
