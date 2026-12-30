//go:build unix

package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/update"
)

var (
	kitty   = update.Terminal{ID: "kitty", Label: "Kitty", Command: "/usr/bin/kitty", Mode: update.Direct}
	konsole = update.Terminal{ID: "konsole", Label: "Konsole", Command: "/usr/bin/konsole", Mode: update.AfterE}
	unknown = update.Terminal{ID: update.CustomTerminal, Label: "mine", Command: "/opt/mine", Mode: update.AfterE, IsGuess: true}
)

// fakeDesktop opens windows only in the modes that work.
type fakeDesktop struct {
	installed []update.Terminal
	works     []update.LaunchMode
	// tried has the last terminal of a test.
	tried update.Terminal
}

func (d *fakeDesktop) FindTerminal(command string) (update.Terminal, bool) {
	for _, terminal := range append([]update.Terminal{unknown}, d.installed...) {
		if terminal.Label == command {
			return terminal, true
		}
	}
	return update.Terminal{}, false
}
func (d *fakeDesktop) Terminals() []update.Terminal { return slices.Clone(d.installed) }
func (d *fakeDesktop) Has(terminal update.Terminal) bool {
	return terminal.Command == unknown.Command ||
		slices.ContainsFunc(d.installed, func(found update.Terminal) bool { return found.Command == terminal.Command })
}
func (d *fakeDesktop) CanHideTitleBar(update.Terminal) bool { return true }
func (d *fakeDesktop) WaysToOpen(terminal update.Terminal) []update.Terminal {
	return []update.Terminal{terminal, terminal.In(update.AfterDashes), terminal.In(update.Direct)}
}
func (d *fakeDesktop) Open(terminal update.Terminal, program string) (<-chan error, error) {
	d.tried = terminal
	ended := make(chan error, 1)
	if !slices.Contains(d.works, terminal.Mode) {
		ended <- errors.New("unknown option")
		return ended, nil
	}
	// The program leaves this file when somebody can see it.
	return ended, os.WriteFile(filepath.Join(filepath.Dir(program), "opened"), nil, 0o600)
}
func (d *fakeDesktop) Place(terminal update.Terminal) (update.Shortcut, error) {
	return update.Shortcut{IsEnabled: true, Terminal: terminal, Path: "menu"}, nil
}
func (*fakeDesktop) Create(update.Shortcut, update.Installation, string) error { return nil }
func (*fakeDesktop) Remove(update.Shortcut) error                              { return nil }
func (*fakeDesktop) AddCommands(string) (bool, error)                          { return false, nil }
func (*fakeDesktop) RemoveCommands(string) error                               { return nil }

func newShortcutUser(t *testing.T) (*installedUser, *fakeDesktop) {
	t.Helper()
	u, desktop := newInstalledUser(t), &fakeDesktop{installed: []update.Terminal{kitty, konsole}}
	u.desktop, u.isPiped = desktop, true
	return u, desktop
}

func (u *installedUser) requireSays(t *testing.T, want string, args ...string) {
	t.Helper()
	got := u.run(args...)
	if got.code != exitOK || !strings.Contains(got.stdout+got.stderr, want) {
		t.Errorf("%v: got %+v, want %q", args, got, want)
	}
}

func (u *installedUser) terminal(t *testing.T) update.Terminal {
	t.Helper()
	installed, err := update.Locate(u.program)
	if err != nil {
		t.Fatal(err)
	}
	shortcut, err := installed.Shortcut()
	if err != nil {
		t.Fatal(err)
	}
	return shortcut.Terminal
}

func TestShortcutIsChosenShownAndRemoved(t *testing.T) {
	u, _ := newShortcutUser(t)
	u.requireSays(t, "There is no shortcut", "shortcut")
	u.requireSays(t, "The shortcut opens Elo in Konsole.", "shortcut", "set", "Konsole")
	u.requireSays(t, "The shortcut opens Elo in Konsole.", "shortcut")
	list := "  Kitty                  /usr/bin/kitty\n* Konsole                /usr/bin/konsole\n"
	if got, want := u.run("shortcut", "list"), (result{stdout: list}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	u.requireSays(t, "The shortcut was removed", "shortcut", "remove")
	u.requireSays(t, "There is no shortcut", "shortcut")
}

func TestShortcutProblemsSayWhatToDo(t *testing.T) {
	u, desktop := newShortcutUser(t)
	for want, args := range map[string][]string{
		"error: Terminal not found: nope. Check the command, or see the ones that Elo found with: elo shortcut list\n": {"shortcut", "set", "nope"},
		"error: Missing argument: <terminal>\n": {"shortcut", "set"},
		"error: There is no shortcut. Elo opens by typing elo in a terminal. To choose another one, run: elo shortcut set <terminal>\n": {"shortcut", "test"},
	} {
		if got := u.run(args...); got.code != exitFailure || got.stderr != want {
			t.Errorf("%v: got %+v, want %q", args, got, want)
		}
	}
	u.run("shortcut", "set", "Kitty")
	if got := u.run("shortcut", "test"); got.code != exitFailure || !strings.Contains(got.stderr, "Only you can say") {
		t.Errorf("without a terminal: %+v", got)
	}
	desktop.installed = []update.Terminal{konsole}
	u.requireSays(t, "warning: The terminal of the shortcut is not installed anymore: kitty. To choose another one, run: elo shortcut set <terminal>\n", "shortcut")
}

func TestUnknownTerminalIsTested(t *testing.T) {
	tests := map[string]struct {
		works  []update.LaunchMode
		answer string
		want   update.LaunchMode
		says   string
	}{
		"the guess works":       {[]update.LaunchMode{update.AfterE}, "y\n", update.AfterE, "The shortcut opens Elo in mine."},
		"another way works":     {[]update.LaunchMode{update.Direct}, "y\n", update.Direct, "The shortcut opens Elo in mine."},
		"the user saw nothing":  {[]update.LaunchMode{update.AfterE, update.AfterDashes}, "n\ny\n", update.AfterDashes, "The shortcut opens Elo in mine."},
		"no way works":          {nil, "y\n", update.ByHand, "there you type elo"},
		"the user never saw it": {[]update.LaunchMode{update.AfterE}, "n\n", update.ByHand, "there you type elo"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			u, desktop := newShortcutUser(t)
			desktop.works, u.answer = test.works, test.answer
			u.requireSays(t, test.says, "shortcut", "set", "mine")
			if saved := u.terminal(t); saved.Command != unknown.Command || saved.Mode != test.want {
				t.Errorf("saved %+v", saved)
			}
			if left, _ := filepath.Glob(filepath.Join(filepath.Dir(u.program), "..", "..", ".trial-*")); len(left) > 0 {
				t.Errorf("left %v", left)
			}
		})
	}
}

func TestUnknownTerminalIsSavedWithoutSomebodyToTest(t *testing.T) {
	u, _ := newShortcutUser(t)
	u.requireSays(t, "it may not open. To check that it opens, run: elo shortcut test", "shortcut", "set", "mine")
	if saved := u.terminal(t); saved.Command != unknown.Command {
		t.Errorf("saved %+v", saved)
	}
}

func TestTestOfTheShortcutFixesIt(t *testing.T) {
	u, desktop := newShortcutUser(t)
	u.run("shortcut", "set", "Konsole")
	desktop.works, u.answer = []update.LaunchMode{update.Direct}, "y\n"
	u.requireSays(t, "Did a window of Konsole open", "shortcut", "test")
	if saved := u.terminal(t); saved.Command != konsole.Command || saved.Mode != update.Direct {
		t.Errorf("saved %+v", saved)
	}
}

func TestLaunchOpensAnotherTerminalWhenTheChosenOneIsGone(t *testing.T) {
	u, desktop := newShortcutUser(t)
	u.run("shortcut", "set", "Kitty")
	if got := u.run("launch"); got.code != exitOK || u.opened.Command != kitty.Command {
		t.Errorf("opened %+v: %+v", u.opened, got)
	}
	desktop.installed = []update.Terminal{konsole}
	if got := u.run("launch"); got.code != exitOK || u.opened.Command != konsole.Command {
		t.Errorf("opened %+v: %+v", u.opened, got)
	}
	desktop.installed = nil
	if got := u.run("launch"); got.code != exitFailure || !strings.Contains(got.stderr, "Terminal not found: /usr/bin/kitty") {
		t.Errorf("got %+v", got)
	}
}

func TestLaunchFollowsTheChoiceAboutTheTitleBar(t *testing.T) {
	u, desktop := newShortcutUser(t)
	u.home = storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(u.home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	u.run("shortcut", "set", "Kitty")
	if got := u.run("launch"); got.code != exitOK || !u.opened.HidesTitleBar {
		t.Errorf("never chosen: opened %+v: %+v", u.opened, got)
	}
	if err := settings.SetPreferences(u.home, settings.Preferences{TitleBar: true}); err != nil {
		t.Fatal(err)
	}
	if got := u.run("launch"); got.code != exitOK || u.opened.HidesTitleBar {
		t.Errorf("chosen: opened %+v: %+v", u.opened, got)
	}
	desktop.works, u.answer = []update.LaunchMode{update.Direct}, "y\n"
	u.run("shortcut", "test")
	if desktop.tried.HidesTitleBar {
		t.Error("the test does not open what the shortcut opens")
	}
}

func TestShortcutNeedsAnInstallation(t *testing.T) {
	u, _ := newShortcutUser(t)
	u.program = filepath.Join(t.TempDir(), "elo")
	if err := os.WriteFile(u.program, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"shortcut"}, {"shortcut", "list"}, {"shortcut", "set", "Kitty"}, {"shortcut", "test"}, {"shortcut", "remove"}} {
		if got := u.run(args...); got.code != exitFailure || !strings.Contains(got.stderr, "did not come from the installer") {
			t.Errorf("%v: got %+v", args, got)
		}
	}
}
