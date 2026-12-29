package tui

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

func TestCreateInstance(t *testing.T) {
	u := newUserWith(t)
	u.use(createButton)
	u.write("quilt-t")
	u.press("tab")
	u.write("1.21")
	u.press("tab", "enter", "down", "enter", "tab", "tab", "enter")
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
	u.press("2", "n")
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

	u.press("2", "a")
	u.requireSees("Activate 'first'?")
	if u.active() != "" {
		t.Error("activated before the confirmation")
	}
	u.press("enter")
	if u.active() != "first" {
		t.Errorf("active = %q", u.active())
	}
	u.press("down", "a", "enter")
	if u.active() != "second" {
		t.Errorf("active after switching = %q", u.active())
	}
	u.requireSees("Deactivate")
	u.press("a", "enter")
	if content, err := os.ReadFile(original); u.active() != "" || string(content) != "mine" {
		t.Errorf("active = %q, original = %q, %v", u.active(), content, err)
	}
}

func TestCancelChangesNothing(t *testing.T) {
	for _, cancel := range [][]string{{"esc"}, {"right", "enter"}} {
		u := newUserWith(t, "first")
		u.press("2", "a")
		u.press(cancel...)
		if u.active() != "" || u.app.overlay != nil {
			t.Errorf("%v: active = %q", cancel, u.active())
		}
	}
}

func TestRemovalNeedsMoreThanEnter(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2", "delete")
	u.requireSees("Delete instance 'first' forever?", "worlds")
	u.press("enter")
	if !u.core.Library.Contains("first") {
		t.Fatal("enter alone removed the instance")
	}
	u.press("delete", "left", "enter")
	if u.core.Library.Contains("first") {
		t.Error("the instance was not removed")
	}
}

func TestRemoveActiveInstanceRestoresFirst(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2", "a", "enter", "delete")
	u.requireSees("Instance 'first' is in use.")
	u.press("left", "enter")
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
	u.press("2", "a")
	u.requireSees("It did not work")
	u.requireReads("is a link that Elo did not create")
	u.press("enter")
	if u.app.overlay != nil || u.active() != "" {
		t.Error("the problem was not dismissed, or something was activated")
	}
}

func TestStatusFollowsTheDisk(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2", "a", "enter")
	if err := os.Remove(filepath.Join(u.minecraft, "mods")); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.press("esc")
	u.requireSees("Problem in first")
	u.openGroup(minecraftGroup)
	u.requireSees("missing", "Restore my files")
	u.use(giveBackButton)
	u.press("enter")
	if u.active() != "" {
		t.Error("the settings did not repair the links")
	}
}

func TestMouseDoesEverything(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.useAt(slotTarget, instancesSection)
	u.clickOn("second")
	u.clickOn("● Activate")
	u.clickOn("✓ Activate instance")
	if u.active() != "second" {
		t.Errorf("active = %q", u.active())
	}
	u.requireSees("Done!")
	u.clickAt(u.app.drawToast().Area.Min)
	u.requireHides("Done!")
	u.use(widget.CloseButton)
	u.requirePage("")
	u.use(widget.CloseButton)
	if !u.left {
		t.Error("the button of the first screen did not leave")
	}
}

func TestNoticeClosesWithoutUsingWhatIsBelow(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2")
	u.app.notify("Done!", "Everything is right.")
	u.clickOn("Everything is right.")
	u.requireHides("Everything is right.")
	u.requirePage("Instances")
}

func TestKeysWaitForTheOperation(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2")
	_, pending := u.app.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	u.requireSees("Working")
	u.press("q", "x", "1")
	if u.left || u.page() != "Instances" {
		t.Error("a key was accepted during an operation")
	}
	u.do(pending)
	u.requireSees("Activate 'first'?")
}

func TestOnlyTheFirstScreenIsOpenAtFirst(t *testing.T) {
	u := newUserWith(t, "first")
	u.requirePage("")
	u.requireSees("Continue playing", "first", "Inactive", "Not played yet", "Play")
	u.press("2")
	u.requireSees("first", "Mods", "Worlds")
	u.press("esc")
	u.requirePage("")
}

func TestFirstScreenPlaysTheActiveInstance(t *testing.T) {
	u := newUserWith(t, "aaa", "bbb")
	u.press("2", "down", "a", "enter", "1")
	u.requireSees("bbb", "● Active")
	u.requireHides("aaa")
	u.use(openButton)
	u.requirePage("Instances › bbb")
}

func TestMinimizedPageComesBackAsItWas(t *testing.T) {
	u := newUserWith(t, "first")
	u.openInstance()
	u.press("-")
	if u.requirePage(""); !u.app.desktop.IsRunning(pageWindow) {
		t.Fatal("the window was closed")
	}
	u.press("2")
	u.requirePage("Instances › first")
}

func TestWindowsFollowTheMouse(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2")
	title := u.placeOf("◆ Instances")
	u.clickAt(title)
	u.send(tea.MouseMotionMsg{X: title.X + 5, Y: title.Y + 2, Button: tea.MouseLeft})
	u.send(tea.MouseReleaseMsg{})
	if after := u.placeOf("◆ Instances"); after == title {
		t.Error("the window did not move")
	}
}

func (u *user) lineWith(text string) string {
	return strings.Split(u.screen(), "\n")[u.placeOf(text).Y]
}

func TestOnlyTheLeftButtonClicks(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2", "delete")
	for _, button := range []tea.MouseButton{tea.MouseRight, tea.MouseMiddle} {
		for y := range 32 {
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
	u.press("2", "a", "enter", "delete")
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
	u.send(tea.FocusMsg{})
	u.requireHides("Start here")
	u.press("2")
	if u.offers(captureButton) || u.app.instances.problem == "" {
		t.Errorf("a read problem looks like an empty library:\n%s", u.screen())
	}
}

func TestFirstScreenOffersEveryWayToStart(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 40}, {Width: smallest.X, Height: smallest.Y}} {
		u := newUserWith(t)
		u.send(size)
		for _, section := range []string{"1", "2"} {
			u.press(section)
			for _, id := range []string{packButton, captureButton, createButton, importButton} {
				if !u.offers(id) {
					t.Errorf("section %s of %dx%d does not offer %q:\n%s", section, size.Width, size.Height, id, u.screen())
				}
			}
		}
	}
}

func TestSelectionFollowsTheInstance(t *testing.T) {
	u := newUserWith(t, "bbb", "ccc")
	u.press("2", "down")
	if err := u.core.Library.Create("aaa", "", ""); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.press("a")
	u.requireSees("Activate 'ccc'?")
}

func TestNewInstanceIsSelected(t *testing.T) {
	u := newUserWith(t, "aaa")
	u.press("2", "n")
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
	u.press("2", "a")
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
	u.use(createButton)
	u.write(strings.Repeat("a", 60) + "END")
	u.requireSees("END")
}

func TestAnimationsEnd(t *testing.T) {
	u := newUserWith(t, "first")
	u.app = New(Options{Messages: i18n.MessagesIn(i18n.English), Core: u.core, Preferences: settings.Preferences{Animated: true}})
	u.send(tea.WindowSizeMsg{Width: 120, Height: 40})
	u.press("2", "a", "enter", "s", "esc", "-", "2", "+", "esc")
	if u.app.isTicking || u.app.isMoving() {
		t.Error("something is still moving")
	}
	if u.active() != "first" {
		t.Errorf("active = %q", u.active())
	}
}

func TestCloudsRestWhenNobodySeesThem(t *testing.T) {
	u := newUserWith(t, "first")
	blows := func() bool {
		before := u.app.wind
		u.app.Update(breeze{})
		return u.app.wind != before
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
	u.press("2", "+")
	if blows() {
		t.Error("the clouds move behind a window that hides them")
	}
	u.press("4")
	if !blows() {
		t.Error("the clouds of the preview do not move")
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
				app.blow()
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

func TestQuestionsAnswerWithTheKeyboardOfTheTerminal(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("q")
	if !u.left {
		t.Error("q did not leave Elo")
	}
}
