package tui

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
)

// install does what the user would do in the search.
func (u *user) install(name instance.Name, project string) {
	u.Helper()
	u.do(u.app.run.work.begin(u.app.run.install(addon.Order{Instance: name, Addon: project})))
	u.press("enter")
	u.requireFile(string(name), "mods/"+project+".jar", true)
}

// publishUpdate adds a newer version of a mod.
func (u *user) publishUpdate(project, file string, needed ...string) {
	u.shop.contents[file] = contentOf(file, needed...)
	u.shop.release(project, "2.0", file, needed...)
}

func TestUpdateWhatWasChosen(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "sodium")
	u.publishUpdate("sodium", "sodium-2.jar", "api", "extra")
	u.shop.publish(addon.Mod, "extra", "extra.jar")
	u.openInstance()
	u.useMore("Update addons")
	u.requireSees("[✓] SODIUM", "changes others", "1.0 → 2.0", "SODIUM also changes: EXTRA 1.0", "Update 1")

	u.press("space")
	u.requireSees("[ ] SODIUM")
	u.requireHides("Update 1")
	u.clickOn("[ ] SODIUM")
	u.use(detailsButton)
	u.requireSees("Everything about 2.0")
	u.press("enter")
	u.requireSees("[✓] SODIUM", "What is new")

	u.use(acceptButton)
	u.requireSees("SODIUM 1.0 → 2.0", "EXTRA 1.0 · download")
	u.press("esc")
	u.requireSees("[✓] SODIUM")
	u.use(acceptButton)
	u.press("enter")
	u.requireSees("Addons updated: 2")
	u.requireFile("pack", "mods/sodium.jar", false)
	u.requireFile("pack", "mods/sodium-2.jar", true)

	u.useMore("Undo last change")
	u.requireSees("Undo the last change (updated SODIUM", "Worlds do not go back.")
	u.press("enter")
	u.requireSees("Undone: updated SODIUM")
	u.requireFile("pack", "mods/sodium.jar", true)
	u.requireFile("pack", "mods/sodium-2.jar", false)
	u.requireFile("pack", "mods/extra.jar", false)
}

func TestPinnedAddonIsNotOffered(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	u.publishUpdate("api", "api-2.jar")
	u.openInstance()
	u.use(pinButton)
	u.requireSees("API stays at 1.0.", "locked")
	u.useMore("Update addons")
	u.requireSees("Every addon is up to date.", "Version locked, so they stay: API")
	u.use(pinButton)
	u.useMore("Update addons")
	u.requireSees("[✓] API")
}

func TestRemoveOnlyTheAddon(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "sodium")
	u.openInstance()
	u.choose(addonRow, 1)
	u.press("delete")
	u.use(anotherButton)
	u.requireFile("pack", "mods/sodium.jar", false)
	u.requireFile("pack", "mods/api.jar", true)
}

func TestProblemsHaveAFix(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	u.openInstance()
	u.useMore("Check for problems")
	u.requireSees("No problems found.")
	if err := os.Remove(u.path("pack", "mods/api.jar")); err != nil {
		t.Fatal(err)
	}
	u.useMore("Check for problems")
	u.requireSees("Problems found: 1", "missing", "The file of API is gone.", "Install API again.", "Download API", "Remove API")
	u.requireHides("Turn off API")
	u.use(fixButton)
	u.press("enter")
	u.requireFile("pack", "mods/api.jar", true)
	u.requireSees("There are no more problems.")
}

func TestActivationWarnsAboutProblems(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	if err := os.Remove(u.path("pack", "mods/api.jar")); err != nil {
		t.Fatal(err)
	}
	u.press("2", "a")
	u.requireReads("'pack' has problems", "opening: 1.", "See problems")
	u.press("right", "enter")
	u.requireSees("The file of API is gone.")
	u.press("esc", "a", "enter")
	if u.active() != "pack" {
		t.Error("the warning kept the instance from being activated")
	}
}

func TestRecognizeFilesAddedByHand(t *testing.T) {
	u := newUserWith(t, "pack")
	u.addByHand("pack", "mods/api.jar")
	u.addByHand("pack", "mods/mine.jar")
	u.openInstance()
	u.useMore("Identify my files")
	u.requireSees("API", "Elo did not find out", "mine.jar")
	u.press("enter")
	u.requireSees("Files that Elo takes care of now: 1")
	u.useMore("Identify my files")
	u.requireSees("There are no files to identify.")
}

func TestModpackIsUpdated(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar", "b.jar")
	path := filepath.Join(t.TempDir(), "adventure.mrpack")
	writePack := func() {
		if err := os.WriteFile(path, []byte(u.shop.contents["adventure.mrpack"]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writePack()
	u.do(u.app.run.work.begin(u.app.run.importFile("adventure", path)))
	u.press("enter")
	u.addByHand("adventure", "mods/mine.jar")

	u.shop.packVersion = "3.0"
	u.shop.publishPack(t, "b.jar", "c.jar")
	writePack()
	u.openInstance()
	u.useMore("Update modpack")
	u.requireSees("Path of the .mrpack file")
	u.paste(path)
	u.press("enter", "enter")
	u.requireSees("Adventure: 2.0 → 3.0", "Added: 1", "c.jar", "Removed: 1", "a.jar")
	u.press("enter")
	for file, exists := range map[string]bool{"a.jar": false, "b.jar": true, "c.jar": true, "mine.jar": true} {
		u.requireFile("adventure", "mods/"+file, exists)
	}
}

func TestInterruptedChangeIsOfferedOnce(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	records, err := filepath.Glob(u.path("pack", ".elo-history/*/change.json"))
	if err != nil || len(records) != 1 {
		t.Fatalf("records are %q, %v", records, err)
	}
	content, err := os.ReadFile(records[0])
	if err == nil {
		err = os.WriteFile(records[0], bytes.Replace(content, []byte("true"), []byte("false"), 1), 0o644)
	}
	if err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.requireSees("A change in 'pack' stopped in the middle.", "installed API")
	u.press("esc")
	u.send(tea.FocusMsg{})
	u.requireHides("stopped in the middle")
	u.openInstance()
	u.useMore("Undo last change")
	u.press("enter")
	u.requireFile("pack", "mods/api.jar", false)
}

func TestChannelIsAPreference(t *testing.T) {
	u := newUserWith(t)
	u.openGroup(addonsGroup)
	u.requireSees("Addon versions", "Stable")
	u.change(optionRow, 0, "Beta")
	u.press("i")
	u.requireReads("still being tested")
	u.press("esc")
	u.requireSees("Beta  ")
	if channel := settings.PreferencesIn(u.core.Home).Channel; channel != string(addon.Beta) {
		t.Errorf("saved %q", channel)
	}
	if channel, err := u.core.Addons.PreferredChannel(); err != nil || channel != addon.Beta {
		t.Errorf("addons use %q, %v", channel, err)
	}
}
