package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/settings"
)

func newBeginner(t *testing.T) *user {
	t.Helper()
	u := newUser(t)
	u.do(u.app.Init())
	u.requireSees("Setup guide · 1/4", "Language")
	return u
}

func TestEnterAcceptsEverySuggestion(t *testing.T) {
	u := newBeginner(t)
	u.press("enter")
	u.requireSees("2/4", "Theme", "Overworld")
	u.press("enter")
	u.requireSees("3/4", "Another program…", "▸ Choose later")
	u.press("enter")
	u.requireSees("4/4", "Where is your Minecraft?", "▸ Usual folder of Minecraft", shortPath(u.minecraft)[:20])
	u.press("enter")
	u.requireSees("Elo initialized", "No active instance")
	if !settings.HasPreferences(u.core.Home) {
		t.Error("the preferences were not saved")
	}
	u.press("enter")
	u.requireSees("An instance is a separate Minecraft")
}

func TestGuideFollowsTheChosenLanguage(t *testing.T) {
	u := newBeginner(t)
	u.press("down", "down")
	u.requireSees("Guia inicial · 1/4", "Idioma", "Avançar")
	u.press("enter", "down")
	if u.app.look.theme.Name != "Nether" {
		t.Errorf("the theme is %q", u.app.look.theme.Name)
	}
	if settings.HasPreferences(u.core.Home) {
		t.Error("something was saved before the end")
	}
	u.press("enter", "enter", "enter")
	want := settings.Preferences{Language: string(i18n.BrazilianPortuguese), Theme: "nether"}
	if saved := settings.PreferencesIn(u.core.Home); saved != want {
		t.Errorf("saved %+v", saved)
	}
}

func TestSuggestionsSkipTheQuestions(t *testing.T) {
	u := newBeginner(t)
	u.clickOn("Use suggestions")
	u.requireSees("Elo initialized")
}

func TestGuideKeepsWhatWasTypedAfterAMistake(t *testing.T) {
	u := newBeginner(t)
	u.press("enter", "enter", "enter", "down", "enter")
	u.requireSees("5/5", "Which folder is it?", "saves, resourcepacks")
	u.press("enter")
	u.requireSees("5/5", "Fill in the field")
	u.write("/missing")
	u.press("enter")
	u.requireSees("5/5", "Directory not found", "/missing")
	u.send(tea.FocusMsg{})
	u.requireSees("/missing")
	u.press("esc", "esc", "esc", "esc")
	u.requireSees("1/5")
	u.press("esc")
	if !u.left {
		t.Error("leaving the first setup did not leave Elo")
	}
}

func TestGuideAcceptsWhatAnotherTerminalDid(t *testing.T) {
	u := newBeginner(t)
	if _, err := settings.Initialize(u.core.Home, u.minecraft); err != nil {
		t.Fatal(err)
	}
	u.press("enter", "enter", "enter", "enter")
	u.requireSees("already initialized", "No active instance")
}

func TestGuideOpensAgain(t *testing.T) {
	u := newUserWith(t, "first")
	u.openAbout()
	u.clickOn("Setup guide")
	u.requireSees("1/4")
	u.press("enter", "down")
	if u.app.look.theme.Name != "Nether" {
		t.Fatalf("the theme is %q", u.app.look.theme.Name)
	}
	u.press("esc", "esc")
	if u.left || u.app.look.theme.Name != "Overworld" {
		t.Errorf("left: %t, the theme is %q", u.left, u.app.look.theme.Name)
	}
}

func TestOldUsersAreAskedOnlyAboutNewThings(t *testing.T) {
	u := newUserWith(t, "first")
	u.app = New(Options{
		Messages: i18n.MessagesIn(i18n.English), MessagesIn: messagesIn, Core: u.core, AsksPreferences: true,
	})
	u.send(tea.WindowSizeMsg{Width: 120, Height: 32})
	u.do(u.app.Init())
	u.requireSees("Setup guide · 1/2")
	u.press("enter", "enter")
	u.requireSees("Your choices were saved.")
	if strings.Contains(u.screen(), "Setup guide") {
		t.Error("the guide is still open")
	}
}

func TestGuideFitsInASmallTerminal(t *testing.T) {
	u := newBeginner(t)
	u.send(tea.WindowSizeMsg{Width: 60, Height: 18})
	for _, step := range []string{"1/4", "2/4", "3/4", "4/4"} {
		u.requireSees(step)
		if lines := strings.Count(u.screen(), "\n") + 1; lines != 18 {
			t.Errorf("%s has %d lines", step, lines)
		}
		u.press("enter")
	}
}

func TestGuideOffersTheFoldersOfTheChosenLauncher(t *testing.T) {
	u := newUser(t)
	profile := u.addProfile("My pack")
	u.computer.installed = []launcher.Launcher{legacy, prism}
	u.do(u.app.Init())
	u.press("enter", "enter")
	u.requireSees("Legacy Launcher", "Prism Launcher", "▸ Choose later")
	u.press("up", "up", "enter")
	u.requireSees("▸ Prism Launcher · My pack")
	u.press("enter")
	u.requireSees("Elo initialized")
	if status, err := u.core.Links.Status(); err != nil || status.Minecraft != profile {
		t.Errorf("got %q, %v", status.Minecraft, err)
	}
	if usual, isKnown := u.core.Launchers.Usual(); !isKnown || usual != prism {
		t.Errorf("got %v", usual)
	}
}

func TestGuideKeepsTheChosenFolder(t *testing.T) {
	u := newUser(t)
	another := realFolder(t)
	u.computer.folders = append(u.computer.folders, launcher.Folder{Path: another, Product: "Minecraft Launcher"})
	u.do(u.app.Init())
	u.press("enter", "enter", "up", "enter")
	u.requireSees("Which program opens the game?")
	u.write("/bin/mine")
	u.press("enter")
	u.requireSees("Launcher not found: /bin/mine")
	u.computer.installed = []launcher.Launcher{{Name: "mine", Path: "/bin/mine"}}
	u.press("enter", "down", "enter")
	u.requireSees("Elo initialized")
	if status, err := u.core.Links.Status(); err != nil || status.Minecraft != another {
		t.Errorf("got %q, %v", status.Minecraft, err)
	}
}
