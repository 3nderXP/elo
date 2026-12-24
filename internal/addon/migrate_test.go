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

func (w *world) migrate(removeIncompatible bool) (backup string) {
	w.t.Helper()
	backup, err := w.planMigration().Apply(w.t.Context(), removeIncompatible, ignoreProgress)
	if err != nil {
		w.t.Fatal(err)
	}
	return backup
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

func TestMigrationReplacesTheAddonsAndKeepsABackup(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	w.requireFates("API update", "SODIUM update")
	backup := w.migrate(false)

	w.requireVersion(newVersion)
	w.requireStates("SODIUM managed", "API managed")
	requireFile(t, w.path("mods/sodium-new.jar"), "sodium-new.jar")
	w.requireAbsent("mods/sodium.jar")
	w.requireNoStaging()

	if filepath.Dir(backup) != w.path(".elo-migrations") {
		t.Errorf("backup is in %s", backup)
	}
	requireFile(t, filepath.Join(backup, "files", "mod", "sodium.jar"), "sodium.jar")
	requireFile(t, filepath.Join(backup, "files", "mod", "api.jar"), "api.jar")
	requireFile(t, filepath.Join(backup, "target-version"), newVersion+"\n")
	requireFile(t, filepath.Join(backup, "instance.conf"), "MINECRAFT_VERSION="+oldVersion)
	requireFile(t, filepath.Join(backup, "addons.conf"), "modrinth:sodium_version_id=sodium-"+oldVersion)

	removal, err := w.manager.PlanRemoval(pack, "", "api")
	if err != nil || len(removal.Dependents) != 1 {
		t.Errorf("dependents are %v, %v", removal.Dependents, err)
	}
}

func (w *world) requireNoStaging() {
	w.t.Helper()
	if left, _ := filepath.Glob(w.path(".elo-migration-stage-*")); len(left) > 0 {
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
	backup := w.migrate(true)
	w.requireStates("ANY managed", "CHANGED modified", "external.jar external")
	requireFile(t, filepath.Join(backup, "files", "mod", "old.jar"), "old.jar")
}

func TestMigrationKeepsIncompatibleAddonsByDefault(t *testing.T) {
	w := newWorld(t)
	w.catalog.publishFor(oldVersion, addon.Mod, "old", "old.jar")
	w.install("old")
	w.migrate(false)
	w.requireStates("OLD managed")
	w.requireVersion(newVersion)
}

func TestFailedDownloadChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	w.catalog.corrupt = "sodium-new.jar"
	backup, err := w.planMigration().Apply(t.Context(), false, ignoreProgress)
	if err == nil || backup != "" {
		t.Errorf("backup %q, error %v", backup, err)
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
		if _, err := w.planMigration().Apply(t.Context(), false, ignoreProgress); err == nil {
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
	_, err := planned.Apply(t.Context(), false, ignoreProgress)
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
	w.requireAbsent(".elo-migrations")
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
	_, err := planned.Apply(t.Context(), true, ignoreProgress)
	requireError[addon.ChangedError](t, err)
	requireFile(t, w.path("mods/old.jar"), "changed by the user")
}

func TestInterruptedMigrationCanBeRepeated(t *testing.T) {
	w := newWorld(t)
	w.catalog.publishFor(oldVersion, addon.Mod, "api", "api.jar")
	w.install("api")
	w.catalog.publishFor(newVersion, addon.Mod, "api", "api.jar")
	w.catalog.changeContent("api-"+newVersion, "new content")
	w.write("mods/api.jar", "new content")
	w.requireFates("API update")
	w.migrate(false)
	w.requireStates("API managed")
	requireFile(t, w.path("mods/api.jar"), "new content")
}

func TestCancelledMigrationChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.publishBoth()
	w.install("sodium")
	planned := w.planMigration()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := planned.Apply(ctx, false, ignoreProgress); !errors.Is(err, context.Canceled) {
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
