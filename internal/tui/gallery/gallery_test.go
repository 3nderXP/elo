package gallery

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/tui/theme"
)

func TestFillsAnyTerminal(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 30}, {Width: 80, Height: 24}, {Width: 20, Height: 5}, {Width: 1, Height: 1}} {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI, colorprofile.ASCII} {
			t.Run(fmt.Sprintf("%dx%d %s", size.Width, size.Height, profile), func(t *testing.T) {
				gallery := New(theme.All())
				gallery.Update(size)
				gallery.Update(tea.ColorProfileMsg{Profile: profile})
				for _, key := range []rune{'f', 'd', 't', '+', '-'} {
					gallery.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
					requireFits(t, gallery.draw(), size)
				}
			})
		}
	}
}

func requireFits(t *testing.T, screen string, size tea.WindowSizeMsg) {
	t.Helper()
	if got := strings.Count(screen, "\n") + 1; got > size.Height {
		t.Errorf("drew %d lines in a terminal with %d", got, size.Height)
	}
	if got := lipgloss.Width(screen); got > size.Width {
		t.Errorf("drew %d columns in a terminal with %d", got, size.Width)
	}
}
