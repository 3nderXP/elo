package modpack_test

import (
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modpack"
)

func (w world) turnOff(names ...string) {
	w.t.Helper()
	var files []addon.File
	for _, name := range names {
		files = append(files, addon.File{Type: addon.Mod, Name: name})
	}
	planned, err := w.addons.PlanTurningOff(adventure, files...)
	if err == nil {
		err = planned.Apply(w.t.Context(), ignoreProgress)
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func TestAddonThatTheUserTurnedOffStaysOff(t *testing.T) {
	w := newUpdatableWorld(t)
	w.turnOff("sodium-1.jar", "api.jar", "old.jar")
	planned := w.planUpdate(secondVersion(t), false)
	requireChanges(t, planned,
		"replaced mods/sodium-2.jar.disabled", "added mods/new.jar", "removed mods/old.jar.disabled",
		"removed config/gone.txt", "replaced config/sound.txt", "replaced config/video.txt", "added kubejs/main.js")
	w.apply(planned)
	w.requireContent("mods/sodium-2.jar.disabled", "sodium 2")
	w.requireContent("mods/api.jar.disabled", "api")
	w.requireAbsent("mods/sodium-1.jar.disabled")
	w.requireAbsent("mods/old.jar.disabled")
	requireChanges(t, w.planUpdate(secondVersion(t), false))
	w.undo()
	w.requireContent("mods/sodium-1.jar.disabled", "sodium 1")
	w.requireContent("mods/old.jar.disabled", "old")
}

func TestModpackBringsBackWhatWaitedForItsVersion(t *testing.T) {
	files := host{trusted + "/project/map": "map", trusted + "/project/lib": "lib"}
	both := []packedFile{project("map", "map.jar", "map"), project("lib", "lib.jar", "lib")}
	w := newWorldWith(t, files, provider{})
	w.importVersion(both)
	migration, err := w.addons.PlanMigration(t.Context(), adventure, "1.20.1")
	if err == nil {
		err = migration.Apply(t.Context(), false, ignoreProgress)
	}
	if err != nil {
		t.Fatal(err)
	}
	w.requireContent("mods/map.jar.disabled", "map")
	planned := w.planUpdate(nextVersion(t, both), false)
	if planned.Count(modpack.TurnedOn) != 2 {
		t.Errorf("changes are %+v", planned.Changes)
	}
	w.apply(planned)
	w.requireContent("mods/map.jar", "map")
	w.requireContent("mods/lib.jar", "lib")
	w.undo()
	w.requireContent("mods/map.jar.disabled", "map")
}
