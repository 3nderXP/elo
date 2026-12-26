package cli

import (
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
}

func newComputer(names ...string) computer {
	created := computer{opened: new([]string)}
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

func (s session) launchers() launcher.Manager {
	return launcher.NewManager(s.home, s.computer, platform.Files{})
}

func TestPlayActivatesAndOpensTheLauncher(t *testing.T) {
	s := newSession(t)
	s.computer = newComputer("legacy")
	s.mustRun(t, "instances", "create", "alpha", "--version", "1.21.1", "--loader", "neoforge")
	got := s.mustRun(t, "instances", "play", "alpha", "--yes")
	for _, want := range []string{"Active instance: alpha", "legacy is open", "Minecraft 1.21.1 with NeoForge"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in %q", want, got)
		}
	}
	if !slices.Equal(*s.computer.opened, []string{"legacy"}) {
		t.Errorf("opened: %v", *s.computer.opened)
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
