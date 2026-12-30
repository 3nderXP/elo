package widget

import (
	"image"
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func TestInkIsTheOneOfLipGloss(t *testing.T) {
	size := image.Pt(20, 3)
	colors := []color.Color{
		lipgloss.NoColor{}, lipgloss.Color("#ff8800"), color.RGBA{R: 1, G: 20, B: 0, A: 255}, lipgloss.Color("3"), lipgloss.Color("11"), lipgloss.Color("200"),
	}
	for _, foreground := range colors {
		for _, background := range colors {
			for _, isBold := range []bool{false, true} {
				style := lipgloss.NewStyle().Foreground(foreground).Background(background).Bold(isBold)
				ink := Ink{}.Foreground(foreground).Background(background).Bold(isBold)
				for _, text := range []string{"plain", "  ", "two\nlonger line\n", "ação\n日本語", "tab\there", "of\r\nWindows"} {
					if got, want := ink.Render(text), style.Render(text); !looksLike(landOf(size, got), landOf(size, want)) {
						t.Fatalf("%q in %v over %v is %q, want %q", text, foreground, background, got, want)
					}
				}
			}
		}
	}
}

// looksLike leaves out the style of a blank, where only the color behind it is seen.
func looksLike(one, other *lipgloss.Canvas) bool {
	for y := range one.Height() {
		for x := range one.Width() {
			got, want := *one.CellAt(x, y), *other.CellAt(x, y)
			if got.Content == " " {
				got.Style, want.Style = uv.Style{Bg: got.Style.Bg}, uv.Style{Bg: want.Style.Bg}
			}
			if got != want {
				return false
			}
		}
	}
	return true
}
