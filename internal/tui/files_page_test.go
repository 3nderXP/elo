package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
)

func (u *user) putInMinecraft(path, content string) {
	u.Helper()
	place := filepath.Join(u.minecraft, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(place), 0o755); err != nil {
		u.Fatal(err)
	}
	if err := os.WriteFile(place, []byte(content), 0o644); err != nil {
		u.Fatal(err)
	}
}

func (u *user) requireChoice(path, value string) {
	u.Helper()
	files := u.app.settings.settings()
	at := slices.IndexFunc(files, func(one setting) bool { return one.label == path })
	if at < 0 || files[at].value != value {
		u.Errorf("%s is not %q in %+v", path, value, files)
	}
	u.requireSees(path, value)
}

func TestTheUserChoosesWhatIsSeparate(t *testing.T) {
	u := newUserWith(t, "first")
	u.putInMinecraft("options.txt", "mine")
	u.putInMinecraft("new_mod/data", "unknown")
	u.putInMinecraft("launcher_accounts.json", "secret")
	u.send(tea.FocusMsg{})
	u.openGroup(filesGroup)
	u.requireChoice("new_mod", "Not chosen")
	u.requireChoice("options.txt", "Separate")
	if strings.Contains(u.screen(), "launcher_accounts") {
		t.Error("a file of the launcher is offered")
	}

	u.change(optionRow, 0, "Separate")
	u.requireChoice("new_mod", "Separate")
	u.change(optionRow, 0, "Shared")
	u.requireChoice("new_mod", "Shared")
	u.press("down", "enter", "down", "enter")
	u.requireChoice("options.txt", "Shared")
	u.press("i")
	u.requireReads("the next time you activate")
}

func TestFilesPageFitsTheSmallestTerminal(t *testing.T) {
	for _, language := range []i18n.Language{i18n.English, i18n.BrazilianPortuguese} {
		u := newUserWith(t, "first")
		u.putInMinecraft("options.txt", "mine")
		u.app.translate(string(language))
		u.send(tea.WindowSizeMsg{Width: 48, Height: 16})
		u.press("4", "right", "right", "down")
		u.requireChoice("options.txt", i18n.MessagesIn(language).Settings.Separate)
	}
}

func TestNewInstanceCanStartWithTheDefaults(t *testing.T) {
	u := newUserWith(t)
	u.putInMinecraft("options.txt", "mine")
	u.use(createButton)
	u.write("clean")
	u.press("tab", "tab", "tab", "enter", "down", "enter", "tab", "enter")
	u.requireSees("Instance 'clean' created.")
	content, err := os.ReadFile(filepath.Join(u.core.Home.InstanceDirectory("clean"), "options.txt"))
	if err != nil || len(content) != 0 {
		t.Errorf("options.txt has %q, %v", content, err)
	}
}
