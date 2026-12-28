package loader_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/settings"
)

func TestGameIsOnlyAVersionThatSurelyServes(t *testing.T) {
	const (
		original = "versions/26.1.2/26.1.2.json"
		joined   = "versions/Fabric 26.1.2/Fabric 26.1.2.json"
	)
	complete := `{"id":"Fabric 26.1.2","type":"modified","jar":"26.1.2","libraries":[{"name":"net.fabricmc:fabric-loader:0.19.2"}]}`
	vanilla := instance.Target{Version: "26.1.2", Loader: instance.Vanilla}
	for name, test := range map[string]struct {
		files   map[string]string
		target  instance.Target
		release string
		want    launcher.Game
	}{
		"nothing": {target: target},
		"complete": {
			files: map[string]string{joined: complete}, target: target,
			want: launcher.Game{Name: "Fabric 26.1.2", Minecraft: "26.1.2", Kind: "modified"},
		},
		"without the version that it extends": {files: map[string]string{newest: describe("26.1.2", "0.20.1")}, target: target},
		"with the version that it extends": {
			files:  map[string]string{newest: describe("26.1.2", "0.20.1"), original: `{"id":"26.1.2"}`},
			target: target, want: launcher.Game{Name: "fabric-loader-0.20.1-26.1.2", Minecraft: "26.1.2"},
		},
		"the newest that is ready": {
			files:  map[string]string{newest: describe("26.1.2", "0.20.1"), joined: complete},
			target: target, want: launcher.Game{Name: "Fabric 26.1.2", Minecraft: "26.1.2", Kind: "modified"},
		},
		"older than the modpack needs": {files: map[string]string{joined: complete}, target: target, release: "0.20.0"},
		"maybe older than the modpack needs": {
			files:  map[string]string{joined: `{"id":"Fabric 26.1.2","jar":"26.1.2"}`},
			target: target, release: "0.20.0",
		},
		"another name inside": {files: map[string]string{"versions/Fabric mine/Fabric mine.json": complete}, target: target},
		"without mods": {
			files: map[string]string{original: `{"id":"26.1.2","type":"release"}`}, target: vanilla,
			want: launcher.Game{Name: "26.1.2", Minecraft: "26.1.2", Kind: "release"},
		},
		"something else that extends the game": {
			files: map[string]string{
				original:                          `{"id":"26.1.2"}`,
				"versions/OptiFine/OptiFine.json": `{"id":"OptiFine","inheritsFrom":"26.1.2"}`,
			},
			target: vanilla, want: launcher.Game{Name: "26.1.2", Minecraft: "26.1.2"},
		},
		"unknown version": {files: map[string]string{joined: complete}, target: instance.Target{Version: instance.UnknownVersion, Loader: "fabric"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := newPlace(t, test.files).manager.Game(test.target, test.release, legacy); got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestGameIsOnlyAProfileWithTheSameVersion(t *testing.T) {
	const (
		components = `{"components":[{"uid":"org.lwjgl3","version":"3.4.1"},{"uid":"net.minecraft","version":"26.1.2"},
			{"uid":"net.fabricmc.fabric-loader","version":"0.20.1"}]}`
		disabled = `{"components":[{"uid":"net.minecraft","version":"26.1.2"},
			{"uid":"net.fabricmc.fabric-loader","version":"0.20.1","disabled":true}]}`
		ofATLauncher = `{"id":"26.1.2","launcher":{"name":"My profile","loaderVersion":{"type":"Fabric","version":"0.20.1"}}}`
	)
	vanilla := instance.Target{Version: "26.1.2", Loader: instance.Vanilla}
	for name, test := range map[string]struct {
		files map[string]string
		// game is the folder of the game, inside the one of the profile.
		game    string
		target  instance.Target
		release string
		want    bool
	}{
		"same version":                 {files: map[string]string{"mmc-pack.json": components}, game: "minecraft", target: target, want: true},
		"hidden folder of the game":    {files: map[string]string{"mmc-pack.json": components}, game: ".minecraft", target: target, want: true},
		"older than the modpack needs": {files: map[string]string{"mmc-pack.json": components}, game: "minecraft", target: target, release: "0.21.0"},
		"without the loader":           {files: map[string]string{"mmc-pack.json": components}, game: "minecraft", target: vanilla},
		"another version":              {files: map[string]string{"mmc-pack.json": components}, game: "minecraft", target: instance.Target{Version: "26.4", Loader: "fabric"}},
		"disabled loader":              {files: map[string]string{"mmc-pack.json": disabled}, game: "minecraft", target: target},
		"disabled loader, and no mods": {files: map[string]string{"mmc-pack.json": disabled}, game: "minecraft", target: vanilla, want: true},
		"goes to the newest version": {
			files: map[string]string{"mmc-pack.json": components, "instance.cfg": "[General]\nUseLatestMinecraftVersion=true\n"},
			game:  "minecraft", target: target,
		},
		"ATLauncher":                  {files: map[string]string{"instance.json": ofATLauncher}, target: target, want: true},
		"ATLauncher, another version": {files: map[string]string{"instance.json": ofATLauncher}, target: vanilla},
		"ATLauncher without a loader": {files: map[string]string{"instance.json": `{"id":"26.1.2","launcher":{}}`}, target: vanilla, want: true},
		"nothing to read":             {game: "minecraft", target: target},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPlace(t, nil)
			profile := filepath.Join(p.minecraft, "MyProfile")
			for path, content := range test.files {
				p.put(filepath.Join("MyProfile", path), content)
			}
			if err := os.MkdirAll(filepath.Join(profile, test.game), 0o755); err != nil {
				t.Fatal(err)
			}
			if _, err := settings.SetMinecraftDirectory(p.home, filepath.Join(profile, test.game)); err != nil {
				t.Fatal(err)
			}
			got := p.manager.Game(test.target, test.release, prism)
			if isFound := got.Name == "MyProfile"; isFound != test.want {
				t.Errorf("got %+v, want it: %t", got, test.want)
			}
		})
	}
}
