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
	u.use(captureButton)
	u.requireSees("1.20.4", "quilt", "Files that Elo does not know", "Leave out")
	u.write("mine")
	u.press("tab", "tab", "tab", "tab", "enter")
	u.requireReads("Create 'mine' with a copy of 8 B?", "saves  5 B  1 file", "Left out, because Elo does not know them: strange", "Your files stay where they are.")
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
	u.press("2", "a", "enter")
	u.use(captureButton)
	u.requireSees("Deactivate 'first' first")
}

func TestDuplicateFromThePageOfTheInstance(t *testing.T) {
	u := newUserWith(t, "first")
	u.openInstance()
	u.useMore("Duplicate")
	u.press("tab", "enter", "enter")
	u.requireSees("Instance 'first-2' created.")
	if _, err := u.core.Library.Find("first-2"); err != nil {
		t.Error(err)
	}
}

func TestToolsKeepTheirNamesInAUsualTerminal(t *testing.T) {
	for _, language := range []i18n.Language{i18n.English, i18n.BrazilianPortuguese} {
		u := newUserWith(t, "pack")
		u.app.translate(string(language))
		u.send(tea.WindowSizeMsg{Width: 110, Height: 32})
		u.press("2")
		text := i18n.MessagesIn(language)
		u.requireSees(text.Interface.Create, text.Replicas.FromMinecraft, text.Interface.FindModpack, text.Interface.Import)
	}
}
