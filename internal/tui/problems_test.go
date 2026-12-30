package tui

import (
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
)

// newUserWithProblems has two addons that need something that nobody has, and one that works.
func newUserWithProblems(t *testing.T) *user {
	t.Helper()
	u := newUserWith(t, "pack")
	u.addByHand("pack", "mods/first.jar", "gone")
	u.addByHand("pack", "mods/second.jar", "gone")
	u.addByHand("pack", "mods/good.jar")
	u.openInstance()
	u.useMore("Check for problems")
	u.requireSees("Problems found: 2", "All of them")
	return u
}

func TestAProblemCanBeTurnedOffOrRemoved(t *testing.T) {
	u := newUserWithProblems(t)
	u.requireSees("○ Turn off first.jar", "✕ Remove first.jar")
	u.use(turnButton)
	u.press("esc")
	u.requireSees("Problems found: 2")
	u.requireFile("pack", "mods/first.jar", true)

	u.use(turnButton)
	u.use(acceptButton)
	u.requireFile("pack", "mods/first.jar.disabled", true)
	u.requireSees("Problems found: 1", "✕ Remove second.jar")
	u.requireHides("All of them")

	u.use(removeButton)
	u.use(acceptButton)
	u.requireFile("pack", "mods/second.jar", false)
	u.requireSees("There are no more problems.")
	u.requireHides("Problems found")
	u.requireFile("pack", "mods/good.jar", true)
}

func TestSeveralProblemsLeaveWithOneQuestion(t *testing.T) {
	u := newUserWithProblems(t)
	u.useAt(listingRow, 0)
	u.requireSees("○ Turn off 2", "✕ Remove 2")
	u.use(removeButton)
	u.requireReads("Remove first.jar, second.jar?", "Elo cannot download these files again")
	u.use(acceptButton)
	u.requireFile("pack", "mods/first.jar", false)
	u.requireFile("pack", "mods/second.jar", false)

	u.useMore("Undo last change")
	u.press("enter")
	u.requireFile("pack", "mods/first.jar", true)
	u.requireFile("pack", "mods/second.jar", true)
}

func TestSeveralProblemsAreTurnedOffTogether(t *testing.T) {
	u := newUserWithProblems(t)
	u.useAt(listingRow, 1)
	u.useAt(listingRow, 2)
	u.use(turnButton)
	u.requireReads("Turn off first.jar, second.jar?")
	u.use(acceptButton)
	u.requireFile("pack", "mods/first.jar.disabled", true)
	u.requireFile("pack", "mods/second.jar.disabled", true)
	u.requireSees("There are no more problems.")
}

func TestProblemsAreSolvedWithTheMouseInASmallTerminal(t *testing.T) {
	u := newUserWithProblems(t)
	u.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	mark, found := u.find(spot{markBox, 1})
	if !found {
		t.Fatalf("there is no mark:\n%s", u.screen())
	}
	u.clickAt(mark)
	u.requireSees("[✓] first.jar", "○ Turn off first.jar", "✕ Remove first.jar")
	u.clickOn("✕ Remove first.jar")
	u.clickOn("Remove")
	u.requireSees("Problems found: 1")
	u.requireFile("pack", "mods/first.jar", false)
	u.requireFile("pack", "mods/second.jar", true)
}

func TestLongNamesFitInASmallTerminal(t *testing.T) {
	u := newUserWith(t, "pack")
	u.shop.publish(addon.Mod, "library-of-everything", "library-of-everything.jar")
	u.shop.publish(addon.Mod, "applied-energistics", "applied-energistics.jar", "library-of-everything")
	u.install("pack", "applied-energistics")
	if err := os.Remove(u.path("pack", "mods/library-of-everything.jar")); err != nil {
		t.Fatal(err)
	}
	u.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	u.do(u.app.run.work.begin(u.app.run.check("pack")))
	u.press("down")
	u.requireSees("needs another mod", "↓ Install LIBRARY-OF-…", "○ Turn off APPLIED-ENE…", "✕ Remove APPLIED-ENE…")
}
