package gallery_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/tui/gallery"
	"github.com/3nderXP/elo/internal/tui/theme"
)

func TestShowsTheSamplesInTheFirstTheme(t *testing.T) {
	t.Setenv("ELO_LANG", "en")
	t.Setenv("ELO_MOTION", "off")
	app, err := gallery.New(t.TempDir(), append(theme.Catalog{theme.Nether}, theme.All()...))
	if err != nil {
		t.Fatal(err)
	}
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	run(app, app.Init())
	app.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	screen := ansi.Strip(app.View().Content)
	for _, name := range []string{"Cozy-Valley", "Deep-Caves", "Plain"} {
		if !strings.Contains(screen, name) {
			t.Errorf("%s is not on the screen:\n%s", name, screen)
		}
	}
}

// run only follows what loads, because the clouds never end.
func run(app tea.Model, command tea.Cmd) {
	if command == nil {
		return
	}
	message := command()
	if several, isBatch := message.(tea.BatchMsg); isBatch {
		for _, one := range several {
			run(app, one)
		}
		return
	}
	app.Update(message)
}
