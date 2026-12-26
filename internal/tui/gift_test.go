package tui

import (
	"bytes"
	"context"
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
)

type giftShelf map[string][]byte

func (s giftShelf) Take(_ context.Context, name string) ([]byte, error) {
	wrapped, found := s[name]
	if !found {
		return nil, gift.UnknownCodeError{}
	}
	return wrapped, nil
}

func nameOfTheme(content []byte) (string, error) {
	read, err := theme.Read(content)
	return read.Name, err
}

func TestSecretCodeUnlocksAThemeAtOnce(t *testing.T) {
	u := newUserWith(t, "first")
	content, err := os.ReadFile("theme/testdata/desert.toml")
	if err != nil {
		t.Fatal(err)
	}
	code := gift.DrawCode()
	name, wrapped, err := gift.Wrap(code, content)
	if err != nil {
		t.Fatal(err)
	}
	shelf := giftShelf{name: wrapped}
	u.app.run.core.Gifts = gift.NewManager(u.core.Home, shelf, nameOfTheme)
	u.app.furnish()

	u.press("down", "down", "down", "right", "right")
	u.requireSees("Got a secret code? Type it here")
	u.press("enter")
	u.requireSees("Secret code", "Unlock")
	u.send(tea.PasteMsg{Content: "0000-0000-0000"})
	u.press("enter", "enter")
	u.requireSees("Nothing opens with this code")
	u.press("esc")
	u.clickOn(secretSymbol)
	u.send(tea.PasteMsg{Content: code.String()})
	u.press("enter", "enter")
	u.requireSees("The theme Desert is yours.")
	before := u.app.look.theme.Scene.SkyTop
	_, shelf[name], err = gift.Wrap(code, bytes.Replace(content, []byte("#4F9BD8"), []byte("#101820"), 1))
	if err != nil {
		t.Fatal(err)
	}
	u.press("down", "down", "down", "right", "right", "enter")
	u.send(tea.PasteMsg{Content: code.String()})
	u.press("enter", "enter")
	if u.app.look.theme.Scene.SkyTop == before {
		t.Error("the newer version of the gift is not on the screen")
	}
	if saved := settings.PreferencesIn(u.core.Home).Theme; saved != "desert" || u.app.look.theme.Name != "Desert" {
		t.Errorf("saved %q, uses %q", saved, u.app.look.theme.Name)
	}

	options := u.app.options
	options.Core, options.Preferences = u.app.run.core, settings.PreferencesIn(u.core.Home)
	if again := New(options); again.look.theme.Name != "Desert" {
		t.Errorf("the next time it uses %q", again.look.theme.Name)
	}
	if err := os.RemoveAll(u.core.Home.GiftsDirectory()); err != nil {
		t.Fatal(err)
	}
	if without := New(options); without.look.theme.Name != theme.Overworld.Name {
		t.Errorf("without the gift it uses %q", without.look.theme.Name)
	}
}
