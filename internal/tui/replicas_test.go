package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
)

func (u *user) fillMinecraft() {
	u.Helper()
	u.putInMinecraft("mods/a.jar", "mod")
	u.putInMinecraft("saves/world/level.dat", "world")
	u.putInMinecraft("strange/data", "unknown")
	u.putInMinecraft("logs/latest.log", "Loading Minecraft 1.20.4 with Quilt Loader 0.24.0")
}

func TestCopyOfMinecraftIsShownBeforeItIsMade(t *testing.T) {
	u := newUserWith(t)
	u.fillMinecraft()
	u.press("enter")
	u.clickOn("⧉ Copy my Minecraft")
	u.requireSees("1.20.4", "quilt", "Files that Elo does not know", "Leave out")
	u.write("mine")
	u.press("tab", "tab", "tab", "tab", "enter")
	u.requireSees("Create 'mine' with a copy of 8 B?", "saves  5 B  1 file", "Left out, because Elo does not know them: strange", "Your files stay where they are.")
	u.press("enter")
	u.requireSees("Instance 'mine' created.")

	made, err := u.core.Library.Find("mine")
	if err != nil || made.Target() != (instance.Target{Version: "1.20.4", Loader: "quilt"}) {
		t.Errorf("made %+v, %v", made, err)
	}
	if _, err := os.Stat(filepath.Join(u.minecraft, "saves", "world", "level.dat")); err != nil {
		t.Error(err)
	}
}

func TestCopyOfMinecraftNeedsTheFilesOfTheUser(t *testing.T) {
	u := newUserWith(t, "first")
	u.fillMinecraft()
	u.press("enter", "a", "enter")
	u.clickOn("⧉ Copy my Minecraft")
	u.requireSees("Deactivate 'first' first")
}

func TestDuplicateFromThePageOfTheInstance(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter")
	u.openInstance()
	u.clickOn("⧉ Duplicate")
	u.press("tab", "enter", "enter")
	u.requireSees("Instance 'first-2' created.")
	if _, err := u.core.Library.Find("first-2"); err != nil {
		t.Error(err)
	}
}

func TestToolsKeepTheirNamesInAUsualTerminal(t *testing.T) {
	for _, language := range []i18n.Language{i18n.English, i18n.BrazilianPortuguese} {
		u := newUserWith(t)
		u.do(u.app.translate(string(language)))
		u.send(tea.WindowSizeMsg{Width: 110, Height: 32})
		u.press("enter")
		text := i18n.MessagesIn(language)
		u.requireSees(text.Interface.Create, text.Replicas.FromMinecraft, text.Interface.FindModpack, text.Interface.Import)
	}
}
