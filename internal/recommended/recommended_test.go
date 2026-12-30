package recommended_test

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/recommended"
)

func TestSiteHasTheSameAddons(t *testing.T) {
	page, err := os.ReadFile("../../site/index.html")
	if err != nil {
		t.Fatal(err)
	}
	var cards recommended.List
	for _, found := range regexp.MustCompile(`data-recommended="([^"]+)"`).FindAllSubmatch(page, -1) {
		cards = append(cards, addon.Key(found[1]))
	}
	if !slices.Equal(cards, recommended.Addons) {
		t.Errorf("the site has %q, and the program has %q", cards, recommended.Addons)
	}
}
