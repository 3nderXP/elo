package tui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/tui/theme"
)

// user drives the real interface over the real core, in temporary directories.
type user struct {
	*testing.T
	app       *App
	core      Core
	shop      *shop
	computer  *computer
	fabric    *fabricService
	minecraft string
	// whileWorking runs at each progress of an operation.
	whileWorking func()
	left         bool
}

func newUser(t *testing.T) *user {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	library := instance.NewLibrary(home, time.Now)
	shop, computer, service := newShop(), &computer{}, &fabricService{}
	addons := addon.NewManager(home, library, addon.Providers{"modrinth": shop}, platform.Files{}, time.Now)
	links := link.NewManager(home, library, platform.Files{})
	replicas := replica.NewManager(home, library, links, platform.Files{})
	core := Core{
		Parcels:  parcel.NewManager(home, library, replicas, platform.Files{}),
		Exporter: modpack.NewExporter(home, library, replicas, shop, platform.Files{}),
		Home:     home, Library: library, Links: links,
		Replicas: replicas,
		Addons:   addons, Modpacks: modpack.NewManager(home, library, addons, modpack.Hosts{Archives: shop}, platform.Files{}),
		Icons:     icon.NewCache(home, icon.Catalogs{"modrinth": shop}, time.Now),
		Portraits: icon.NewPortraits(home, library, platform.Files{}),
		Files:     &files{FilePicker: platform.NewFilePicker()},
		Launchers: launcher.NewManager(home, computer, platform.Files{}),
		Loaders:   loader.NewManager(home, loader.Publishers{"fabric": service}, platform.Files{}, time.Now),
	}
	u := &user{T: t, core: core, shop: shop, computer: computer, fabric: service, minecraft: realFolder(t)}
	computer.folders = []launcher.Folder{{Path: u.minecraft}}
	u.app = New(Options{Version: "v1", Messages: i18n.MessagesIn(i18n.English), MessagesIn: messagesIn, Core: core})
	u.app.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	return u
}

func realFolder(t *testing.T) string {
	t.Helper()
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func messagesIn(language string) i18n.Messages { return i18n.MessagesIn(i18n.Language(language)) }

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
	case nil, spinner.TickMsg, breeze:
	case progressed:
		_, next := u.app.Update(message)
		if u.whileWorking != nil {
			u.whileWorking()
		}
		u.do(next)
	case tea.QuitMsg:
		u.left = true
	case tea.BatchMsg:
		for _, next := range message {
			u.do(next)
		}
	default:
		u.send(message)
	}
}

func (u *user) send(message tea.Msg) {
	_, next := u.app.Update(message)
	u.do(next)
}

func (u *user) press(keys ...string) {
	special := map[string]rune{
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"pgdown": tea.KeyPgDown, "pgup": tea.KeyPgUp, "enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab,
	}
	for _, key := range keys {
		message := tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
		if key == "shift+tab" {
			message = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
		}
		if code, found := special[key]; found {
			message = tea.KeyPressMsg{Code: code}
		}
		u.send(message)
	}
}

// page returns the visible page, or "" in the menu.
func (u *user) page() string {
	if u.app.desktop.Focused() == "" {
		return ""
	}
	return u.app.trail.current()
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

// requireReads finds a sentence of the open dialog wherever its lines break, which depends on
// how long the temporary folders in it are.
func (u *user) requireReads(sentence string) {
	u.Helper()
	dialog, _ := u.app.drawOverlay()
	if !strings.Contains(withoutBreaks(ansi.Strip(dialog.Text)), withoutBreaks(sentence)) {
		u.Fatalf("the dialog does not say %q:\n%s", sentence, u.screen())
	}
}

func withoutBreaks(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || strings.ContainsRune("▐▌│█", r) {
			return -1
		}
		return r
	}, text)
}

// clickOn clicks the last place where a text appears.
func (u *user) clickOn(text string) {
	u.Helper()
	u.requireSees(text)
	lines := strings.Split(u.screen(), "\n")
	for y := len(lines) - 1; y >= 0; y-- {
		if before, _, found := strings.Cut(lines[y], text); found {
			point := image.Pt(lipgloss.Width(before), y)
			u.send(tea.MouseClickMsg{X: point.X, Y: point.Y, Button: tea.MouseLeft})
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

func TestCreateInstance(t *testing.T) {
	u := newUserWith(t)
	u.press("enter", "enter")
	u.write("quilt-t")
	u.press("tab")
	u.write("1.21")
	u.press("tab", "right", "enter", "enter", "enter")
	u.requireSees("Instance 'quilt-t' created.")

	instances, err := u.core.Library.List()
	want := instance.Instance{Name: "quilt-t", MinecraftVersion: "1.21", Loader: "fabric"}
	if err != nil || len(instances) != 1 {
		t.Fatalf("got %+v, %v", instances, err)
	}
	if want.CreatedAt = instances[0].CreatedAt; instances[0] != want {
		t.Errorf("got %+v, want %+v", instances[0], want)
	}
}

func TestFormShowsTheProblemAndCanBeCorrected(t *testing.T) {
	u := newUserWith(t, "taken")
	u.press("enter", "n")
	u.write("taken")
	u.press("tab", "tab", "tab", "tab", "enter")
	u.requireSees("New instance", "Instance 'taken' already exists.")
	u.press("up", "up", "up", "up")
	u.write("2")
	u.press("tab", "tab", "tab", "tab", "enter")
	u.requireSees("Instance 'taken2' created.")
}

func TestActivateSwitchAndDeactivate(t *testing.T) {
	u := newUserWith(t, "first", "second")
	original := filepath.Join(u.minecraft, "mods", "original.jar")
	if err := errorsOf(os.Mkdir(filepath.Dir(original), 0o755), os.WriteFile(original, []byte("mine"), 0o644)); err != nil {
		t.Fatal(err)
	}

	u.press("enter", "a")
	u.requireSees("Activate 'first'?")
	if u.active() != "" {
		t.Error("activated before the confirmation")
	}
	u.press("enter")
	if u.active() != "first" {
		t.Errorf("active = %q", u.active())
	}
	u.press("right", "a", "enter")
	if u.active() != "second" {
		t.Errorf("active after switching = %q", u.active())
	}
	u.requireSees("Deactivate")
	u.press("a", "enter")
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
		u.press("enter", "a")
		u.press(cancel...)
		if u.active() != "" || u.app.overlay != nil {
			t.Errorf("%v: active = %q", cancel, u.active())
		}
	}
}

func TestRemovalNeedsMoreThanEnter(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "delete")
	u.requireSees("Delete instance 'first' forever?", "worlds")
	u.press("enter")
	if !u.core.Library.Contains("first") {
		t.Fatal("enter alone removed the instance")
	}
	u.press("delete", "right", "enter")
	if u.core.Library.Contains("first") {
		t.Error("the instance was not removed")
	}
}

func TestRemoveActiveInstanceRestoresFirst(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "a", "enter")
	u.press("delete")
	u.requireSees("Instance 'first' is in use.")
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
	u.press("enter", "a")
	u.requireSees("It did not work")
	u.requireReads("is a link that Elo did not create")
	u.press("enter")
	if u.app.overlay != nil || u.active() != "" {
		t.Error("the problem was not dismissed, or something was activated")
	}
}

func TestStatusFollowsTheDisk(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "a", "enter")
	if err := os.Remove(filepath.Join(u.minecraft, "mods")); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.press("esc")
	u.requireSees("Problem in first")
	u.press("down", "down", "enter")
	u.clickOn("▤ Minecraft")
	u.requireSees("missing", "Restore my files")
	u.press("down", "enter", "enter")
	if u.active() != "" {
		t.Error("the settings did not repair the links")
	}
}

func TestMouseDoesEverything(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.clickOn("Instances")
	u.clickOn("second")
	u.clickOn("● Activate instance")
	u.clickOn("✓ Activate instance")
	if u.active() != "second" {
		t.Errorf("active = %q", u.active())
	}
	u.clickOn("x  ") // the notice
	u.clickOn("x  ")
	u.clickOn("✕ Quit")
	if !u.left {
		t.Error("quit did not leave")
	}
}

func TestKeysWaitForTheOperation(t *testing.T) {
	u := newUserWith(t, "first")
	u.app.press(tea.KeyPressMsg{Code: tea.KeyEnter})
	pending := u.app.press(tea.KeyPressMsg{Code: 'a', Text: "a"})
	u.requireSees("Working")
	u.press("q", "esc", "x")
	if u.left || u.page() != instancesPage {
		t.Error("a key was accepted during an operation")
	}
	u.do(pending)
	u.requireSees("Activate 'first'?")
}

func TestOnlyTheMenuIsOpenAtFirst(t *testing.T) {
	u := newUserWith(t, "first")
	if focused := u.page(); focused != "" {
		t.Errorf("%q is open", focused)
	}
	u.requireSees("No active instance", "Instances", "Settings", "Quit")
	u.press("enter")
	u.requireSees("first", "Mod loader", "Worlds")
	u.press("esc")
	if u.page() != "" {
		t.Error("esc did not close the window")
	}
}

func TestTaskbarMinimizesAndRestores(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "-", "enter")
	if focused := u.page(); focused != instancesPage {
		t.Errorf("focused = %q: the menu did not open the minimized window", focused)
	}
	u.clickOn("◆ Instances ")
	if u.page() != "" || !u.app.desktop.IsRunning(programWindow) {
		t.Error("the taskbar did not minimize the window")
	}
	u.clickOn("◇ Instances ")
	if u.page() != instancesPage {
		t.Error("the taskbar did not restore the window")
	}
}

func TestWindowsFollowTheMouse(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter")
	before := strings.Index(u.lineWith("◆ Instances"), "◆")
	u.send(tea.MouseClickMsg{X: 40, Y: u.rowOf("◆ Instances"), Button: tea.MouseLeft})
	u.send(tea.MouseMotionMsg{X: 45, Y: u.rowOf("◆ Instances") + 2, Button: tea.MouseLeft})
	u.send(tea.MouseReleaseMsg{})
	if after := strings.Index(u.lineWith("◆ Instances"), "◆"); after == before {
		t.Error("the window did not move")
	}
}

func (u *user) rowOf(text string) int {
	return strings.Count(u.screen()[:strings.Index(u.screen(), text)], "\n")
}

func (u *user) lineWith(text string) string { return strings.Split(u.screen(), "\n")[u.rowOf(text)] }

func TestOnlyTheLeftButtonClicks(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "delete")
	for _, button := range []tea.MouseButton{tea.MouseRight, tea.MouseMiddle} {
		for y := range 31 {
			for x := range 120 {
				u.app.handle(tea.MouseClickMsg{X: x, Y: y, Button: button})
			}
		}
	}
	if u.app.overlay == nil || !u.core.Library.Contains("first") {
		t.Error("another button of the mouse answered the question")
	}
}

func TestRemovalNeverDeactivatesAnotherInstance(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.press("enter", "a", "enter", "delete")
	u.requireSees("Instance 'first' is in use.")
	activation, err := u.core.Links.PlanActivation("second", link.Backup)
	if err := errorsOf(err, activation.Apply()); err != nil {
		t.Fatal(err)
	}
	u.press("left", "enter")
	if u.active() != "second" || !u.core.Library.Contains("first") {
		t.Errorf("active = %q, first exists = %v", u.active(), u.core.Library.Contains("first"))
	}
}

func TestReadProblemIsNotAnEmptyLibrary(t *testing.T) {
	u := newUserWith(t, "first")
	metadata := filepath.Join(u.core.Home.InstanceDirectory("first"), "instance.conf")
	if err := errorsOf(os.Remove(metadata), os.Mkdir(metadata, 0o755)); err != nil {
		t.Fatal(err)
	}
	u.press("enter")
	if strings.Contains(u.screen(), "no instances yet") {
		t.Error("a read problem looks like an empty library")
	}
	if u.app.panels[instancesPage].(*instancesPanel).problem == "" {
		t.Error("the problem is not shown")
	}
}

func TestLogoFitsTheUsualTerminal(t *testing.T) {
	u := newUserWith(t)
	u.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	u.requireSees("$$$$$$$$", "Quit")
}

func TestSelectionFollowsTheInstance(t *testing.T) {
	u := newUserWith(t, "bbb", "ccc")
	u.press("enter", "right")
	if err := u.core.Library.Create("aaa", "", ""); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.press("a")
	u.requireSees("Activate 'ccc'?")
}

func TestNewInstanceIsSelected(t *testing.T) {
	u := newUserWith(t, "aaa")
	u.press("enter", "n")
	u.write("zzz")
	u.press("tab", "tab", "tab", "tab", "enter", "a")
	u.requireSees("Activate 'zzz'?")
}

func TestLongProblemsKeepTheButtonOnTheScreen(t *testing.T) {
	u := newUserWith(t, "first")
	u.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, folder := range []string{"mods", "resourcepacks", "shaderpacks", "config", "saves"} {
		if err := os.Symlink(t.TempDir(), filepath.Join(u.minecraft, folder)); err != nil {
			t.Skip("cannot make links:", err)
		}
	}
	u.press("enter", "a")
	u.requireSees("It did not work", "OK")
	for range 40 {
		u.press("down")
	}
	u.requireReads("saves is a link that Elo did not create")
	u.requireSees("OK")
}

func TestTypedTextStaysVisibleInANarrowTerminal(t *testing.T) {
	u := newUserWith(t)
	u.send(tea.WindowSizeMsg{Width: 48, Height: 24})
	u.press("enter", "enter")
	u.write(strings.Repeat("a", 60) + "END")
	u.requireSees("END")
}

func TestAnimationsEnd(t *testing.T) {
	u := newUserWith(t, "first")
	u.app = New(Options{Messages: i18n.MessagesIn(i18n.English), Core: u.core, Preferences: settings.Preferences{Animated: true}})
	u.send(tea.WindowSizeMsg{Width: 120, Height: 32})
	u.press("enter", "a", "enter", "-", "tab", "+", "esc")
	if u.app.animating || u.app.desktop.IsMoving() {
		t.Error("something is still moving")
	}
	if u.active() != "first" {
		t.Errorf("active = %q", u.active())
	}
}

func TestCloudsRestWhenNobodySeesThem(t *testing.T) {
	u := newUserWith(t, "first")
	blows := func() bool {
		before := u.app.look.wind
		u.app.Update(breeze{})
		return u.app.look.wind != before
	}
	u.app.preferences.Animated = true
	if !blows() {
		t.Error("the clouds do not move")
	}
	u.app.Update(tea.BlurMsg{})
	if blows() || u.app.waitForBreeze() != nil {
		t.Error("the clouds move without the focus")
	}
	u.app.Update(tea.FocusMsg{})
	u.press("enter", "+")
	if blows() {
		t.Error("the clouds move behind a window that hides them")
	}
	u.app.preferences.Animated = false
	if u.app.isWindy = false; u.app.waitForBreeze() != nil {
		t.Error("the clouds move without animations")
	}
}

func BenchmarkBreeze(b *testing.B) {
	for _, chosen := range theme.All() {
		b.Run(chosen.Name, func(b *testing.B) {
			app := New(Options{Messages: i18n.MessagesIn(i18n.English), Preferences: settings.Preferences{Theme: chosen.Name}})
			app.resize(image.Pt(160, 45))
			for b.Loop() {
				app.look.blow()
			}
		})
	}
}

func TestStartsBeforeTheSizeIsKnown(t *testing.T) {
	u := newUser(t)
	u.app = New(Options{Messages: i18n.MessagesIn(i18n.English), Core: u.core, Preferences: settings.Preferences{Animated: true}})
	u.do(u.app.Init())
	u.send(tea.WindowSizeMsg{Width: 120, Height: 32})
	u.requireSees("Setup guide")
}

func TestFillsAnyTerminal(t *testing.T) {
	sizes := []tea.WindowSizeMsg{{Width: 200, Height: 60}, {Width: 104, Height: 29}, {Width: 80, Height: 24}, {Width: 48, Height: 16}, {Width: 20, Height: 5}, {Width: 1, Height: 1}}
	for _, size := range sizes {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI, colorprofile.ASCII} {
			t.Run(fmt.Sprintf("%dx%d %s", size.Width, size.Height, profile), func(t *testing.T) {
				u := newUserWith(t, "first", "second")
				u.send(size)
				u.send(tea.ColorProfileMsg{Profile: profile})
				for _, key := range []string{"?", "esc", "t", "enter", "right", "enter", "esc", "+", "esc", "down", "enter", "tab", "down", "esc", "up", "enter", "o", "tab", "+"} {
					u.press(key)
					screen := u.app.draw()
					if lines := strings.Count(screen, "\n") + 1; lines > size.Height || lipgloss.Width(screen) > size.Width {
						t.Errorf("drew %dx%d after %q", lipgloss.Width(screen), lines, key)
					}
				}
			})
		}
	}
}

func TestHintsFitInASmallTerminal(t *testing.T) {
	for _, language := range []i18n.Language{i18n.English, i18n.BrazilianPortuguese} {
		text := i18n.MessagesIn(language).Interface
		tasks := lipgloss.Width("  ◇ " + text.Instances + "  ◇ " + text.Settings + "  ")
		for _, hint := range []string{text.HomeHints, text.InstancesHints + text.TipHint, text.WindowHints + text.TipHint, text.ListHints, text.DialogHints} {
			if width := tasks + lipgloss.Width(hint); width > 80 {
				t.Errorf("%s: %q needs %d columns", language, hint, width)
			}
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	app := New(Options{Messages: i18n.MessagesIn(i18n.English)})
	app.resize(image.Pt(160, 45))
	app.openPage(instancesPage)
	for b.Loop() {
		app.draw()
	}
}
