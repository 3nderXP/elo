package tui

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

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

func TestSecretButtonTwinkles(t *testing.T) {
	for name, u := range map[string]*user{"with an instance": newUserWith(t, "pack"), "first time": newUserWith(t)} {
		seen := map[bool]int{}
		for range 12 {
			seen[strings.Contains(u.screen(), twinkleSymbol)]++
			u.app.feelBreeze()
		}
		if seen[true] != 2 || seen[false] != 10 {
			t.Errorf("%s: twinkles in %d of 12 breezes", name, seen[true])
		}
	}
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

	u.use(secretButton)
	u.requireSees("Secret code", "Unlock")
	u.paste("0000-0000-0000")
	u.press("enter", "enter")
	u.requireSees("Nothing opens with this code")
	u.press("esc")
	u.use(secretButton)
	u.paste(code.String())
	u.press("enter", "enter")
	u.requireSees("The theme Desert is yours.")
	before := u.app.theme.Scene.SkyTop
	_, shelf[name], err = gift.Wrap(code, bytes.Replace(content, []byte("#4F9BD8"), []byte("#101820"), 1))
	if err != nil {
		t.Fatal(err)
	}
	u.use(secretButton)
	u.paste(code.String())
	u.press("enter", "enter")
	if u.app.theme.Scene.SkyTop == before {
		t.Error("the newer version of the gift is not on the screen")
	}
	if saved := settings.PreferencesIn(u.core.Home).Theme; saved != "desert" || u.app.theme.Name != "Desert" {
		t.Errorf("saved %q, uses %q", saved, u.app.theme.Name)
	}

	options := u.app.options
	options.Core, options.Preferences = u.app.run.core, settings.PreferencesIn(u.core.Home)
	if again := New(options); again.theme.Name != "Desert" {
		t.Errorf("the next time it uses %q", again.theme.Name)
	}
	if err := os.RemoveAll(u.core.Home.GiftsDirectory()); err != nil {
		t.Fatal(err)
	}
	if without := New(options); without.theme.Name != theme.Overworld.Name {
		t.Errorf("without the gift it uses %q", without.theme.Name)
	}
}
