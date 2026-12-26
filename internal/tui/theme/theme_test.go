package theme

import (
	"fmt"
	"image/color"
	"os"
	"regexp"
	"slices"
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

func TestTextIsReadableInEveryTheme(t *testing.T) {
	for _, theme := range All() {
		for _, problem := range theme.Palette.Unreadable() {
			t.Errorf("%s: %s", theme.Name, problem)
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
