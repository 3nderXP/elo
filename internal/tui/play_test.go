package tui

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/launcher"
)

// computer has the launchers that a test installs.
type computer struct {
	installed []launcher.Launcher
	opened    []string
	failure   error
}

func (c *computer) Installed(string) []launcher.Launcher { return c.installed }

func (c *computer) Find(text string) (launcher.Launcher, error) {
	index := slices.IndexFunc(c.installed, func(found launcher.Launcher) bool { return found.Path == text })
	if index < 0 {
		return launcher.Launcher{}, launcher.NotFoundError{Text: text}
	}
	return c.installed[index], nil
}

func (c *computer) Open(chosen launcher.Launcher) error {
	c.opened = append(c.opened, chosen.Name)
	return c.failure
}

var (
	legacy   = launcher.Launcher{Name: "Legacy Launcher", Path: "/bin/legacy"}
	official = launcher.Launcher{Name: "Minecraft Launcher", Path: "/bin/official"}
)

func (u *user) mustShow(texts ...string) {
	u.Helper()
	screen := strings.Join(strings.Fields(u.screen()), " ")
	for _, text := range texts {
		if !strings.Contains(screen, text) {
			u.Fatalf("%q is not on the screen:\n%s", text, u.screen())
		}
	}
}

func TestPlayActivatesAndOpensTheLauncher(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.computer.installed = []launcher.Launcher{legacy}
	u.press("enter", "p")
	u.mustShow("Activate 'first'?", "Then Legacy Launcher opens")
	if len(u.computer.opened) > 0 {
		t.Fatal("the launcher opened before the answer")
	}
	u.press("enter")
	u.mustShow("Legacy Launcher is open", "Minecraft 1.21.1 with Fabric")
	if u.active() != "first" || len(u.computer.opened) != 1 {
		t.Errorf("active: %q, opened: %v", u.active(), u.computer.opened)
	}

	u.press("enter", "p")
	u.mustShow("Legacy Launcher is open")
	if len(u.computer.opened) != 2 {
		t.Error("an active instance asked again before opening the launcher")
	}
}

func TestPlayAsksForTheLauncherOnlyOnce(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{legacy, official}
	u.press("enter", "p")
	u.mustShow("Which launcher do you use?", "Legacy Launcher", "Minecraft Launcher", "Another program")
	u.press("down", "enter")
	u.mustShow("Then Minecraft Launcher opens")
	u.press("enter", "enter", "p")
	if !slices.Equal(u.computer.opened, []string{official.Name, official.Name}) {
		t.Errorf("opened: %v", u.computer.opened)
	}
}

func TestPlayWithoutAKnownLauncherAsksForAProgram(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("enter", "p")
	u.mustShow("Elo found no Minecraft launcher")
	u.write("/bin/mine")
	accept := func() {
		u.press("enter")
		for range 3 {
			if strings.Contains(u.screen(), "Launcher not found") || strings.Contains(u.screen(), "Activate 'first'?") {
				return
			}
			u.press("enter")
		}
	}
	accept()
	u.mustShow("Launcher not found: /bin/mine")
	if u.active() != "" {
		t.Error("a mistake in the launcher activated the instance")
	}
	u.computer.installed = []launcher.Launcher{{Name: "mine", Path: "/bin/mine"}}
	accept()
	u.mustShow("Then mine opens")
}

func TestALauncherThatFailsLeavesTheInstanceActive(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed, u.computer.failure = []launcher.Launcher{legacy}, errors.New("exit status 1")
	u.press("enter", "p", "enter")
	u.mustShow("Legacy Launcher did not open: exit status 1", "The instance is active")
	if u.active() != "first" {
		t.Errorf("active: %q", u.active())
	}
}

func TestTheSettingsChangeTheLauncher(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{legacy, official}
	u.do(u.app.load())
	u.do(u.app.settings.pages[3].content.(*statusPage).choose(launcherButton).operation)
	u.mustShow("Which launcher do you use?")
	u.press("down", "enter")
	u.mustShow("Play now opens Minecraft Launcher")
	if usual, isKnown := u.core.Launchers.Usual(); !isKnown || usual != official {
		t.Errorf("got %v, %v", usual, isKnown)
	}
}
