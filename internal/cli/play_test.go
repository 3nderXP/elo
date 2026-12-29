package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/platform"
)

// computer has the launchers that a test installs.
type computer struct {
	installed []launcher.Launcher
	opened    *[]string
	// started has the games that Elo asked for.
	started *[]string
	// hides is true while the sandbox of the launchers does not show the instances to them.
	hides *bool
}

func newComputer(names ...string) computer {
	created := computer{opened: new([]string), started: new([]string), hides: new(bool)}
	for _, name := range names {
		created.installed = append(created.installed, launcher.Launcher{Name: name, Path: "/bin/" + name})
	}
	return created
}

func (c computer) Installed() []launcher.Launcher { return slices.Clone(c.installed) }

func (c computer) Folders() []launcher.Folder { return nil }

func (c computer) Find(text string) (launcher.Launcher, error) {
	index := slices.IndexFunc(c.installed, func(found launcher.Launcher) bool { return found.Path == text || found.Name == text })
	if index < 0 {
		return launcher.Launcher{}, launcher.NotFoundError{Text: text}
	}
	return c.installed[index], nil
}

func (c computer) Open(chosen launcher.Launcher) error {
	*c.opened = append(*c.opened, chosen.Name)
	return nil
}

func (c computer) Shows(launcher.Launcher, launcher.Game, string) bool { return true }

func (c computer) Start(_ launcher.Launcher, game launcher.Game) error {
	*c.started = append(*c.started, game.Name)
	return nil
}

func (c computer) MissingPermission(chosen launcher.Launcher, folder string) launcher.Permission {
	if !*c.hides {
		return launcher.Permission{}
	}
	return launcher.Permission{Launcher: chosen, Folder: folder, Command: "flatpak override " + chosen.Name}
}

func (c computer) Grant(launcher.Permission) error {
	*c.hides = false
	return nil
}

func (s session) launchers() launcher.Manager {
	return launcher.NewManager(s.home, s.computer, platform.Files{})
}

func TestPlayActivatesAndOpensTheLauncher(t *testing.T) {
	s := newSession(t)
	s.computer = newComputer("legacy")
	s.mustRun(t, "instances", "create", "alpha", "--version", "1.21.1", "--loader", "neoforge")
	got := s.mustRun(t, "instances", "play", "alpha", "--yes")
	for _, want := range []string{"Active instance: alpha", "Play opens legacy, and you start the game there", "Minecraft 1.21.1 with NeoForge"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in %q", want, got)
		}
	}
	if !slices.Equal(*s.computer.opened, []string{"legacy"}) {
		t.Errorf("opened: %v", *s.computer.opened)
	}
}

func TestPlayStartsTheGameWhenTheLauncherCan(t *testing.T) {
	const soon, direct = "Next time, if this launcher already has that version, the game starts by itself", "Play opens legacy, which starts Minecraft 1.21.1 by itself"
	s := newSession(t)
	s.computer = newComputer("legacy")
	s.computer.installed[0].StartsGame = true
	s.mustRun(t, "instances", "create", "alpha", "--version", "1.21.1")
	if got := s.mustRun(t, "instances", "play", "alpha", "--yes"); !strings.Contains(got, soon) || strings.Contains(got, direct) {
		t.Errorf("without the version: %q", got)
	}
	version := filepath.Join(s.minecraft(t), "versions", "1.21.1", "1.21.1.json")
	if err := errors.Join(os.MkdirAll(filepath.Dir(version), 0o755), os.WriteFile(version, []byte(`{"id":"1.21.1"}`), 0o600)); err != nil {
		t.Fatal(err)
	}
	if got := s.mustRun(t, "instances", "play", "alpha", "--yes"); !strings.Contains(got, direct) || strings.Contains(got, soon) {
		t.Errorf("with the version: %q", got)
	}
	if len(*s.computer.opened) != 1 || !slices.Equal(*s.computer.started, []string{"1.21.1"}) {
		t.Errorf("opened: %v, started: %v", *s.computer.opened, *s.computer.started)
	}
}

func TestPlayRemembersTheLauncher(t *testing.T) {
	s := newSessionWithInstances(t)
	s.computer = newComputer("first", "second")
	if got := s.run("instances", "play", "alpha", "--yes"); got.code != exitFailure || !strings.Contains(got.stderr, "--launcher") {
		t.Errorf("got %+v, want an explanation of --launcher", got)
	}
	s.answer = "2\n"
	if got := s.run("instances", "play", "alpha", "--yes"); got.code != exitOK || !strings.Contains(got.stderr, "2) second") {
		t.Errorf("got %+v, want a question", got)
	}
	s.answer = ""
	s.mustRun(t, "instances", "play", "alpha", "--yes")
	s.mustRun(t, "instances", "play", "alpha", "--yes", "--launcher", "first")
	s.mustRun(t, "instances", "play", "alpha", "--yes")
	if want := []string{"second", "second", "first", "first"}; !slices.Equal(*s.computer.opened, want) {
		t.Errorf("opened: %v, want %v", *s.computer.opened, want)
	}
}

func TestAMistakeInPlayChangesNothing(t *testing.T) {
	s := newSessionWithInstances(t)
	s.computer = newComputer("legacy")
	for _, args := range [][]string{
		{"instances", "play", "alpha", "--yes", "--launcher", "typo"},
		{"instances", "play", "missing", "--yes"},
	} {
		if got := s.run(args...); got.code != exitFailure {
			t.Errorf("%v: got %+v", args, got)
		}
	}
	if status := s.mustRun(t, "status"); strings.Contains(status, "Active instance: alpha") || len(*s.computer.opened) > 0 {
		t.Errorf("something changed: %s, %v", status, *s.computer.opened)
	}
}

func TestPlayNeverChangesAPermissionWithoutAnAnswer(t *testing.T) {
	for name, test := range map[string]struct {
		answer string
		flags  []string
		opens  bool
	}{
		"yes is not enough": {answer: "y\ny\n", flags: []string{"--yes"}},
		"nobody to ask":     {},
		"refused":           {answer: "n\n"},
		"accepted":          {answer: "y\ny\n", opens: true},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSessionWithInstances(t)
			s.computer, s.answer = newComputer("legacy"), test.answer
			*s.computer.hides = true
			got := s.run(append([]string{"instances", "play", "alpha"}, test.flags...)...)
			if opened := len(*s.computer.opened) == 1; opened != test.opens || *s.computer.hides == test.opens {
				t.Errorf("opened: %v, hidden: %v, got %+v", *s.computer.opened, *s.computer.hides, got)
			}
			if !strings.Contains(got.stderr, "flatpak override legacy") {
				t.Errorf("the command is not in %q", got.stderr)
			}
			if !test.opens && strings.Contains(s.mustRun(t, "status"), "Active instance: alpha") {
				t.Error("the instance was activated without a launcher that sees it")
			}
		})
	}
}
