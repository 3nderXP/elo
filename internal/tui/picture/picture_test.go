package picture

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
)

func TestDrawFillsTheCells(t *testing.T) {
	for _, size := range []image.Point{{X: 4, Y: 2}, {X: 6, Y: 3}, {X: 12, Y: 6}} {
		drawn := Draw(ForInstance("pack"), size, color.Black)
		if width, height := lipgloss.Size(drawn); width != size.X || height != size.Y {
			t.Errorf("got %dx%d, want %v", width, height, size)
		}
	}
}

func TestCellShowsAShape(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.SetRGBA(0, 0, color.RGBA{255, 0, 0, 255})
	source.SetRGBA(1, 1, color.RGBA{255, 0, 0, 255})
	if drawn := ansi.Strip(Draw(source, image.Pt(1, 1), color.Black)); drawn != "▚" && drawn != "▞" {
		t.Errorf("got %q", drawn)
	}
}

func TestArtUsesOnlyItsColors(t *testing.T) {
	arts := map[string][]string{"block": blockArt}
	colors := map[string]map[rune]color.RGBA{"block": blockColors[0]}
	for kind, art := range addonArt {
		arts[string(kind)], colors[string(kind)] = art, addonColors[kind]
	}
	for name, art := range arts {
		for _, line := range art {
			if len(line) != len(art) {
				t.Errorf("%s is not a square: %q", name, line)
			}
			for _, letter := range strings.ReplaceAll(line, ".", "") {
				if _, known := colors[name][letter]; !known {
					t.Errorf("%s has no color for %q", name, letter)
				}
			}
		}
	}
}

func TestEveryKindHasArt(t *testing.T) {
	for _, kind := range []addon.Type{addon.Mod, addon.ResourcePack, addon.Shader, addon.Modpack, "unknown"} {
		if ForAddon(kind) == nil {
			t.Errorf("%q has no art", kind)
		}
	}
}
