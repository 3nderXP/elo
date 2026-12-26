package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

// packShop only has modpacks.
type packShop struct{ *shop }

func (packShop) About() addon.About {
	return addon.About{Title: "Feed The Beast", Types: []addon.Type{addon.Modpack}}
}

func newUserWithTwoProviders(t *testing.T) (*user, *shop) {
	t.Helper()
	u := newUserWith(t, "pack")
	other := newShop()
	other.packVersion = "2.0"
	other.publishPack(t, "a.jar")
	u.core.Addons.Providers()["ftb"] = packShop{other}
	u.app = New(Options{Version: "v1", Messages: i18n.MessagesIn(i18n.English), MessagesIn: messagesIn, Core: u.core})
	u.app.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	u.do(u.app.Init())
	return u, other
}

func TestModpacksComeFromTheChosenProvider(t *testing.T) {
	u, other := newUserWithTwoProviders(t)
	u.openSearch()
	u.requireHides("Provider")
	u.press("shift+tab", "left")
	u.requireSees("Provider", "Modrinth", "Results (0 of 0)")
	if len(other.searches) != 0 {
		t.Fatalf("asked the other provider: %+v", other.searches)
	}
	u.press("tab", "tab", "right")
	u.requireSees("Feed The Beast", "Results (1 of 1)", "ADVENTURE")

	u.press("tab", "tab", "enter")
	u.write("-ftb")
	u.press("enter", "enter")
	u.requireSees("Adventure", "2.0")
}

func TestProviderIsPickedFromAList(t *testing.T) {
	u, _ := newUserWithTwoProviders(t)
	u.openSearch()
	u.press("shift+tab", "left", "tab", "tab", "enter")
	u.requireSees("Provider", "Feed The Beast", "Modrinth")
	u.press("up", "enter")
	u.requireSees("Results (1 of 1)", "ADVENTURE")
}
