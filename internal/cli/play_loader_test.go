package cli

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/loader"
)

// fabricService has one release, or only a failure.
type fabricService struct{ failure error }

func (f fabricService) Releases(context.Context, instance.MinecraftVersion) ([]loader.Release, error) {
	return []loader.Release{{Version: "0.20.1", IsStable: true}}, f.failure
}

func (f fabricService) Prepare(_ context.Context, wanted loader.Wanted, folder string, _ func(loader.Stage)) error {
	game := string(wanted.Target.Version)
	return errors.Join(f.failure, loader.WriteVersion(folder, "fabric", []byte(`{"id":"fabric-loader-`+wanted.Release+`-`+game+`",
		"inheritsFrom":"`+game+`","mainClass":"Knot","libraries":[{"name":"net.fabricmc:fabric-loader:`+wanted.Release+`"}]}`)))
}

func (s session) publishers() loader.Publishers {
	if s.loaders == nil {
		return nil
	}
	return loader.Publishers{"fabric": s.loaders}
}

func newSessionWithFabric(t *testing.T, service fabricService) session {
	t.Helper()
	s := newSession(t)
	s.computer, s.loaders = newComputer("legacy"), service
	s.mustRun(t, "instances", "create", "alpha", "--version", "1.21.1", "--loader", "fabric")
	return s
}

func TestPlayInstallsTheLoaderThatIsMissing(t *testing.T) {
	const question = "does not have Fabric for Minecraft 1.21.1"
	for name, test := range map[string]struct {
		answer   string
		flags    []string
		installs bool
	}{
		"accepted": {answer: "y\ny\n", installs: true},
		"yes":      {flags: []string{"--yes"}, installs: true},
		"refused":  {answer: "n\ny\n"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSessionWithFabric(t, fabricService{})
			s.answer = test.answer
			got := s.run(append([]string{"instances", "play", "alpha"}, test.flags...)...)
			if got.code != exitOK || len(*s.computer.opened) != 1 {
				t.Fatalf("opened: %v, got %+v", *s.computer.opened, got)
			}
			if asked := strings.Contains(got.stderr, question); asked != (test.answer != "") {
				t.Errorf("asked: %t, in %q", asked, got.stderr)
			}
			if installed := strings.Contains(got.stdout, "Fabric for Minecraft 1.21.1 is installed"); installed != test.installs {
				t.Errorf("installed: %t, in %q", installed, got.stdout)
			}
			if !strings.Contains(got.stdout, "Minecraft 1.21.1 with Fabric") {
				t.Errorf("what to choose is not in %q", got.stdout)
			}
			s.answer = "y\n"
			if again := s.run("instances", "play", "alpha"); strings.Contains(again.stderr, question) == test.installs {
				t.Errorf("the second time: %+v", again)
			}
		})
	}
}

func TestPlayStopsWhenTheLoaderCannotBeInstalled(t *testing.T) {
	s := newSessionWithFabric(t, fabricService{failure: errors.New("no internet")})
	got := s.run("instances", "play", "alpha", "--yes")
	if got.code != exitFailure || !strings.Contains(got.stderr, "Fabric was not installed. no internet") {
		t.Errorf("got %+v", got)
	}
	if status := s.mustRun(t, "status"); strings.Contains(status, "Active instance: alpha") || len(*s.computer.opened) > 0 {
		t.Errorf("something changed: %s, %v", status, *s.computer.opened)
	}
}

func TestPlayAsksNothingAboutTheLoaderWithoutATerminal(t *testing.T) {
	s := newSessionWithFabric(t, fabricService{failure: errors.New("no internet")})
	s.mustRun(t, "instances", "activate", "alpha", "--yes")
	s.mustRun(t, "instances", "play", "alpha")
	if !slices.Equal(*s.computer.opened, []string{"legacy"}) {
		t.Errorf("opened: %v", *s.computer.opened)
	}
}

func TestPlayWarnsWhenTheLoaderDoesNotExist(t *testing.T) {
	missing := loader.NoReleaseError{Wanted: loader.Wanted{Target: instance.Target{Version: "1.21.1", Loader: "fabric"}, Release: "9.9"}}
	s := newSessionWithFabric(t, fabricService{failure: missing})
	got := s.run("instances", "play", "alpha", "--yes")
	if got.code != exitFailure || !strings.Contains(got.stderr, "There is no Fabric 9.9 for Minecraft 1.21.1.") || strings.Contains(got.stderr, "To play anyway") {
		t.Errorf("got %+v", got)
	}
	if status := s.mustRun(t, "status"); strings.Contains(status, "Active instance: alpha") || len(*s.computer.opened) > 0 {
		t.Errorf("something changed: %s, %v", status, *s.computer.opened)
	}
}
