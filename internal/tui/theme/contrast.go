package theme

import (
	"fmt"
	"image/color"
	"math"

	"github.com/charmbracelet/colorprofile"
)

// leastContrast is the minimum for text in WCAG 2, level AA.
const leastContrast = 4.5

// Unreadable returns the texts that do not stand out from what is behind them.
func (p Palette) Unreadable() []string {
	pairs := []struct {
		name        string
		text, below color.Color
	}{
		{"text on panel", p.Text, p.Panel},
		{"muted on panel", p.Muted, p.Panel},
		{"accent on panel", p.Accent, p.Panel},
		{"structure on panel", p.Structure, p.Panel},
		{"alert on panel", p.Alert, p.Panel},
		{"text on stone", p.Text, p.Stone},
		{"ink on accent", p.Ink, p.Accent},
		{"ink on selection", p.Ink, p.Selection},
		{"ink on minimize", p.Ink, p.Controls.Minimize},
		{"ink on maximize", p.Ink, p.Controls.Maximize},
		{"ink on close", p.Ink, p.Controls.Close},
	}
	var found []string
	for _, pair := range pairs {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI256} {
			if got := contrast(profile.Convert(pair.text), profile.Convert(pair.below)); got < leastContrast {
				found = append(found, fmt.Sprintf("%s has contrast %.1f in %s, want at least %.1f", pair.name, got, profile, leastContrast))
			}
		}
	}
	return found
}

func contrast(a, b color.Color) float64 {
	lighter, darker := luminance(a), luminance(b)
	if lighter < darker {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05)
}

func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

func linear(channel uint32) float64 {
	value := float64(channel) / 0xffff
	if value <= 0.04045 {
		return value / 12.92
	}
	return math.Pow((value+0.055)/1.055, 2.4)
}
