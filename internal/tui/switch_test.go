package tui

import (
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTurnAnAddonOffAndOn(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "sodium")
	u.openInstance()
	u.choose(addonRow, 0)
	u.use(turnButton)
	u.requireReads("Turn off API?", "so they are turned off too: SODIUM", "may lose the blocks and items")
	u.press("esc")
	u.requireFile("pack", "mods/api.jar", true)

	u.use(turnButton)
	u.use(acceptButton)
	u.requireSees("Turned off: API", "○ off", "You turned it off.", "● Turn on")
	u.requireFile("pack", "mods/api.jar", false)
	u.requireFile("pack", "mods/api.jar.disabled", true)
	u.requireFile("pack", "mods/sodium.jar.disabled", true)

	u.choose(addonRow, 1)
	u.use(turnButton)
	u.requireSees("Turn on SODIUM?", "API 1.0 · turn on")
	u.use(acceptButton)
	u.requireSees("Turned on: SODIUM", "○ Turn off")
	u.requireFile("pack", "mods/api.jar", true)
	u.requireFile("pack", "mods/sodium.jar", true)

	u.useMore("Undo last change")
	u.requireSees("turned on SODIUM")
	u.press("enter")
	u.requireFile("pack", "mods/sodium.jar", false)
}

func TestVersionChangeTurnsOffWhatDoesNotWork(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	u.shop.isOutdated = true
	u.do(u.app.run.work.begin(u.app.run.changeVersion("pack", "26.4", migrateAddons)))
	u.requireReads("These do not work in 26.4, so they are turned off.")
	u.use(acceptButton)
	u.requireFile("pack", "mods/api.jar", false)
	u.openInstance()
	u.requireSees("○ off", "It does not work in Minecraft", "26.4. It comes back by itself in")

	u.use(turnButton)
	u.requireReads("These have no version for your Minecraft")
	u.press("esc")

	u.shop.isOutdated = false
	u.do(u.app.run.work.begin(u.app.run.changeVersion("pack", "1.21.1", migrateAddons)))
	u.requireSees("TURN ON (1)")
	u.use(acceptButton)
	u.requireFile("pack", "mods/api.jar", true)
}

func TestTurningOffIsWrittenInASmallTerminal(t *testing.T) {
	u := newUserWith(t, "pack")
	u.install("pack", "api")
	u.openInstance()
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 136, Height: 34}} {
		u.send(size)
		u.requireSees("○ Turn off", "✕ Remove")
	}
}

func TestWhatIsOffSolvesAProblemByBeingTurnedOn(t *testing.T) {
	u := newUserWith(t, "pack")
	u.addByHand("pack", "mods/api.jar")
	u.addByHand("pack", "mods/user.jar", "api")
	if err := os.Rename(u.path("pack", "mods/api.jar"), u.path("pack", "mods/api.jar.disabled")); err != nil {
		t.Fatal(err)
	}
	u.openInstance()
	u.useMore("Check for problems")
	u.requireSees("which is off.", "Turn on api", "● Turn on")
	u.use(fixButton)
	u.use(acceptButton)
	u.requireFile("pack", "mods/api.jar", true)
}
