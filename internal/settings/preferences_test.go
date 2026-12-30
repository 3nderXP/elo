package settings_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

func TestPreferencesKeepTheOtherSettings(t *testing.T) {
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	defaults := settings.Preferences{Animated: true, Icons: true, HotbarNames: true}
	if got := settings.PreferencesIn(home); got != defaults {
		t.Errorf("without a file: %+v", got)
	}
	if err := settings.SetPreferences(home, defaults); err == nil {
		t.Error("saved before the setup")
	}
	minecraft, err := settings.Initialize(home, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got := settings.PreferencesIn(home); got != defaults {
		t.Errorf("never chosen: %+v", got)
	}
	want := settings.Preferences{Language: "pt-BR", Theme: "end", TitleBar: true, ClosesAfterPlay: true, TestVersions: true, InstanceOrder: "used", AddonOrder: "size-reversed", SearchOrder: "downloads"}
	if err := settings.SetPreferences(home, want); err != nil {
		t.Fatal(err)
	}
	if got := settings.PreferencesIn(home); got != want {
		t.Errorf("saved %+v, want %+v", got, want)
	}
	current, err := settings.Load(home)
	if err != nil {
		t.Fatal(err)
	}
	if directory, err := current.MinecraftDirectory(); err != nil || directory != minecraft {
		t.Errorf("the directory is %q, %v", directory, err)
	}
	content, err := os.ReadFile(home.ConfigFile())
	if err != nil || !strings.Contains(string(content), "ANIMATIONS") {
		t.Errorf("config is %q, %v", content, err)
	}
}
