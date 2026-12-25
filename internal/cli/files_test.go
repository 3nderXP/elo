package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilesTellsWhoHasEachOne(t *testing.T) {
	s := newSession(t)
	for _, name := range []string{"options.txt", "notes.txt", "hotbar.nbt", "launcher_accounts.json"} {
		if err := os.WriteFile(filepath.Join(s.minecraft(t), name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := "FILE                             WHO HAS IT\n" +
		"notes.txt                        all instances (unknown to Elo)\n" +
		"hotbar.nbt                       all instances\n" +
		"options.txt                      each instance\n"
	if got := s.mustRun(t, "files"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	if got := s.mustRun(t, "files", "separate", "notes.txt"); !strings.Contains(got, "notes.txt now belongs to each instance") {
		t.Errorf("got %q", got)
	}
	s.mustRun(t, "files", "share", "options.txt")
	got := s.mustRun(t, "files")
	for _, line := range []string{"notes.txt                        each instance\n", "options.txt                      all instances\n"} {
		if !strings.Contains(got, line) {
			t.Errorf("%q is not in:\n%s", line, got)
		}
	}
	if refused := s.run("files", "share", "mods"); refused.code == exitOK || !strings.Contains(refused.stderr, "'mods' cannot be separated or shared") {
		t.Errorf("got %+v", refused)
	}
}

func TestCreateWithDefaultSettings(t *testing.T) {
	s := newSession(t)
	if err := os.WriteFile(filepath.Join(s.minecraft(t), "options.txt"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.mustRun(t, "instances", "create", "clean", "--default-settings")
	s.mustRun(t, "instances", "activate", "clean", "--yes")
	if content, err := os.ReadFile(filepath.Join(s.minecraft(t), "options.txt")); err != nil || len(content) != 0 {
		t.Errorf("options.txt has %q, %v", content, err)
	}
}
