//go:build unix

package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/launcher"
)

func TestAsksEachLauncherInItsOwnWay(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	launchers := Launchers{desktop: desktop}
	for name, want := range map[string]string{
		"Legacy Launcher":    "--new|--version|Fabric 1.21.1|--launch|",
		"Prism Launcher":     "--new|--launch|Fabric 1.21.1|",
		"PolyMC":             "--new|--launch|Fabric 1.21.1|",
		"MultiMC":            "--new|--launch|Fabric 1.21.1|",
		"ATLauncher":         "--new|--launch|Fabric 1.21.1|",
		"Minecraft Launcher": "--new|",
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			program, mark := filepath.Join(folder, "program"), filepath.Join(folder, "asked")
			put(t, program, "#!/bin/sh\nprintf '%s|' \"$@\" > '"+mark+"'\n", 0o755)
			entry := addEntry(t, desktop, "one.desktop", "Name="+name+"\nExec=\""+program+"\" --new %U")
			chosen, err := launchers.Find(entry)
			if err != nil {
				t.Fatal(err)
			}
			if starts := name != "Minecraft Launcher"; chosen.StartsGame != starts {
				t.Errorf("starts the game: %t, want %t", chosen.StartsGame, starts)
			}
			if err := launchers.Start(chosen, launcher.Game{Name: "Fabric 1.21.1"}); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(mark); string(got) != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestWindowsOnlyOpensLaunchers(t *testing.T) {
	launchers := Launchers{desktop: newTestDesktop(t, "windows", nil)}
	if launchers.named("/games/Legacy Launcher.exe").StartsGame {
		t.Error("what opens a launcher there takes no arguments")
	}
}

func TestLegacyLauncherOnlyStartsWhatItLists(t *testing.T) {
	fabric := launcher.Game{Name: "Fabric 1.21.1", Minecraft: "1.21.1", Kind: "modified"}
	for name, test := range map[string]struct {
		// settings are the lines of its file, without the folder of the game.
		settings string
		game     launcher.Game
		folder   string
		want     bool
	}{
		"usual":                      {settings: "minecraft.versions.modified=true", game: fabric, want: true},
		"no choice about versions":   {settings: "locale=en_US", game: fabric, want: true},
		"another folder":             {settings: "locale=en_US", game: fabric, folder: "other"},
		"hides the kind":             {settings: "minecraft.versions.modified=false", game: fabric},
		"hides another kind":         {settings: "minecraft.versions.snapshot=false", game: fabric, want: true},
		"kind that the file lacks":   {settings: "locale=en_US", game: launcher.Game{Name: "mine", Minecraft: "1.21.1"}},
		"hides the old ones":         {settings: "minecraft.versions.sub.old_release=false", game: launcher.Game{Name: "1.7.10", Minecraft: "1.7.10", Kind: "release"}},
		"hides the old ones, is new": {settings: "minecraft.versions.sub.old_release=false", game: fabric, want: true},
		"never opened":               {game: fabric},
	} {
		t.Run(name, func(t *testing.T) {
			desktop := newTestDesktop(t, "linux", nil)
			game := filepath.Join(desktop.home(), "game")
			for _, folder := range []string{game, filepath.Join(desktop.home(), "other")} {
				if err := os.MkdirAll(folder, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if test.settings != "" {
				content := strings.Join([]string{"minecraft.gamedir=" + game, test.settings, ""}, "\n")
				put(t, filepath.Join(desktop.home(), ".tlauncher", "legacy.properties"), content, 0o600)
			}
			minecraft := game
			if test.folder != "" {
				minecraft = filepath.Join(desktop.home(), test.folder)
			}
			chosen := launcher.Launcher{Product: legacyLauncher, Path: "/usr/bin/legacylauncher"}
			if got := (Launchers{desktop: desktop}).Shows(chosen, test.game, minecraft); got != test.want {
				t.Errorf("shows: %t, want %t", got, test.want)
			}
		})
	}
}

func TestLegacyLauncherOfFlatpakHasOnlyOneFolder(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	sandbox := filepath.Join(desktop.home(), ".var", "app", "ch.tlaun.TL")
	game := filepath.Join(sandbox, "data", "game")
	if err := os.MkdirAll(game, 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(sandbox, "config", "tl.properties"), "minecraft.gamedir=/somewhere/else\n", 0o600)
	launchers := Launchers{desktop: desktop}
	chosen := launcher.Launcher{Product: legacyLauncher, Path: "/menu/legacy.desktop", Flatpak: "ch.tlaun.TL"}
	fabric := launcher.Game{Name: "Fabric 1.21.1", Minecraft: "1.21.1", Kind: "modified"}
	if !launchers.Shows(chosen, fabric, game) || launchers.Shows(chosen, fabric, desktop.home()) {
		t.Error("the folder of the game is not the one of the sandbox")
	}
}

func TestAPortableLegacyLauncherIsNotAsked(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	put(t, filepath.Join(desktop.home(), ".tlauncher", "legacy.properties"), "minecraft.gamedir="+desktop.home()+"\n", 0o600)
	folder := t.TempDir()
	put(t, filepath.Join(folder, "tl.properties"), "", 0o600)
	chosen := launcher.Launcher{Product: legacyLauncher, Path: filepath.Join(folder, "LegacyLauncher.jar")}
	fabric := launcher.Game{Name: "Fabric 1.21.1", Minecraft: "1.21.1", Kind: "modified"}
	if (Launchers{desktop: desktop}).Shows(chosen, fabric, desktop.home()) {
		t.Error("it has settings of its own")
	}
}

func TestEachCopyOnlyKnowsItsProfiles(t *testing.T) {
	const usual, sandboxed = "/home/steve/.local/share/PrismLauncher/instances/one/minecraft",
		"/home/steve/.var/app/org.prismlauncher.PrismLauncher/data/PrismLauncher/instances/one/minecraft"
	installed := launcher.Launcher{Product: "Prism Launcher", Path: "/usr/bin/prismlauncher"}
	flatpak := launcher.Launcher{Product: "Prism Launcher", Path: "/menu/prism.desktop", Flatpak: "org.prismlauncher.PrismLauncher"}
	for minecraft, isSandboxed := range map[string]bool{usual: false, sandboxed: true} {
		if got := (Launchers{}).Shows(installed, launcher.Game{Name: "one"}, minecraft); got == isSandboxed {
			t.Errorf("installed, %s: %t", minecraft, got)
		}
		if got := (Launchers{}).Shows(flatpak, launcher.Game{Name: "one"}, minecraft); got != isSandboxed {
			t.Errorf("Flatpak, %s: %t", minecraft, got)
		}
	}
}
