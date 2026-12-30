package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
)

func (u *user) addByHand(name, file string, needed ...string) {
	u.Helper()
	if err := os.WriteFile(u.path(name, file), []byte(contentOf(file, needed...)), 0o644); err != nil {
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

func TestTargetRemovedOutsideKeepsAValidButton(t *testing.T) {
	u := newUserWith(t, "pack")
	u.shop.publishPack(t, "a.jar")
	u.openSearch()
	u.choose(kindTab, modpackTab)
	if !u.offers(addModpackButton) {
		t.Fatalf("does not offer to add the modpack:\n%s", u.screen())
	}
	u.app.focusOn(spot{id: addModpackButton})
	if err := u.core.Library.Remove("pack"); err != nil {
		t.Fatal(err)
	}
	u.send(tea.FocusMsg{})
	if _, isThere := u.find(u.app.focus); !isThere || u.offers(addModpackButton) {
		t.Errorf("%v has the focus:\n%s", u.app.focus, u.screen())
	}
	u.use(fromPackButton)
	u.requireSees("Continue")
}

// waiting returns what the last changes asked for, without running it.
func (u *user) waiting() tea.Cmd { return tea.Batch(u.app.takeCommands()...) }

func TestOnlyTheLastLoadCounts(t *testing.T) {
	u := newUserWith(t, "big", "small")
	u.app.load()
	older := u.waiting()
	u.app.openInstance("big", "")
	big := u.waiting()
	u.app.openInstance("small", "")
	small := u.waiting()
	u.do(small)
	u.do(big)
	u.do(older)
	if u.app.workshop.opened.Name != "small" {
		t.Errorf("the page shows %q", u.app.workshop.opened.Name)
	}
	u.requirePage("Instances › small")
}

func TestNothingActsOnThePreviousInstance(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.press("2", "o")
	u.app.openInstance("second", "")
	u.waiting()
	u.press("enter", "a", "p", "delete")
	if u.app.overlay != nil || u.active() != "" {
		t.Errorf("something happened to an instance:\n%s", u.screen())
	}
}

func TestModpackDownloadCanBeCancelled(t *testing.T) {
	for _, key := range []string{"esc", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			u := newUserWith(t)
			u.shop.publishPack(t, "a.jar")
			u.press("3")
			u.choose(kindTab, modpackTab)
			u.use(fromPackButton)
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
	u.askToImportThePack()
	u.press("ctrl+c")
	u.app.run.work.end()
	u.requireNoLeftovers()
}

// Nobody reads the messages of the operation after the interface closes.
func TestLeavingWaitsForWhatJustStarted(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.useAt(resultRow, 1)
	u.use(installButton)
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
	first := u.app.search.open(browseRequested{})
	second := u.app.search.search()
	u.do(second)
	u.do(first)
	if found := len(u.app.search.results); found != 2 {
		t.Errorf("%d results, want 2", found)
	}
}

func TestFailedPageKeepsTheResults(t *testing.T) {
	u := newUserWith(t)
	for i := range 45 {
		u.shop.publish(addon.ResourcePack, fmt.Sprintf("textures%02d", i), fmt.Sprintf("textures%02d.zip", i))
	}
	u.press("3")
	u.choose(kindTab, resourcePackTab)
	u.choose(resultRow, 0)
	u.shop.problem = errors.New("no connection")
	u.press("pgdown", "pgdown")
	u.requireSees("no connection", "TEXTURES19")
	u.shop.problem = nil
	u.press("down")
	u.requireHides("no connection")
	if found := len(u.app.search.results); found != 40 {
		t.Errorf("%d results, want 40", found)
	}
}

func TestQuestionsTellWhatIsLost(t *testing.T) {
	u := newUserWith(t, "pack")
	u.addByHand("pack", "mods/mine.jar")
	u.openInstance()
	u.press("delete")
	u.requireReads("Elo cannot download this file again.")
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
	u.press("2")
	place := u.placeOf("bbb")
	click := tea.MouseClickMsg{X: place.X, Y: place.Y, Button: tea.MouseLeft}
	u.send(click)
	u.send(tea.MouseWheelMsg{X: place.X, Y: place.Y, Button: tea.MouseWheelDown})
	u.send(click)
	u.requirePage("Instances › bbb")
}

func TestCleanupTellsWhatStays(t *testing.T) {
	u := newUserWith(t, "pack")
	u.do(u.app.run.work.begin(u.app.run.install(addon.Order{Instance: "pack", Addon: "sodium"})))
	u.press("enter")
	u.openInstance()
	u.choose(addonRow, 1)
	u.press("delete")
	u.use(anotherButton)
	u.requireSees("nothing uses it")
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
	u.addByHand("pack", "mods/another.jar")
	u.send(tea.FocusMsg{})
	if selected, _ := u.app.workshop.selected(); selected.File.Name != "mine.jar" {
		t.Errorf("selected %q", selected.File.Name)
	}
}

func TestActivationCanDeleteWhatIsInTheWay(t *testing.T) {
	u := newUserWith(t, "pack")
	mine := filepath.Join(u.minecraft, "mods", "mine.jar")
	if err := errorsOf(os.Mkdir(filepath.Dir(mine), 0o755), os.WriteFile(mine, nil, 0o644)); err != nil {
		t.Fatal(err)
	}
	u.press("2", "a", "tab", "enter")
	u.requireReads("deleted forever")
	u.requireReads(filepath.Dir(mine))
	u.press("enter")
	if _, err := os.Stat(mine); err != nil || u.active() != "" {
		t.Fatalf("Cancel must have the focus: %v", err)
	}
	u.press("a", "tab", "enter")
	u.use(acceptButton)
	if u.active() != "pack" {
		t.Error("the instance is not active")
	}
	if _, err := os.Stat(filepath.Dir(mine) + ".bak"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a backup was kept: %v", err)
	}
}

func TestActivationWithNothingInTheWayHasOneAnswer(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("2", "a")
	if u.offers(anotherButton) {
		t.Errorf("offers to delete nothing:\n%s", u.screen())
	}
}
