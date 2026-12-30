package widget

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestWidthIsTheOneOfLipGloss(t *testing.T) {
	styled := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ff8800"))
	for _, text := range []string{
		"", "plain", "ação útil", "two\nlonger line\n", styled.Render("Instâncias"), styled.Render("a\nbcd") + "x",
		"▀▄█░", "e\xcc\x81", "a\xc2\xadb", "日本語", "👩‍🚀 mod", "§6Immersive§8_", "oωo (owo-lib)", "▸ ◂ ✕", "tab\there", "\U000F0000\U000FFFFDa", "\U000F0000e\xcc\x81",
		"cut \x1b[1", "cut \x1b[31", "\x1b[2K erased mod", "\x1b]8;;https://a.test\x1b\\link\x1b]8;;\x1b\\",
	} {
		if got, want := WidthOf(text), lipgloss.Width(text); got != want {
			t.Errorf("%q is %d wide, want %d", text, got, want)
		}
	}
}

func TestEverySimpleCharacterTakesOneColumn(t *testing.T) {
	for character := rune(' '); character <= LastMark; character++ {
		if text := "a" + string(character) + "a"; takesOneColumn(character) && lipgloss.Width(text) != len("aaa") {
			t.Errorf("%U takes %d columns", character, lipgloss.Width(text)-len("aa"))
		}
	}
}
