package widget

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/tui/theme"
)

func TestTallButtonHasTheSameFaceAroundTheLabel(t *testing.T) {
	lines := strings.Split(ansi.Strip(Button{Label: "Save", Shape: Tall}.Draw(theme.Palette{}).Text), "\n")
	if want := []string{"▄▄▄▄▄▄▄▄", "  Save  ", "▀▀▀▀▀▀▀▀"}; !slices.Equal(lines, want) {
		t.Errorf("got %q, want %q", lines, want)
	}
}
