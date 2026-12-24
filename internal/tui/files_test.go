package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/settings"
)

// files answers in the place of the person who uses the file window of the system.
type files struct {
	FilePicker
	isAvailable bool
	chosen      string
	problem     error
	asked       []string
}

func (f *files) IsAvailable() bool { return f.isAvailable }

func (f *files) ChooseFile(_ context.Context, _ string, extensions ...string) (string, error) {
	f.asked = extensions
	return f.chosen, f.problem
}

func (f *files) ChooseFolder(context.Context, string) (string, error) { return f.chosen, f.problem }

func (u *user) filePicker() *files { return u.app.options.Core.Files.(*files) }

func (u *user) painting() string {
	u.Helper()
	path := filepath.Join(u.TempDir(), "App Icons", "my painting.png")
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err == nil {
		err = os.WriteFile(path, []byte(u.shop.contents["icon:sodium"]), 0o644)
	}
	if err != nil {
		u.Fatal(err)
	}
	return path
}

func TestIconAcceptsAPathWithEscapedSpaces(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("terminals of Windows use quotes")
	}
	u := newUserWithIcons(t)
	u.openInstance()
	u.clickOn("Change icon")
	u.send(tea.PasteMsg{Content: strings.ReplaceAll(u.painting(), " ", `\ `)})
	u.press("enter", "enter")
	u.requireSees("'pack' has a new icon.")
}

func TestIconComesFromTheFileWindow(t *testing.T) {
	u := newUserWithIcons(t)
	picker := u.filePicker()
	picker.isAvailable = true
	u.openInstance()
	u.clickOn("Change icon")

	u.clickOn("Browse…")
	u.requireSees("Path of the image")

	picker.problem = errors.New("no screen")
	u.clickOn("Browse…")
	u.requireSees("no screen")

	picker.chosen, picker.problem = u.painting(), nil
	u.clickOn("Browse…")
	u.requireSees("▸ ✓ Save")
	if !slices.Contains(picker.asked, "webp") {
		t.Errorf("asked for %v", picker.asked)
	}
	u.press("enter")
	u.requireSees("'pack' has a new icon.")
}

func TestGuideFindsMinecraftInTheFileWindow(t *testing.T) {
	u := newBeginner(t)
	picker := u.filePicker()
	picker.isAvailable, picker.chosen = true, t.TempDir()
	u.app.openGuide(nil)
	u.press("enter", "enter")
	u.clickOn("Browse…")
	u.press("enter")
	current, err := settings.Load(u.core.Home)
	if err != nil {
		t.Fatal(err)
	}
	if used, err := current.MinecraftDirectory(); err != nil || used != picker.chosen {
		t.Errorf("uses %q, %v", used, err)
	}
}

func TestBrowsingNeedsAFileWindow(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.clickOn("Change icon")
	if strings.Contains(u.screen(), "Browse…") {
		t.Errorf("offers what the system does not have:\n%s", u.screen())
	}
}

func TestMenuOpensTheActiveInstance(t *testing.T) {
	u := newUserWith(t, "pack")
	if strings.Contains(u.screen(), "Open pack") {
		t.Fatal("offers an instance that is not active")
	}
	u.press("enter", "a", "enter", "esc")
	u.requireSees("Open pack")
	u.press("up", "enter")
	u.requireSees("Actions", "Addons (0)")
	if got := u.app.desktop.Focused(); got != instanceWindow {
		t.Errorf("focus on %q", got)
	}
	u.press("esc")
	u.clickOn("Open pack")
	u.requireSees("Actions")
}
