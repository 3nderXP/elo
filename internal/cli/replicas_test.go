package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (s session) putInMinecraft(t *testing.T, path, content string) {
	t.Helper()
	place := filepath.Join(s.minecraft(t), filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(place), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(place, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCaptureShowsWhatItFoundFirst(t *testing.T) {
	s := newSession(t)
	s.putInMinecraft(t, "mods/a.jar", strings.Repeat("m", 1500))
	s.putInMinecraft(t, "notes.txt", "unknown")
	s.putInMinecraft(t, "screenshots/a.png", "picture")
	s.putInMinecraft(t, "logs/latest.log", "Loading Minecraft 1.21.1 with Fabric Loader 0.16.5")

	want := "Minecraft 1.21.1 (fabric)\n" +
		"What will be copied:\n" +
		"  mods  1.5 kB  1 file\n" +
		"Left out, because Elo does not know them: notes.txt.\n" +
		"Every instance keeps using: screenshots.\n"
	if got := s.mustRun(t, "instances", "capture", "mine", "--dry-run"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if list := s.mustRun(t, "instances", "list"); strings.Contains(list, "mine") {
		t.Error("--dry-run created the instance")
	}
	s.answer = "n\n"
	if refused := s.run("instances", "capture", "mine"); refused.code == exitOK || !strings.Contains(refused.stderr, "Copy cancelled.") {
		t.Errorf("got %+v", refused)
	}
	s.mustRun(t, "instances", "capture", "mine", "--include-unknown", "--yes")
	if _, err := os.Stat(filepath.Join(s.home.InstanceDirectory("mine"), "notes.txt")); err != nil {
		t.Error(err)
	}
}

func TestCaptureNeedsTheVersion(t *testing.T) {
	s := newSession(t)
	s.putInMinecraft(t, "options.txt", "mine")
	if refused := s.run("instances", "capture", "mine", "--yes"); !strings.Contains(refused.stderr, "Use --version and --loader") {
		t.Errorf("got %+v", refused)
	}
	s.mustRun(t, "instances", "capture", "mine", "--version", "1.20.1", "--yes")
	if list := s.mustRun(t, "instances", "list"); !strings.Contains(list, "1.20.1       vanilla") {
		t.Errorf("got %q", list)
	}
}

func TestDuplicate(t *testing.T) {
	s := newSession(t)
	s.mustRun(t, "instances", "create", "first", "--version", "1.21.1", "--loader", "fabric")
	s.mustRun(t, "instances", "duplicate", "first", "second", "--yes")
	if list := s.mustRun(t, "instances", "list"); !strings.Contains(list, "second                   1.21.1       fabric") {
		t.Errorf("got %q", list)
	}
	if refused := s.run("instances", "duplicate", "missing", "third", "--yes"); refused.code == exitOK {
		t.Errorf("got %+v", refused)
	}
}
