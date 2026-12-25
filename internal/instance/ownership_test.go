package instance_test

import (
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

func TestKnownFilesHaveAnOwner(t *testing.T) {
	expected := map[instance.Ownership][]string{
		instance.Own:       {"options.txt", "servers.dat", "xaero", "journeymap", "kubejs"},
		instance.Common:    {"screenshots", "schematics", ".bobby"},
		instance.Undecided: {"new_mod_folder", "notes.txt"},
		instance.Untouched: {
			"assets", "versions", "mods", "saves", "launcher_accounts.json", "launcher_profiles.json",
			"TLauncher.exe", "tlauncher_profiles.json", "hs_err_pid42.log", "servers.dat_old",
			"options.txt.previous", ".mixin.out", "essential", "XaeroWaypoints_BACKUP240807",
		},
	}
	var none instance.Ownerships
	for want, paths := range expected {
		for _, path := range paths {
			if got := none.Of(path); got != want {
				t.Errorf("%s is %v, want %v", path, got, want)
			}
		}
	}
}

func TestTheUserCorrectsTheOwner(t *testing.T) {
	home := storage.Home(t.TempDir() + "/elo")
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	for path, isOwn := range map[string]bool{"options.txt": false, "new_mod_folder": true, "xaero": false, "assets": true} {
		if err := settings.ChoosePath(home, path, isOwn); err != nil {
			t.Fatal(err)
		}
	}
	if err := settings.ChoosePath(home, "xaero", true); err != nil {
		t.Fatal(err)
	}
	chosen, err := settings.Load(home)
	if err != nil {
		t.Fatal(err)
	}
	ownerships := instance.OwnershipsIn(chosen)
	own := ownerships.OwnPaths()
	for path, want := range map[string]bool{"options.txt": false, "new_mod_folder": true, "xaero": true, "assets": false, "servers.dat": true} {
		if slices.Contains(own, path) != want {
			t.Errorf("%s in %v, want %v", path, own, want)
		}
	}
	if got := ownerships.Of("options.txt"); got != instance.Common {
		t.Errorf("options.txt is %v, want Common", got)
	}
}
