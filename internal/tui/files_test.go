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
	u.useMore("Change icon")
	u.paste(strings.ReplaceAll(u.painting(), " ", `\ `))
	u.press("enter", "enter")
	u.requireSees("'pack' has a new icon.")
}

func TestIconComesFromTheFileWindow(t *testing.T) {
	u := newUserWithIcons(t)
	picker := u.filePicker()
	picker.isAvailable = true
	u.openInstance()
	u.useMore("Change icon")

	u.use(browseButton)
	u.requireSees("Path of the image")

	picker.problem = errors.New("no screen")
	u.use(browseButton)
	u.requireSees("no screen")

	picker.chosen, picker.problem = u.painting(), nil
	u.use(browseButton)
	if u.app.focus.id != acceptButton {
		t.Errorf("%v has the focus, and only saving is left", u.app.focus)
	}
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
	u.press("enter", "enter", "enter", "down", "enter")
	u.use(browseButton)
	u.press("enter")
	current, err := settings.Load(u.core.Home)
	if err != nil {
		t.Fatal(err)
	}
	// Windows shortens the names of temporary directories.
	want, _ := filepath.EvalSymlinks(picker.chosen)
	if used, err := current.MinecraftDirectory(); err != nil || used != want {
		t.Errorf("uses %q, %v, want %q", used, err, want)
	}
}

func TestBrowsingNeedsAFileWindow(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.useMore("Change icon")
	if u.offers(browseButton) {
		t.Errorf("offers what the system does not have:\n%s", u.screen())
	}
}
