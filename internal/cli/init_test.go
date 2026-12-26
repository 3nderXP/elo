package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/storage"
)

func TestInstancesArePreparedBeforeThereIsMinecraft(t *testing.T) {
	s := session{language: i18n.English, home: storage.Home(filepath.Join(t.TempDir(), "elo"))}
	if got := s.mustRun(t, "init", "--without-minecraft"); !strings.Contains(got, "without Minecraft for now") {
		t.Errorf("got %q", got)
	}
	s.mustRun(t, "instances", "create", "alpha")
	for _, args := range [][]string{{"instances", "activate", "alpha"}, {"status"}, {"instances", "capture", "beta"}, {"files"}} {
		if got := s.run(args...); got.code != exitFailure || !strings.Contains(got.stderr, "does not know where your Minecraft is") {
			t.Errorf("%v: got %+v", args, got)
		}
	}
	if got := s.run("init", "--without-minecraft"); !strings.Contains(got.stderr, "already initialized") {
		t.Errorf("got %+v", got)
	}
	s.mustRun(t, "instances", "remove", "alpha", "--yes")

	s.mustRun(t, "init", "--minecraft-path", t.TempDir())
	s.mustRun(t, "status")
	if got := s.run("init", "--minecraft-path", t.TempDir()); !strings.Contains(got.stderr, "already initialized") {
		t.Errorf("got %+v", got)
	}
}

func TestInitRefusesBothAnswers(t *testing.T) {
	s := session{language: i18n.English, home: storage.Home(filepath.Join(t.TempDir(), "elo"))}
	if got := s.run("init", "--minecraft-path", t.TempDir(), "--without-minecraft"); !strings.Contains(got.stderr, "not both") {
		t.Errorf("got %+v", got)
	}
}
