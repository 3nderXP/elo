package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakePublisher struct{}

func (fakePublisher) Published(context.Context, []string) (map[string]string, error) { return nil, nil }

func TestExportAndImport(t *testing.T) {
	s := newSession(t)
	s.mustRun(t, "instances", "create", "first", "--version", "1.21.1", "--loader", "fabric")
	if err := os.WriteFile(filepath.Join(s.home.InstanceDirectory("first"), "mods", "own.jar"), []byte("mod"), 0o644); err != nil {
		t.Fatal(err)
	}
	complete, pack := filepath.Join(t.TempDir(), "first.elo"), filepath.Join(t.TempDir(), "first.mrpack")
	if got := s.mustRun(t, "instances", "export", "first", complete, "--dry-run"); !strings.Contains(got, "  mods  3 B  1 file\n") {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat(complete); err == nil {
		t.Error("--dry-run created the file")
	}
	s.mustRun(t, "instances", "export", "first", complete, "--yes")
	s.mustRun(t, "instances", "import", "second", complete, "--yes")
	if list := s.mustRun(t, "instances", "list"); !strings.Contains(list, "second                   1.21.1       fabric") {
		t.Errorf("got %q", list)
	}
	s.mustRun(t, "instances", "export", "first", pack, "--loader-version", "0.16.5", "--yes")

	s.mustRun(t, "instances", "export", "first", filepath.Join(t.TempDir(), "friends.elo"), "--share", "--include-worlds", "--yes")

	refused := map[string][]string{
		"already exists":              {"instances", "export", "first", complete, "--yes"},
		"must end with":               {"instances", "export", "first", "first.zip", "--yes"},
		"need --share":                {"instances", "export", "first", complete + ".elo", "--include-worlds"},
		"--without-settings need":     {"instances", "export", "first", complete + ".elo", "--without-settings"},
		"only for .mrpack":            {"instances", "export", "first", complete + ".elo", "--share", "--pack-version", "2"},
		"Tell the version of":         {"instances", "export", "first", pack + ".mrpack"},
		"Instance 'second' already":   {"instances", "import", "second", complete, "--yes"},
		"File not found: gone.elo":    {"instances", "import", "third", "gone.elo", "--yes"},
		"File not found: gone.mrpack": {"instances", "import", "third", "gone.mrpack", "--yes"},
	}
	for want, args := range refused {
		if got := s.run(args...); got.code == exitOK || !strings.Contains(got.stderr, want) {
			t.Errorf("%v got %+v, want %q", args, got, want)
		}
	}
}
