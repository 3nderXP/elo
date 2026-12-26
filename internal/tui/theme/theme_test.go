package theme

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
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
			for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI256} {
				if got := contrast(profile.Convert(pair[0]), profile.Convert(pair[1])); got < minimum {
					t.Errorf("%s: %s has contrast %.1f in %s, want at least %.1f", theme.Name, name, got, profile, minimum)
				}
			}
		}
	}
}

func TestEveryPixelOfTheArtHasAColor(t *testing.T) {
	for _, theme := range All() {
		for position, thing := range slices.Concat(theme.Scene.Sky, theme.Scene.Things) {
			t.Run(fmt.Sprintf("%s %d", theme.Name, position), func(t *testing.T) { requireComplete(t, thing) })
		}
	}
}

func requireComplete(t *testing.T, thing Thing) {
	t.Helper()
	rows := strings.Split(strings.TrimSpace(thing.Art), "\n")
	if len(rows[0]) > thing.Spacing {
		t.Errorf("is %d wide and repeats every %d", len(rows[0]), thing.Spacing)
	}
	for _, row := range rows {
		if len(row) != len(rows[0]) {
			t.Errorf("the row %q is not as wide as the first", row)
		}
	}
	if thing.Stem.Rows+thing.Stem.Above > len(rows) || (thing.Stem.Most > 0) != (thing.Stem.Rows > 0) {
		t.Errorf("the stem %+v is not a part of the %d rows", thing.Stem, len(rows))
	}
	for _, letter := range strings.NewReplacer(".", "", "\n", "").Replace(thing.Art + strings.Join(thing.Smaller, "")) {
		if thing.Colors[letter] == nil {
			t.Errorf("%q has no color", letter)
		}
	}
	nearer := thing.Art
	for _, art := range thing.Smaller {
		requireWholeCells(t, art)
		if strings.Count(art, "\n") >= strings.Count(nearer, "\n") {
			t.Errorf("is as tall far away as it is nearer:\n%s", art)
		}
		nearer = art
	}
}

// Without arms and two legs, something dark with bright eyes is not an enderman.
func TestEndermenHaveTheirShapeAtAnyDistance(t *testing.T) {
	for _, art := range []string{enderman, farEnderman, fartherEnderman} {
		rows := strings.Split(strings.TrimSpace(art), "\n")
		widthOf := func(row string) int { return len(strings.Trim(row, ".")) }
		if head, shoulders := widthOf(rows[0]), widthOf(rows[len(rows)/3]); shoulders < head+2 {
			t.Errorf("there are no arms at the sides of the body:\n%s", art)
		}
		if legs := strings.FieldsFunc(rows[len(rows)-1], func(letter rune) bool { return letter == '.' }); len(legs) != 2 {
			t.Errorf("it has %d legs:\n%s", len(legs), art)
		}
	}
}

// A cell of the terminal has two rows and two halves of a column.
func requireWholeCells(t *testing.T, art string) {
	t.Helper()
	rows := strings.Split(strings.TrimSpace(art), "\n")
	if len(rows)%2 != 0 || len(rows[0])%2 != 0 {
		t.Errorf("%d rows of %d letters do not fill cells:\n%s", len(rows), len(rows[0]), art)
	}
	for _, row := range rows {
		if len(row) != len(rows[0]) {
			t.Errorf("the row %q is not as wide as the first", row)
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
