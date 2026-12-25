package theme

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestThemesMatchTheWebsite(t *testing.T) {
	for stylesheet, theme := range map[string]Theme{"style.css": Overworld, "end.css": End} {
		t.Run(theme.Name, func(t *testing.T) { requireSamePalette(t, stylesheet, theme.Palette) })
	}
}

func requireSamePalette(t *testing.T, stylesheet string, palette Palette) {
	t.Helper()
	css, err := os.ReadFile("../../../site/assets/css/" + stylesheet)
	if err != nil {
		t.Fatal(err)
	}
	for variable, got := range map[string]color.Color{
		"text":      palette.Text,
		"dim":       palette.Muted,
		"grass-lit": palette.Accent,
		"sky-lit":   palette.Structure,
		"oak":       palette.Selection,
		"alert":     palette.Alert,
		"ink":       palette.Ink,
		"panel":     palette.Panel,
		"stone":     palette.Stone,
	} {
		match := regexp.MustCompile(`--` + variable + `: (#[0-9A-F]{6});`).FindSubmatch(css)
		if match == nil {
			t.Errorf("the website has no --%s", variable)
			continue
		}
		if want := string(match[1]); hexadecimal(got) != want {
			t.Errorf("--%s is %s on the website and %s here", variable, want, hexadecimal(got))
		}
	}
}

// 4.5 is the minimum contrast for text in WCAG 2, level AA.
func TestTextIsReadableInEveryTheme(t *testing.T) {
	const minimum = 4.5
	for _, theme := range All() {
		palette := theme.Palette
		pairs := map[string][2]color.Color{
			"text on panel":      {palette.Text, palette.Panel},
			"muted on panel":     {palette.Muted, palette.Panel},
			"accent on panel":    {palette.Accent, palette.Panel},
			"structure on panel": {palette.Structure, palette.Panel},
			"alert on panel":     {palette.Alert, palette.Panel},
			"text on stone":      {palette.Text, palette.Stone},
			"ink on accent":      {palette.Ink, palette.Accent},
			"ink on selection":   {palette.Ink, palette.Selection},
			"ink on minimize":    {palette.Ink, palette.Controls.Minimize},
			"ink on maximize":    {palette.Ink, palette.Controls.Maximize},
			"ink on close":       {palette.Ink, palette.Controls.Close},
		}
		for name, pair := range pairs {
			if got := contrast(pair[0], pair[1]); got < minimum {
				t.Errorf("%s: %s has contrast %.1f, want at least %.1f", theme.Name, name, got, minimum)
			}
		}
	}
}

func hexadecimal(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return strings.ToUpper(fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8))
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
