package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

func (u *user) requireFile(name, file string, exists bool) {
	u.Helper()
	_, err := os.Stat(u.path(name, file))
	if (err == nil) != exists {
		u.Errorf("%s in %s: %v, want it there: %v", file, name, err, exists)
	}
}

const (
	modTab = iota
	resourcePackTab
	shaderTab
	modpackTab
)

func TestInstancePageShowsItsParts(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.requireSees("pack", "1.21.1 · fabric", "Inactive", "Addons (0)", "Nothing here yet.", "+ Add addons")
	u.press("esc")
	u.requirePage("Instances")
	u.requireHides("Addons (0)")
}

func TestInstallWithDependenciesAndRemoveThem(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.requireSees("Install in", "pack", "SODIUM", "1.2M")
	u.write("sodium")
	u.press("enter")
	u.requireSees("1 result", "All about sodium", "↓ Install")
	u.press("enter", "enter")
	u.requireSees("Install in pack?", "SODIUM 1.0 · download", "API 1.0 · download")
	u.press("enter")
	u.requireSees("SODIUM is installed in pack.")
	u.requireFile("pack", "mods/sodium.jar", true)
	u.requireFile("pack", "mods/api.jar", true)

	u.use(seeButton)
	u.requirePage("Instances › pack")
	u.requireSees("Addons (2)", "SODIUM", "You installed it.", "Needs", "API")
	u.press("delete")
	u.requireSees("Nothing else needs these", "API", "Only this one", "▸ Cancel ◂")
	u.use(acceptButton)
	u.requireFile("pack", "mods/sodium.jar", false)
	u.requireFile("pack", "mods/api.jar", false)
	u.requireSees("Addons (0)", "Removed together: API")
}

func TestInstalledAddonIsNotInstalledAgain(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.write("sodium")
	u.press("enter", "enter", "enter", "enter")
	u.requireSees("SODIUM is installed in pack.", "✓ Already installed", "See in the instance")
	if u.offers(installButton) {
		t.Error("offers to install it again")
	}
}

func TestShaderAsksForItsMod(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.choose(kindTab, shaderTab)
	u.requireSees("BLISS")
	u.use(installButton)
	u.requireSees("Shader mod", "Iris")
	u.use(acceptButton)
	u.requireSees("Install in pack?")
	u.press("enter")
	u.requireFile("pack", "shaderpacks/bliss.zip", true)
	u.requireSees("✓ Already installed")
}

func TestModInVanillaIsExplainedButAllowed(t *testing.T) {
	u := newUserWith(t)
	if err := u.core.Library.Create("plain", "1.21.1", instance.Vanilla); err != nil {
		t.Fatal(err)
	}
	u.do(u.app.Init())
	u.openSearch()
	u.write("sodium")
	u.press("enter", "enter", "enter")
	u.requireSees("Install in plain?", "▲", "vanilla")
	u.press("enter")
	u.requireFile("plain", "mods/sodium.jar", true)
}

func TestSearchFieldTakesTheShortcuts(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("3")
	u.write("quit-x?1")
	if u.left {
		t.Fatal("typing left Elo")
	}
	u.requireSees("quit-x?1")
	u.requireHides("s sorts")
	u.press("esc")
	u.requirePage("")
}

func TestResultsLoadWhileScrolling(t *testing.T) {
	u := newUserWith(t)
	for i := range 45 {
		u.shop.publish(addon.ResourcePack, fmt.Sprintf("textures%02d", i), fmt.Sprintf("textures%02d.zip", i))
	}
	u.press("3")
	u.choose(kindTab, resourcePackTab)
	u.choose(resultRow, 0)
	u.requireSees("45 results", "To install it, choose an instance")
	requireShows := func(want int) {
		t.Helper()
		if got := len(u.app.search.results); got != want {
			t.Errorf("has %d results, want %d", got, want)
		}
	}
	requireShows(20)
	u.press("pgdown", "pgdown")
	requireShows(40)
	u.press("pgdown", "pgdown")
	requireShows(45)
	if last := u.shop.searches[len(u.shop.searches)-1]; last.Offset != 40 {
		t.Errorf("last search is %+v", last)
	}
}

func TestImportModpackFromTheSearch(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar", "b.jar")
	u.use(packButton)
	u.requirePage("Addons")
	u.requireSees("ADVENTURE", "+ Create instance")
	u.use(fromPackButton)
	u.press("enter", "enter")
	u.requireSees("Adventure (2.0)", "Minecraft 1.20.1 (forge)", "Files to download: 2")
	u.press("enter")
	u.requireSees("Modpack installed into instance:", "If your launcher does not have Forge,")
	u.requireFile("adventure", "mods/a.jar", true)
	u.requireNoLeftovers()
}

func TestModpackBringsWhatAnInstanceLacks(t *testing.T) {
	u := newUserWith(t)
	if err := u.core.Library.Create("mine", "1.20.1", "forge"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.path("mine", "mods/a.jar"), []byte("another version"), 0o644); err != nil {
		t.Fatal(err)
	}
	u.shop.publishPack(t, "a.jar", "b.jar")
	u.press("3")
	u.choose(kindTab, modpackTab)
	u.change(targetField, 0, "mine")
	u.use(addModpackButton)
	u.requireReads("Files to download: 1", "You already have these, and they stay as they are: a")
	u.press("enter")
	u.requireSees("Modpack installed into instance:")
	u.requireFile("mine", "mods/b.jar", true)
	if content, err := os.ReadFile(u.path("mine", "mods/a.jar")); err != nil || string(content) != "another version" {
		t.Errorf("the addon of the user is %q, %v", content, err)
	}
}

func (u *user) askToImportThePack() {
	u.Helper()
	u.press("3")
	u.choose(kindTab, modpackTab)
	u.use(fromPackButton)
	u.press("enter", "enter")
	u.requireSees("Files to download: 1")
}

func TestRefusedModpackLeavesNothing(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar")
	u.askToImportThePack()
	u.press("esc")
	u.requireNoLeftovers()
	u.requireFile("adventure", "", false)
}

func (u *user) requireNoLeftovers() {
	u.Helper()
	left, err := filepath.Glob(filepath.Join(u.core.Home.InstancesDirectory(), ".elo-*"))
	if err != nil || len(left) > 0 {
		u.Errorf("left behind: %q, %v", left, err)
	}
}

func TestImportModpackFile(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar")
	path := filepath.Join(t.TempDir(), "adventure.mrpack")
	if err := os.WriteFile(path, []byte(u.shop.contents["adventure.mrpack"]), 0o644); err != nil {
		t.Fatal(err)
	}
	u.use(importButton)
	u.write("mine")
	u.press("tab")
	u.paste("'" + path + "'")
	u.press("enter", "enter")
	u.requireSees("Install this modpack in instance 'mine'?")
	u.press("enter")
	u.requireFile("mine", "mods/a.jar", true)
}

func TestDownloadCanBeCancelled(t *testing.T) {
	cancels := map[string]func(*user){"key": func(u *user) { u.press("esc") }, "mouse": func(u *user) { u.clickOn("Cancel") }}
	for name, cancel := range cancels {
		t.Run(name, func(t *testing.T) {
			u := newUserWith(t, "pack")
			u.openSearch()
			u.useAt(resultRow, 1)
			u.use(installButton)
			u.requireSees("Install in pack?")
			u.shop.isSlow = true
			u.whileWorking = func() {
				u.requireSees("Downloading", "0/2", "0%", "✕ Cancel")
				cancel(u)
			}
			u.press("enter")
			u.requireSees("Cancelled", "Nothing was changed.")
			u.requireFile("pack", "mods/sodium.jar", false)
			if left, _ := filepath.Glob(u.path("pack", ".elo-*")); len(left) > 0 {
				t.Errorf("left behind: %q", left)
			}
		})
	}
}

func TestManageAFileAddedByHand(t *testing.T) {
	u := newUserWith(t, "pack")
	if err := os.WriteFile(u.path("pack", "mods/mine.jar"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	u.openInstance()
	u.requireSees("mine.jar", "by hand", "You put this file here.")
	u.use(adoptButton)
	u.requireSees("Let Elo take care of this file?")
	u.press("enter")
	u.requireSees("installed", "You installed it.")
}

func TestChangeVersionFromTheInstance(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.useMore("Change game version")
	u.requireSees("New Minecraft version")
	u.write("9")
	u.press("tab", "tab", "enter")
	u.requireSees("1.21.1 → 1.21.19")
	u.press("enter")
	if found, err := u.core.Library.Find("pack"); err != nil || found.MinecraftVersion != "1.21.19" {
		t.Errorf("instance is %+v, %v", found, err)
	}
	u.requireSees("1.21.19")
}

func TestPageOfARemovedInstanceCloses(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.useMore("Delete instance")
	u.press("left", "enter")
	u.requirePage("Instances")
	if instances, err := u.core.Library.List(); err != nil || len(instances) != 0 {
		t.Errorf("instances are %v, %v", instances, err)
	}
}

func TestSecondClickOpensTheInstance(t *testing.T) {
	u := newUserWith(t, "aaa", "bbb")
	u.press("2")
	u.choose(instanceTile, 1)
	u.requirePage("Instances")
	u.choose(instanceTile, 1)
	u.requirePage("Instances › bbb")
}

func TestSmallTerminalShowsAnAddonInAWindow(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "sodium")
	u.send(tea.WindowSizeMsg{Width: 60, Height: 20})
	u.openInstance()
	u.requireSees("Addons (2)")
	u.requireHides("Remove")
	u.useAt(addonRow, 1)
	u.requireSees("SODIUM", "installed", "Remove")
	u.use(removeButton)
	u.requireSees("Only this one")
}
