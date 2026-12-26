//go:build unix

package platform

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/launcher"
)

func TestFindsTheGameOfEachLauncher(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	home, err := filepath.EvalSymlinks(desktop.home())
	if err != nil {
		t.Fatal(err)
	}
	prism := ".local/share/PrismLauncher/instances"
	sandbox := ".var/app"
	for _, folder := range []string{
		".minecraft", "mine/minecraft", prism + "/one/minecraft/mods", prism + "/two/.minecraft", prism + "/_LAUNCHER_TEMP",
		sandbox + "/com.mojang.Minecraft/.minecraft", sandbox + "/ch.tlaun.TL/data/game",
		sandbox + "/com.modrinth.ModrinthApp/data/ModrinthApp/profiles/Pack",
		".local/share/gdlauncher_carbon/data/instances/Carbon/instance",
		"Documents/curseforge/minecraft/Instances/Curse", "Games/MultiMC/instances/Portable/.minecraft",
	} {
		if err := os.MkdirAll(filepath.Join(home, folder), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(home, prism, "one", "instance.cfg"), "[General]\nname=My pack\n", 0o600)
	put(t, filepath.Join(home, prism, "instgroups.json"), "{}", 0o600)
	put(t, filepath.Join(home, ".tlauncher", "legacy.properties"), "a=b\nminecraft.gamedir="+home+"/mine/minecraft\n", 0o600)
	put(t, filepath.Join(home, ".tlauncher", "tlauncher-2.0.properties"), "minecraft.gamedir="+home+"/.minecraft\n", 0o600)
	put(t, filepath.Join(home, "Games", "MultiMC", "MultiMC"), "", 0o700)

	want := []launcher.Folder{
		{Path: ".minecraft"},
		{Path: "mine/minecraft", Product: "Legacy Launcher"},
		{Path: sandbox + "/ch.tlaun.TL/data/game", Product: "Legacy Launcher"},
		{Path: sandbox + "/com.mojang.Minecraft/.minecraft", Product: "Minecraft Launcher"},
		{Path: prism + "/one/minecraft", Product: "Prism Launcher", Profile: "My pack"},
		{Path: prism + "/two/.minecraft", Product: "Prism Launcher", Profile: "two"},
		{Path: sandbox + "/com.modrinth.ModrinthApp/data/ModrinthApp/profiles/Pack", Product: "Modrinth App", Profile: "Pack"},
		{Path: ".local/share/gdlauncher_carbon/data/instances/Carbon/instance", Product: "GDLauncher", Profile: "Carbon"},
		{Path: "Documents/curseforge/minecraft/Instances/Curse", Product: "CurseForge", Profile: "Curse"},
		{Path: "Games/MultiMC/instances/Portable/.minecraft", Product: "MultiMC", Profile: "Portable"},
	}
	for i := range want {
		want[i].Path = filepath.Join(home, want[i].Path)
	}
	if got := (Launchers{desktop: desktop}).Folders(); !slices.Equal(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestReadsPathsOfWindowsInPropertiesFiles(t *testing.T) {
	if got := escapedPath.Replace(`C\:\\Users\\Alex\\My\ Games`); got != `C:\Users\Alex\My Games` {
		t.Errorf("got %s", got)
	}
}
