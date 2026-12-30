package addon_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/platform"
)

const (
	oldVersion = "1.21.1"
	newVersion = "1.21.2"
)

func (w *world) planMigration() addon.Migration {
	w.t.Helper()
	planned, err := w.manager.PlanMigration(w.t.Context(), pack, newVersion)
	if err != nil {
		w.t.Fatal(err)
	}
	return planned
}

func (w *world) migrate(removeIncompatible bool) {
	w.t.Helper()
	if err := w.planMigration().Apply(w.t.Context(), removeIncompatible, ignoreProgress); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) undo() {
	w.t.Helper()
	planned, err := w.manager.PlanUndo(pack)
	if err == nil {
		err = planned.Apply()
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

// requireFates compares "name fate" of every addon.
func (w *world) requireFates(want ...string) {
	w.t.Helper()
	var fates []string
	for _, change := range w.planMigration().Changes {
		fates = append(fates, change.Current.Name+" "+string(change.Fate))
	}
	slices.Sort(fates)
	if !slices.Equal(fates, want) {
		w.t.Errorf("fates are %q, want %q", fates, want)
	}
}

func (w *world) requireVersion(want instance.MinecraftVersion) {
	w.t.Helper()
	found, err := instance.NewLibrary(w.home, time.Now).Find(pack)
	if err != nil || found.MinecraftVersion != want {
		w.t.Errorf("version is %q, %v; want %q", found.MinecraftVersion, err, want)
	}
}

func requireFile(t *testing.T, path, want string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(content), want) {
		t.Errorf("%s has %q, %v; want %q", path, content, err, want)
	}
}

func (w *world) requireAbsent(file string) {
	w.t.Helper()
	if _, err := os.Lstat(w.path(file)); !errors.Is(err, os.ErrNotExist) {
		w.t.Errorf("%s should not exist: %v", file, err)
	}
}

// publishBoth adds sodium, which needs api, for the two versions.
func (w *world) publishBoth() {
	for version, suffix := range map[string]string{oldVersion: "", newVersion: "-new"} {
		w.catalog.publishFor(version, addon.Mod, "api", "api"+suffix+".jar")
		w.catalog.publishFor(version, addon.Mod, "sodium", "sodium"+suffix+".jar", project("api"))
	}
}

func TestMigrationReplacesTheAddonsAndCanBeUndone(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	w.requireFates("API update", "SODIUM update")
	w.migrate(false)

	w.requireVersion(newVersion)
	w.requireStates("SODIUM managed", "API managed")
	requireFile(t, w.path("mods/sodium-new.jar"), "sodium-new.jar")
	w.requireAbsent("mods/sodium.jar")
	w.requireNoStaging()

	removal, err := w.manager.PlanRemoval(pack, "", "api")
	if err != nil || len(removal.Dependents) != 1 {
		t.Errorf("dependents are %v, %v", removal.Dependents, err)
	}

	w.undo()
	w.requireUnchanged()
}

func (w *world) requireNoStaging() {
	w.t.Helper()
	if left, _ := filepath.Glob(w.path(".elo-download-*")); len(left) > 0 {
		w.t.Errorf("left behind: %q", left)
	}
}

func TestMigrationExplainsEveryAddon(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.catalog.publish(addon.Mod, "any", "any.jar")
	w.catalog.publishFor(oldVersion, addon.Mod, "old", "old.jar")
	w.catalog.publish(addon.Mod, "needs-old", "needs-old.jar", project("old"))
	w.catalog.publish(addon.Mod, "indirect", "indirect.jar", project("needs-old"))
	w.catalog.publishFor(oldVersion, addon.Mod, "taken", "taken.jar")
	w.catalog.publishFor(newVersion, addon.Mod, "taken", "taken-new.jar")
	for _, id := range []string{"sodium", "any", "indirect", "taken"} {
		w.install(id)
	}
	w.write("mods/mine.jar", "mine")
	w.adopt("mods/mine.jar")
	w.write("mods/taken-new.jar", "another file")
	w.write("mods/sodium.jar", "changed by the user")
	if err := os.Remove(w.path("mods/api.jar")); err != nil {
		t.Fatal(err)
	}
	w.requireFates("ANY keep", "API restore", "INDIRECT blocked", "NEEDS-OLD blocked", "OLD unavailable",
		"SODIUM modified", "TAKEN collision", "mine.jar unmanaged", "taken-new.jar external")
}

func TestMigrationRemovesOnlyWhatIsIncompatible(t *testing.T) {
	w := newWorld(t)
	w.catalog.publish(addon.Mod, "any", "any.jar")
	w.catalog.publishFor(oldVersion, addon.Mod, "old", "old.jar")
	w.catalog.publishFor(oldVersion, addon.Mod, "changed", "changed.jar")
	for _, id := range []string{"any", "old", "changed"} {
		w.install(id)
	}
	w.write("mods/changed.jar", "changed by the user")
	w.write("mods/external.jar", "external")
	w.migrate(true)
	w.requireStates("ANY managed", "CHANGED modified", "external.jar external")
	w.undo()
	requireFile(t, w.path("mods/old.jar"), "old.jar")
}

func TestMigrationTurnsOffIncompatibleAddonsByDefault(t *testing.T) {
	w := newWorld(t)
	w.catalog.publishFor(oldVersion, addon.Mod, "old", "old.jar")
	w.install("old")
	w.migrate(false)
	w.requireStates("OLD managed")
	w.requireFiles("old.jar.disabled")
	w.requireVersion(newVersion)
}

func TestFailedDownloadChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	w.catalog.corrupt = "sodium-new.jar"
	if err := w.planMigration().Apply(t.Context(), false, ignoreProgress); err == nil {
		t.Error("the corrupt file was accepted")
	}
	w.requireUnchanged()
}

func (w *world) requireUnchanged() {
	w.t.Helper()
	w.requireVersion(oldVersion)
	w.requireStates("SODIUM managed", "API managed")
	requireFile(w.t, w.path("mods/api.jar"), "api.jar")
	requireFile(w.t, w.path("mods/sodium.jar"), "sodium.jar")
	w.requireAbsent("mods/api-new.jar")
	w.requireAbsent("mods/sodium-new.jar")
	w.requireNoStaging()
}

// breakingFiles fails once, after some moves.
type breakingFiles struct {
	platform.Files
	movesLeft *int
}

func (f breakingFiles) Move(source, destination string) error {
	*f.movesLeft--
	if *f.movesLeft == -1 {
		return errors.New("the disk was removed")
	}
	return f.Files.Move(source, destination)
}

func TestFailureInTheMiddlePutsEverythingBack(t *testing.T) {
	for moves := range 4 {
		w := newWorld(t)
		w.publishBoth()
		w.install("sodium")
		w.manager = addon.NewManager(w.home, instance.NewLibrary(w.home, time.Now),
			addon.Providers{"modrinth": w.catalog}, breakingFiles{movesLeft: &moves}, time.Now)
		if err := w.planMigration().Apply(t.Context(), false, ignoreProgress); err == nil {
			t.Fatal("the migration should fail")
		}
		w.requireUnchanged()
	}
}

func TestMigrationAsksAgainWhenTheInstanceChanges(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	planned := w.planMigration()
	w.write("mods/sodium.jar", "changed by the user")
	err := planned.Apply(t.Context(), false, ignoreProgress)
	requireError[addon.ChangedError](t, err)
	requireFile(t, w.path("mods/sodium.jar"), "changed by the user")
	w.requireVersion(oldVersion)
}

func TestVersionCanChangeAlone(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	if err := w.manager.ChangeVersion(pack, newVersion); err != nil {
		t.Fatal(err)
	}
	w.requireVersion(newVersion)
	requireFile(t, w.path("mods/sodium.jar"), "sodium.jar")
	if points, err := w.manager.History(pack); err != nil || len(points) != 1 {
		t.Errorf("only the installation can be undone, not %v, %v", points, err)
	}
}

func TestDeletedProjectDoesNotBlockTheOthers(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	w.catalog.deleted = "sodium"
	w.requireFates("API update", "SODIUM unavailable")
}

func TestIdenticalFileOfAnotherAddonIsACollision(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("api")
	w.write("mods/api-new.jar", "api-new.jar")
	w.catalog.isOffline = true
	w.adopt("mods/api-new.jar")
	w.requireFates("API collision", "api-new.jar unmanaged")
}

func TestTwoAddonsNeverGetTheSameFile(t *testing.T) {
	w := newWorld(t)
	for _, id := range []string{"first", "second"} {
		w.catalog.publishFor(oldVersion, addon.Mod, id, id+".jar")
		w.catalog.publishFor(newVersion, addon.Mod, id, "same.jar")
		w.install(id)
	}
	w.requireFates("FIRST update", "SECOND collision")
}

func TestAddonChangedDuringTheQuestionIsNotRemoved(t *testing.T) {
	w := newWorld(t)
	w.catalog.publishFor(oldVersion, addon.Mod, "old", "old.jar")
	w.install("old")
	planned := w.planMigration()
	w.write("mods/old.jar", "changed by the user")
	err := planned.Apply(t.Context(), true, ignoreProgress)
	requireError[addon.ChangedError](t, err)
	requireFile(t, w.path("mods/old.jar"), "changed by the user")
}

func TestCancelledMigrationChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	planned := w.planMigration()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := planned.Apply(ctx, false, ignoreProgress); !errors.Is(err, context.Canceled) {
		t.Errorf("error is %v", err)
	}
	w.requireUnchanged()
}

func TestVersionMustLookLikeOne(t *testing.T) {
	w := newWorld(t)
	for _, version := range []instance.MinecraftVersion{"", "1.21 beta", "1\t2"} {
		_, err := w.manager.PlanMigration(t.Context(), pack, version)
		requireError[instance.InvalidVersionError](t, err)
		requireError[instance.InvalidVersionError](t, w.manager.ChangeVersion(pack, version))
	}
}

func TestMigrationBringsWhatTheNewFilesNeed(t *testing.T) {
	w := newWorld(t)
	w.catalog.publishFor(oldVersion, addon.Mod, "menu", "menu.jar")
	w.catalog.publishFor(newVersion, addon.Mod, "menu", "menu-new.jar", project("text"))
	w.catalog.publish(addon.Mod, "text", "text.jar", project("words"))
	w.catalog.publish(addon.Mod, "words", "words.jar", project("text"))
	w.install("menu")
	w.requireFates("MENU update", "TEXT add", "WORDS add")
	w.migrate(false)
	w.requireStates("MENU managed", "TEXT managed", "WORDS managed")
	if removal, err := w.manager.PlanRemoval(pack, "", "menu"); err != nil || len(removal.Unused) != 2 {
		t.Errorf("unused are %v, %v", removal.Unused, err)
	}
	w.undo()
	w.requireStates("MENU managed")
	w.requireAbsent("mods/text.jar")
}

func TestMigrationBringsNothingForABlockedAddon(t *testing.T) {
	w := newWorld(t)
	w.catalog.publishFor(oldVersion, addon.Mod, "menu", "menu.jar")
	w.catalog.publishFor(newVersion, addon.Mod, "menu", "menu-new.jar", project("text"), project("old"))
	w.catalog.publish(addon.Mod, "text", "text.jar")
	w.catalog.publishFor(oldVersion, addon.Mod, "old", "old.jar")
	w.install("menu")
	w.requireFates("MENU blocked")
}

func TestMigrationUsesWhatTheUserCopied(t *testing.T) {
	w := newWorld(t)
	w.release("menu", "1", "")
	w.catalog.supports["menu@1"] = oldVersion
	w.install("menu")
	w.release("text", "2", "")
	w.release("menu", "2", "", project("text"))
	w.write("mods/copied.jar", jar(t, "text", "1", ""))
	w.requireFates("MENU update", "copied.jar external")
	if err := os.Rename(w.path("mods/copied.jar"), w.path("mods/text-2.jar")); err != nil {
		t.Fatal(err)
	}
	w.write("mods/text-2.jar", w.catalog.contents["text-2.jar"])
	w.requireFates("MENU update", "text-2.jar external")
	w.migrate(false)
}
