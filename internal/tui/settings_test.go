package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
)

func (u *user) openSettings() {
	u.Helper()
	u.press("down", "down", "enter")
	u.requireSees("Appearance", "Theme", "Language")
}

func (u *user) openAbout() {
	u.Helper()
	u.openSettings()
	u.clickOn("? About")
}

func TestPreferencesApplyAtOnceAndAreSaved(t *testing.T) {
	u := newUserWith(t, "first")
	u.openSettings()
	u.press("right")
	u.requireSees("◂ Nether ▸")
	u.press("down", "down", "enter")
	want := settings.Preferences{Theme: "nether", Animated: true}
	if saved := settings.PreferencesIn(u.core.Home); saved != want || u.app.preferences != want {
		t.Errorf("saved %+v, uses %+v", saved, u.app.preferences)
	}
	if u.app.look.theme.Name != "Nether" {
		t.Errorf("the theme is %q", u.app.look.theme.Name)
	}
}

func TestShortcutTriesEveryTheme(t *testing.T) {
	u := newUserWith(t)
	themes := theme.All()
	for _, want := range append(themes[1:], themes[0]) {
		u.press("t")
		if got := u.app.look.theme.Name; got != want.Name {
			t.Errorf("the theme is %q, want %q", got, want.Name)
		}
	}
}

func TestThemesAreSeenBeforeOneIsChosen(t *testing.T) {
	u := newUserWith(t, "first")
	u.openSettings()
	u.press("enter")
	u.requireSees("Cherry Grove", "Undergarden")
	if screen := u.screen(); strings.Contains(screen, "Appearance") {
		t.Errorf("a window hides the landscape:\n%s", screen)
	}
	u.press("down", "down", "down")
	if got := u.app.look.theme.Name; got != theme.CherryGrove.Name {
		t.Errorf("shows %q", got)
	}
	u.press("esc")
	u.requireSees("Appearance", "◂ Overworld ▸")
	if saved := settings.PreferencesIn(u.core.Home).Theme; saved != "" {
		t.Errorf("a cancelled choice saved %q", saved)
	}
	u.press("enter", "down", "enter")
	u.requireSees("Appearance", "◂ Nether ▸")
	if saved := settings.PreferencesIn(u.core.Home).Theme; saved != "nether" {
		t.Errorf("saved %q", saved)
	}
}

func TestLanguageChangesInTheOpenWindows(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "esc")
	u.openInstance()
	u.press("-", "-")
	u.openSettings()
	u.press("down", "enter")
	u.requireSees("Same as system", "English", "Português (Brasil)")
	u.press("down", "down", "enter")
	u.requireSees("Configurações", "Aparência", "◂ Português (Brasil) ▸")
	u.press("esc")
	u.do(u.app.openInstance("first"))
	u.requireSees("Ações", "Adicionar addons")
	if saved := settings.PreferencesIn(u.core.Home).Language; saved != string(i18n.BrazilianPortuguese) {
		t.Errorf("saved %q", saved)
	}
}

func TestQuickChangesSaveTheLastOne(t *testing.T) {
	u := newUserWith(t)
	older := u.app.run.savePreferences(settings.Preferences{Theme: "nether"})
	newer := u.app.run.savePreferences(settings.Preferences{Theme: "end"})
	u.do(newer)
	u.do(older)
	if saved := settings.PreferencesIn(u.core.Home).Theme; saved != "end" {
		t.Errorf("saved %q", saved)
	}
}

func TestMinecraftDirectoryChangesOnlyWithoutLinks(t *testing.T) {
	u := newUserWith(t, "first")
	another, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	change := func() {
		u.clickOn("▤ Change folder")
		for range len(u.minecraft) + 10 {
			u.send(tea.KeyPressMsg{Code: tea.KeyBackspace})
		}
		u.send(tea.PasteMsg{Content: another})
		u.press("enter", "enter")
	}
	u.press("enter", "a", "enter", "esc")
	u.openSettings()
	u.clickOn("▤ Minecraft")
	change()
	u.requireSees("Deactivate the instance first")
	u.press("esc")
	u.clickOn("↺ Restore my files")
	u.press("enter")
	change()
	u.requireSees("Elo now uses")
	current, err := settings.Load(u.core.Home)
	if err != nil {
		t.Fatal(err)
	}
	if used, err := current.MinecraftDirectory(); err != nil || used != another {
		t.Errorf("uses %q, %v", used, err)
	}
	if _, err := os.Lstat(filepath.Join(u.minecraft, "mods")); err == nil {
		t.Error("a link stayed in the old directory")
	}
}

func TestMenuShowsTheActiveInstance(t *testing.T) {
	u := newUserWithIcons(t)
	u.send(tea.WindowSizeMsg{Width: 160, Height: 50})
	u.press("enter", "a", "enter", "esc")
	u.requireSees("● Active", "1.21.1 · fabric")
	u.clickOn("1.21.1 · fabric")
	u.requireSees("Actions")
}

func TestActiveInstanceGrowsFromItsCard(t *testing.T) {
	u := newUserWithIcons(t)
	u.send(tea.WindowSizeMsg{Width: 160, Height: 50})
	u.press("enter", "a", "enter", "esc")
	u.app.desktop.Animate(true)
	_, menu := u.app.drawHome()
	card := u.placeOf("1.21.1 · fabric")
	u.app.openInstance("pack")
	window := u.app.desktop.Draw(u.app.look.palette(), true)[0].Area
	if !card.In(window) || !window.In(menu) || window.Dy() > menu.Dy()/2 {
		t.Errorf("grows from %v, with the card at %v and the menu at %v", window, card, menu)
	}
}
