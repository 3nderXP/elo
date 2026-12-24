package widget

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/tui/theme"
)

func TestTaskbarDropsHintsThatDoNotFit(t *testing.T) {
	bar := Taskbar{Tasks: []Task{{ID: "one", Title: "one"}}, Hint: "tab next · esc close"}
	for width, want := range map[int]string{40: "tab next · esc close", 20: "tab next", 12: ""} {
		drawn := strings.TrimSpace(ansi.Strip(bar.Draw(theme.All()[0].Palette, width).Text))
		if got := strings.TrimSpace(strings.TrimPrefix(drawn, "◇ one")); got != want {
			t.Errorf("%d columns show %q, want %q", width, got, want)
		}
	}
}
