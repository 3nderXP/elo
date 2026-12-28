package launcher

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/settings"
)

func TestOnlyStartsAGameWithCertainty(t *testing.T) {
	profile, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	direct, directPrism := legacy, prism
	direct.StartsGame, directPrism.StartsGame = true, true
	game := Game{Name: "Fabric 1.21.1", Minecraft: "1.21.1"}
	for name, test := range map[string]struct {
		chosen    Launcher
		game      Game
		hidden    map[string]bool
		folders   []Folder
		minecraft string
		want      bool
	}{
		"in the list":                {chosen: direct, game: game, want: true},
		"cannot be asked":            {chosen: legacy, game: game},
		"nothing serves":             {chosen: direct},
		"hidden in the list":         {chosen: direct, game: game, hidden: map[string]bool{game.Name: true}},
		"its own profile":            {chosen: directPrism, game: game, minecraft: profile, folders: []Folder{{Path: profile, Product: prism.Product}}, want: true},
		"profile of another program": {chosen: directPrism, game: game, minecraft: profile, folders: []Folder{{Path: profile, Product: "PolyMC"}}},
		"not a profile":              {chosen: directPrism, game: game, minecraft: profile},
	} {
		t.Run(name, func(t *testing.T) {
			home := newHome(t)
			if test.minecraft != "" {
				if _, err := settings.SetMinecraftDirectory(home, test.minecraft); err != nil {
					t.Fatal(err)
				}
			}
			launchers := NewManager(home, computer{hidden: test.hidden, folders: test.folders}, freeLock{})
			if got := launchers.CanStart(test.chosen, test.game); got != test.want {
				t.Errorf("can start: %t, want %t", got, test.want)
			}
			_, wasAsked := errors.AsType[startedError](launchers.Play(test.chosen, test.game))
			if wasAsked != test.want {
				t.Errorf("asked for the game: %t, want %t", wasAsked, test.want)
			}
		})
	}
}
