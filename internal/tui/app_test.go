package tui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// user drives the real interface over the real core, in temporary directories.
type user struct {
	*testing.T
	app       *App
	core      Core
	minecraft string
	left      bool
}

func newUser(t *testing.T) *user {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	library := instance.NewLibrary(home, time.Now)
	core := Core{Home: home, Library: library, Links: link.NewManager(home, library, platform.Files{})}
	u := &user{T: t, core: core, minecraft: t.TempDir()}
	u.app = New(Options{Version: "v1", Messages: i18n.MessagesIn(i18n.English), Core: core, SuggestedMinecraft: u.minecraft})
	u.app.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	return u
}

func newUserWith(t *testing.T, names ...instance.Name) *user {
	t.Helper()
	u := newUser(t)
	if _, err := settings.Initialize(u.core.Home, u.minecraft); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if err := u.core.Library.Create(name, "1.21.1", "fabric"); err != nil {
			t.Fatal(err)
		}
	}
	u.do(u.app.Init())
	return u
}

// do runs a command and everything it causes, as Bubble Tea would.
func (u *user) do(command tea.Cmd) {
	if command == nil {
		return
	}
	switch message := command().(type) {
	case nil, spinner.TickMsg:
	case tea.QuitMsg:
		u.left = true
	case tea.BatchMsg:
		for _, next := range message {
			u.do(next)
		}
	default:
		u.do(u.app.handle(message))
	}
}

func (u *user) press(keys ...string) {
	special := map[string]rune{
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab,
	}
	for _, key := range keys {
		message := tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
		if code, found := special[key]; found {
			message = tea.KeyPressMsg{Code: code}
		}
		u.do(u.app.handle(message))
	}
}

func (u *user) write(text string) { u.press(strings.Split(text, "")...) }

func (u *user) screen() string { return ansi.Strip(u.app.draw()) }

func (u *user) requireSees(texts ...string) {
	u.Helper()
	for _, text := range texts {
		if !strings.Contains(u.screen(), text) {
			u.Fatalf("%q is not on the screen:\n%s", text, u.screen())
		}
	}
}

// clickOn clicks the last place where a text appears.
func (u *user) clickOn(text string) {
	u.Helper()
	u.requireSees(text)
	lines := strings.Split(u.screen(), "\n")
	for y := len(lines) - 1; y >= 0; y-- {
		if before, _, found := strings.Cut(lines[y], text); found {
			point := image.Pt(lipgloss.Width(before), y)
			u.do(u.app.handle(tea.MouseClickMsg{X: point.X, Y: point.Y, Button: tea.MouseLeft}))
			return
		}
	}
}

func (u *user) active() instance.Name {
	u.Helper()
	status, err := u.core.Links.Status()
	if err != nil {
		u.Fatal(err)
	}
	return status.Active
}

func TestSetupComesFirst(t *testing.T) {
	u := newUser(t)
	u.do(u.app.Init())
	u.requireSees("Welcome to Elo", u.minecraft[:20])
	u.press("enter", "enter")
	u.requireSees("Elo initialized", "No instances yet")
}

func TestSetupKeepsWhatWasTypedAfterAMistake(t *testing.T) {
	u := newUser(t)
	u.do(u.app.Init())
	u.write("/missing")
	u.press("enter", "enter")
	u.requireSees("Welcome to Elo", "Directory not found", "/missing")
	u.do(u.app.handle(tea.FocusMsg{}))
	u.requireSees("/missing")
	u.press("esc")
	if !u.left {
		t.Error("leaving the setup did not leave Elo")
	}
}

func TestCreateInstance(t *testing.T) {
	u := newUserWith(t)
	u.press("enter", "right", "enter")
	u.write("quilt-t")
	u.press("tab")
	u.write("1.21")
	u.press("tab", "right", "enter", "enter")
	u.requireSees("Instance created: quilt-t")

	instances, err := u.core.Library.List()
	want := instance.Instance{Name: "quilt-t", MinecraftVersion: "1.21", Loader: "fabric"}
	if err != nil || len(instances) != 1 || instances[0] != want {
		t.Errorf("got %+v, %v", instances, err)
	}
}

func TestFormShowsTheProblemAndCanBeCorrected(t *testing.T) {
	u := newUserWith(t, "taken")
	u.press("enter", "right", "enter")
	u.write("taken")
	u.press("tab", "tab", "tab", "enter")
	u.requireSees("New instance", "Instance 'taken' already exists.")
	u.press("up", "up", "up")
	u.write("2")
	u.press("tab", "tab", "tab", "enter")
	u.requireSees("Instance created: taken2")
}

func TestActivateSwitchAndDeactivate(t *testing.T) {
	u := newUserWith(t, "first", "second")
	original := filepath.Join(u.minecraft, "mods", "original.jar")
	if err := errorsOf(os.Mkdir(filepath.Dir(original), 0o755), os.WriteFile(original, []byte("mine"), 0o644)); err != nil {
		t.Fatal(err)
	}

	u.press("enter", "enter")
	u.requireSees("Activate instance 'first'?")
	if u.active() != "" {
		t.Error("activated before the confirmation")
	}
	u.press("enter")
	if u.active() != "first" {
		t.Errorf("active = %q", u.active())
	}
	u.press("down", "enter", "enter")
	if u.active() != "second" {
		t.Errorf("active after switching = %q", u.active())
	}
	u.press("right", "right", "enter", "enter")
	if content, err := os.ReadFile(original); u.active() != "" || string(content) != "mine" {
		t.Errorf("active = %q, original = %q, %v", u.active(), content, err)
	}
}

func errorsOf(problems ...error) error {
	for _, problem := range problems {
		if problem != nil {
			return problem
		}
	}
	return nil
}

func TestCancelChangesNothing(t *testing.T) {
	for _, cancel := range [][]string{{"esc"}, {"left", "enter"}} {
		u := newUserWith(t, "first")
		u.press("enter", "enter")
		u.press(cancel...)
		if u.active() != "" || u.app.overlay != nil {
			t.Errorf("%v: active = %q", cancel, u.active())
		}
	}
}

func TestRemovalNeedsMoreThanEnter(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "right", "right", "right", "enter")
	u.requireSees("Permanently remove instance 'first'?", "worlds")
	u.press("enter")
	if !u.core.Library.Contains("first") {
		t.Fatal("enter alone removed the instance")
	}
	u.press("enter", "right", "enter")
	if u.core.Library.Contains("first") {
		t.Error("the instance was not removed")
	}
}

func TestRemoveActiveInstanceRestoresFirst(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "enter", "enter")
	u.press("right", "right", "right", "enter")
	u.requireSees("Instance 'first' is active.")
	u.press("right", "enter")
	if u.active() != "" || u.core.Library.Contains("first") {
		t.Errorf("active = %q, still exists = %v", u.active(), u.core.Library.Contains("first"))
	}
	if _, err := os.Lstat(filepath.Join(u.minecraft, "mods")); err == nil {
		t.Error("a link was left behind")
	}
}

func TestProblemsAreExplained(t *testing.T) {
	u := newUserWith(t, "first")
	if err := os.Symlink(t.TempDir(), filepath.Join(u.minecraft, "mods")); err != nil {
		t.Skip("cannot make links:", err)
	}
	u.press("enter", "enter")
	u.requireSees("Something went wrong", "did not create")
	u.press("enter")
	if u.app.overlay != nil || u.active() != "" {
		t.Error("the problem was not dismissed, or something was activated")
	}
}

func TestStatusFollowsTheDisk(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "enter", "enter")
	if err := os.Remove(filepath.Join(u.minecraft, "mods")); err != nil {
		t.Fatal(err)
	}
	u.do(u.app.handle(tea.FocusMsg{}))
	u.press("down") // closes the notice, which may cover the table
	u.requireSees("missing link", "do not match")
}

func TestMouseDoesEverything(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.clickOn("second")
	u.clickOn("Activate")
	u.clickOn("Activate")
	if u.active() != "second" {
		t.Errorf("active = %q", u.active())
	}
	u.clickOn("Quit")
	if !u.left {
		t.Error("quit did not leave")
	}
}

func TestKeysWaitForTheOperation(t *testing.T) {
	u := newUserWith(t, "first")
	u.app.press(tea.KeyPressMsg{Code: tea.KeyEnter})
	pending := u.app.press(tea.KeyPressMsg{Code: tea.KeyEnter})
	u.requireSees("Working")
	u.press("q", "esc", "x")
	if u.left || u.app.desktop.Focused() != instancesWindow {
		t.Error("a key was accepted during an operation")
	}
	u.do(pending)
	u.requireSees("Activate instance 'first'?")
}

func TestClosedWindowsOpenAgain(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("x", "x", "x", "down", "enter")
	if focused := u.app.desktop.Focused(); focused != "" {
		t.Fatalf("focused = %q", focused)
	}
	u.press("esc", "enter")
	u.requireSees("first")
}

func TestFillsAnyTerminal(t *testing.T) {
	sizes := []tea.WindowSizeMsg{{Width: 200, Height: 60}, {Width: 104, Height: 29}, {Width: 80, Height: 24}, {Width: 20, Height: 5}, {Width: 1, Height: 1}}
	for _, size := range sizes {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI, colorprofile.ASCII} {
			t.Run(fmt.Sprintf("%dx%d %s", size.Width, size.Height, profile), func(t *testing.T) {
				u := newUserWith(t, "first", "second")
				u.app.handle(size)
				u.app.handle(tea.ColorProfileMsg{Profile: profile})
				u.press("?", "esc", "t", "enter", "right", "enter", "tab", "esc", "esc", "down", "enter")
				screen := u.app.draw()
				if lines := strings.Count(screen, "\n") + 1; lines > size.Height || lipgloss.Width(screen) > size.Width {
					t.Errorf("drew %dx%d", lipgloss.Width(screen), lines)
				}
			})
		}
	}
}

func TestHintsFitInASmallTerminal(t *testing.T) {
	for _, language := range []i18n.Language{i18n.English, i18n.BrazilianPortuguese} {
		if width := lipgloss.Width(" " + i18n.MessagesIn(language).Interface.Hints); width > 80 {
			t.Errorf("%s: hints are %d wide", language, width)
		}
	}
}
