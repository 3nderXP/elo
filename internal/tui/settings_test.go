package tui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
)

const (
	themeOption = iota
	languageOption
	animationOption
	iconOption
	namesOption
)

func TestPreferencesApplyAtOnceAndAreSaved(t *testing.T) {
	u := newUserWith(t, "first")
	u.openGroup(appearanceGroup)
	u.change(optionRow, themeOption, "Nether")
	u.useAt(optionRow, animationOption)
	want := settings.Preferences{Theme: "nether", Animated: true}
	if saved := settings.PreferencesIn(u.core.Home); saved != want || u.app.preferences != want {
		t.Errorf("saved %+v, uses %+v", saved, u.app.preferences)
	}
	if u.app.theme.Name != "Nether" {
		t.Errorf("the theme is %q", u.app.theme.Name)
	}
}

// A switch is off on the left and on on the right, as it looks.
func TestArrowsTurnASwitch(t *testing.T) {
	u := newUserWith(t, "first")
	u.openGroup(appearanceGroup)
	u.app.focusOn(spot{optionRow, namesOption})
	for _, key := range []string{"right", "left"} {
		u.press(key, key)
		if got, want := settings.PreferencesIn(u.core.Home).HotbarNames, key == "right"; got != want {
			t.Errorf("%s left the names %t", key, got)
		}
	}
	u.press("esc", "h")
	if !settings.PreferencesIn(u.core.Home).HotbarNames {
		t.Error("h did not show the names")
	}
}

func TestShortcutTriesEveryTheme(t *testing.T) {
	u := newUserWith(t)
	themes := theme.All()
	for _, want := range append(themes[1:], themes[0]) {
		u.press("t")
		if got := u.app.theme.Name; got != want.Name {
			t.Errorf("the theme is %q, want %q", got, want.Name)
		}
	}
}

// Going through the themes changes only the preview, and Elo changes with the choice.
func TestThemesAreSeenBeforeOneIsChosen(t *testing.T) {
	u := newUserWith(t, "first")
	u.openGroup(appearanceGroup)
	u.useAt(optionRow, themeOption)
	u.requireSees("Cherry Grove", "Undergarden")
	u.press("down", "down", "down")
	if previewed := u.app.previewed().Name; previewed != theme.CherryGrove.Name || u.app.theme.Name != theme.Overworld.Name {
		t.Errorf("previews %q, and uses %q", previewed, u.app.theme.Name)
	}
	u.press("esc")
	if saved := settings.PreferencesIn(u.core.Home).Theme; saved != "" || u.app.previewed().Name != theme.Overworld.Name {
		t.Errorf("a cancelled choice saved %q", saved)
	}
	u.press("enter", "down", "enter")
	if saved := settings.PreferencesIn(u.core.Home).Theme; saved != "nether" || u.app.theme.Name != "Nether" {
		t.Errorf("saved %q, uses %q", saved, u.app.theme.Name)
	}
}

func TestLanguageChangesInEveryPage(t *testing.T) {
	u := newUserWith(t, "first")
	u.openInstance()
	u.openGroup(appearanceGroup)
	u.useAt(optionRow, languageOption)
	u.requireSees("Same as system", "English", "Português (Brasil)")
	u.pick("Português (Brasil)")
	u.requireSees("Ajustes", "Aparência", "Português (Brasil)")
	u.press("2")
	u.requireSees("Suas instâncias", "Nova instância")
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
		u.use(folderButton)
		u.requireSees("▸ Usual folder of Minecraft")
		u.press("down", "enter")
		u.paste(another)
		u.press("enter", "enter")
	}
	u.press("2", "a", "enter")
	u.openGroup(minecraftGroup)
	change()
	u.requireReads("Deactivate the instance first")
	u.press("esc")
	u.use(giveBackButton)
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

func TestWindowGrowsFromTheHotbar(t *testing.T) {
	u := newUserWith(t, "first")
	u.app.desktop.Animate(true)
	from := u.app.slotArea(settingsSection)
	u.app.openSection(settingsSection)
	window := u.app.desktop.Draw(u.app.palette(), true)[0].Area
	if !window.Overlaps(from) || window.Dy() > u.app.windowArea().Dy()/2 {
		t.Errorf("grows from %v, with its place in the hotbar at %v", window, from)
	}
}

func TestEveryGroupOfTheSettingsHasItsTab(t *testing.T) {
	u := newUserWith(t, "first")
	_, tabs := u.app.settings.tabs()
	names := make([]string, len(tabs))
	for i, one := range tabs {
		names[i] = one.label
	}
	if want := []string{"Appearance", "Addons", "Files", "Minecraft", "System", "About"}; !slices.Equal(names, want) {
		t.Errorf("the tabs are %q, want %q", names, want)
	}
}
