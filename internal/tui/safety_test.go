package tui

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
)

func (u *user) addByHand(name, file string) {
	u.Helper()
	if err := os.WriteFile(u.path(name, file), []byte(contentOf(file)), 0o644); err != nil {
		u.Fatal(err)
	}
}

func (u *user) requireNoDownloads(name string) {
	u.Helper()
	u.requireNoLeftovers()
	if left, _ := filepath.Glob(u.path(name, ".elo-*")); len(left) > 0 {
		u.Errorf("left behind: %q", left)
	}
}

func (u *user) placeOf(text string) image.Point {
	u.Helper()
	u.requireSees(text)
	for y, line := range strings.Split(u.screen(), "\n") {
		if before, _, found := strings.Cut(line, text); found {
			return image.Pt(lipgloss.Width(before), y)
		}
	}
	return image.Point{}
}

func TestTargetRemovedOutsideKeepsAValidButton(t *testing.T) {
	u := newUserWith(t, "pack")
	u.shop.publishPack(t, "a.jar")
	u.openInstance()
	u.press("down", "enter", "shift+tab", "left", "down", "right")
	u.requireSees("↓ Add to instance")
	if err := u.core.Library.Remove("pack"); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	u.press("enter")
	u.requireSees("Continue")
}

func TestOnlyTheLastLoadCounts(t *testing.T) {
	u := newUserWith(t, "big", "small")
	older := u.app.load()
	big := u.app.openInstance("big")
	small := u.app.openInstance("small")
	u.do(small)
	u.do(big)
	u.do(older)
	if u.app.opening.opened.Name != "small" {
		t.Errorf("the window shows %q", u.app.opening.opened.Name)
	}
	u.requireSees("Actions")
}

func TestNothingActsOnThePreviousInstance(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.do(u.app.openInstance("first"))
	u.app.openInstance("second")
	u.press("enter", "tab", "delete")
	if u.app.overlay != nil || u.active() != "" {
		t.Errorf("something happened to an instance:\n%s", u.screen())
	}
}

func TestModpackDownloadCanBeCancelled(t *testing.T) {
	for _, key := range []string{"esc", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			u := newUserWith(t)
			u.shop.publishPack(t, "a.jar")
			u.press("down", "enter", "shift+tab", "left", "down", "enter")
			u.shop.isSlow = true
			u.whileWorking = func() {
				u.requireSees("Downloading", "ADVENTURE")
				if u.press(key); u.left {
					u.app.run.work.end()
				}
			}
			u.press("enter", "enter")
			if u.left != (key == "ctrl+c") {
				t.Errorf("left is %v", u.left)
			}
			u.requireNoLeftovers()
		})
	}
}

func TestLeavingWithAQuestionDeletesTheModpack(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar")
	u.press("down", "enter", "shift+tab", "left", "down", "enter", "enter", "enter")
	u.requireSees("Files to download: 1")
	u.press("ctrl+c")
	u.app.run.work.end()
	u.requireNoLeftovers()
}

// Nobody reads the messages of the operation after the interface closes.
func TestLeavingWaitsForWhatJustStarted(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.press("down", "enter", "enter", "down", "enter")
	u.requireSees("Install in pack?")
	u.shop.isSlow = true
	u.app.run.work.begin(u.app.overlay.(*question).accept)()
	u.app.run.work.end()
	u.requireNoDownloads("pack")
	if message := u.app.run.work.begin(func() tea.Msg { return finished{} })(); message != nil {
		t.Errorf("an operation started after the end: %v", message)
	}
}

func TestRepeatedSearchShowsEachResultOnce(t *testing.T) {
	u := newUserWith(t)
	first := u.app.browser.open(browseRequested{})
	second := u.app.browser.search()
	u.do(second)
	u.do(first)
	if found := len(u.app.browser.results); found != 2 {
		t.Errorf("%d results, want 2", found)
	}
}

func TestFailedPageKeepsTheResults(t *testing.T) {
	u := newUserWith(t)
	for i := range 45 {
		u.shop.publish(addon.ResourcePack, fmt.Sprintf("textures%02d", i), fmt.Sprintf("textures%02d.zip", i))
	}
	u.press("down", "enter", "shift+tab", "right", "down")
	u.shop.problem = errors.New("no connection")
	u.press("pgdown", "pgdown")
	u.requireSees("no connection", "Results (20 of 45)", "TEXTURES19")
	u.shop.problem = nil
	u.press("down")
	u.requireSees("Results (40 of 45)")
	u.requireHides("no connection")
}

func TestQuestionsTellWhatIsLost(t *testing.T) {
	u := newUserWith(t, "pack")
	u.addByHand("pack", "mods/mine.jar")
	u.openInstance()
	u.press("tab", "delete")
	u.requireSees("Elo cannot download this file again.")
}

func TestMigrationTellsWhetherItRemovesAddons(t *testing.T) {
	u := newUserWith(t, "pack")
	u.do(u.app.run.work.begin(u.app.run.install(addon.Order{Instance: "pack", Addon: "sodium"})))
	u.press("enter")
	u.shop.isOutdated = true
	questions := map[addonPolicy]string{}
	for _, policy := range []addonPolicy{migrateAddons, migrateAndRemove} {
		message := u.app.run.work.begin(u.app.run.changeVersion("pack", "1.21.4", policy))()
		ask, isQuestion := message.(asked)
		if !isQuestion {
			t.Fatalf("got %+v", message)
		}
		questions[policy] = ask.question
	}
	want := u.app.options.Messages.Migration.ConfirmMigrationAndRemoval("pack", "1.21.4")
	if !strings.Contains(questions[migrateAndRemove], want) || strings.Contains(questions[migrateAddons], want) {
		t.Errorf("questions are %+v", questions)
	}
}

func TestDoubleClickUsesTheRowUnderTheMouse(t *testing.T) {
	u := newUserWith(t, "aaa", "bbb", "ccc")
	u.press("enter")
	place := u.placeOf("bbb")
	click := tea.MouseClickMsg{X: place.X, Y: place.Y, Button: tea.MouseLeft}
	u.send(click)
	u.send(tea.MouseWheelMsg{X: place.X, Y: place.Y, Button: tea.MouseWheelDown})
	u.send(click)
	if u.app.opened != "bbb" {
		t.Errorf("opened %q", u.app.opened)
	}
}

func TestCleanupTellsWhatStays(t *testing.T) {
	u := newUserWith(t, "pack")
	u.do(u.app.run.work.begin(u.app.run.install(addon.Order{Instance: "pack", Addon: "sodium"})))
	u.press("enter")
	u.openInstance()
	u.press("tab", "delete")
	u.clickOn("Only this one")
	u.requireSees("It came with another addon")
	if err := os.WriteFile(u.path("pack", "mods/api.jar"), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	u.do(u.app.run.work.begin(u.app.run.cleanUp("pack")))
	u.requireHides("There is nothing to remove")
	u.requireSees("API")
	u.requireFile("pack", "mods/api.jar", true)
}

func TestFailedOperationShowsItsAdvice(t *testing.T) {
	u := newUserWith(t)
	u.send(failed{problem: errors.New("disk is gone"), advice: "backup in here"})
	u.requireSees("disk is gone", "backup in here")
}

func TestSelectionFollowsTheAddon(t *testing.T) {
	u := newUserWith(t, "pack")
	u.addByHand("pack", "mods/mine.jar")
	u.openInstance()
	u.press("tab")
	u.addByHand("pack", "mods/another.jar")
	u.send(tea.FocusMsg{})
	if selected, _ := u.app.opening.selected(); selected.File.Name != "mine.jar" {
		t.Errorf("selected %q", selected.File.Name)
	}
}

func TestActivationCanDeleteWhatIsInTheWay(t *testing.T) {
	u := newUserWith(t, "pack")
	mine := filepath.Join(u.minecraft, "mods", "mine.jar")
	if err := errorsOf(os.Mkdir(filepath.Dir(mine), 0o755), os.WriteFile(mine, nil, 0o644)); err != nil {
		t.Fatal(err)
	}
	u.press("enter", "a", "tab", "enter")
	u.requireSees("deleted forever", filepath.Join("mods"))
	u.press("enter")
	if _, err := os.Stat(mine); err != nil || u.active() != "" {
		t.Fatalf("Cancel must have the focus: %v", err)
	}
	u.press("a", "tab", "enter")
	u.clickOn("Delete mine")
	if u.active() != "pack" {
		t.Error("the instance is not active")
	}
	if _, err := os.Stat(filepath.Dir(mine) + ".bak"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a backup was kept: %v", err)
	}
}

func TestActivationWithNothingInTheWayHasOneAnswer(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("enter", "a")
	if strings.Contains(u.screen(), "Delete mine") {
		t.Errorf("offers to delete nothing:\n%s", u.screen())
	}
}
