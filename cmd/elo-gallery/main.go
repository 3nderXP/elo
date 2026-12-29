// Command elo-gallery shows the interface over sample instances, for developers.
package main

import (
	"fmt"
	"os"

	"github.com/3nderXP/elo/internal/tui/gallery"
	"github.com/3nderXP/elo/internal/tui/theme"
)

func main() {
	if err := gallery.Run(theme.All()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
