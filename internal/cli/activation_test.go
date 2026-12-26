package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/settings"
)

func (s session) minecraft(t *testing.T) string {
	t.Helper()
	current, err := settings.Load(s.home)
	if err != nil {
		t.Fatal(err)
	}
	directory, err := current.MinecraftDirectory()
	if err != nil {
		t.Fatal(err)
	}
	return directory
}

func newSessionWithInstances(t *testing.T) session {
	t.Helper()
	s := newSession(t)
	s.mustRun(t, "instances", "create", "alpha")
	s.mustRun(t, "instances", "create", "beta")
	return s
}

func TestActivationAsksTheRightQuestion(t *testing.T) {
	tests := map[string]struct {
		active string
		args   []string
		want   string
	}{
		"first activation": {"", []string{"alpha"}, "Activate 'alpha'? The files that Minecraft uses now are kept safe and come back when you deactivate it."},
		"switch":           {"beta", []string{"alpha"}, "Switch from 'beta' to 'alpha'?"},
		"replace":          {"", []string{"alpha", "--mode", "replace"}, "permanently deletes:\n  "},
		"replace nothing":  {"beta", []string{"alpha", "--mode", "replace"}, "Switch from 'beta' to 'alpha'?"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			s := newSessionWithInstances(t)
			if err := os.Mkdir(filepath.Join(s.minecraft(t), "mods"), 0o755); err != nil {
				t.Fatal(err)
			}
			if test.active != "" {
				s.mustRun(t, "instances", "activate", test.active, "--yes")
			}
			s.answer = "n\n"
			got := s.run(append([]string{"instances", "activate"}, test.args...)...)
			if got.code != exitFailure || !strings.Contains(got.stderr, test.want) || !strings.HasSuffix(got.stderr, "warning: Activation cancelled.\n") {
				t.Errorf("got %+v, want the question %q", got, test.want)
			}
		})
	}
}

func TestActivatingAgainDoesNotAsk(t *testing.T) {
	s := newSessionWithInstances(t)
	s.mustRun(t, "instances", "activate", "alpha", "--yes")
	if got := s.mustRun(t, "instances", "activate", "alpha"); got != "info: Active instance: alpha\n" {
		t.Errorf("got %q", got)
	}
}

func TestStatus(t *testing.T) {
	s := newSessionWithInstances(t)
	minecraft := s.minecraft(t)
	if err := os.Mkdir(filepath.Join(minecraft, "mods"), 0o755); err != nil {
		t.Fatal(err)
	}
	s.mustRun(t, "instances", "activate", "alpha", "--yes")

	want := "Minecraft: " + minecraft + "\nActive instance: alpha\n" +
		"FOLDER           COMES FROM           YOUR FILES     STATE\n" +
		"mods             alpha                kept safe      ok\n" +
		"resourcepacks    alpha                none           ok\n" +
		"shaderpacks      alpha                none           ok\n" +
		"config           alpha                none           ok\n" +
		"saves            alpha                none           ok\n"
	if got := s.mustRun(t, "status"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	if err := os.Remove(filepath.Join(minecraft, "mods")); err != nil {
		t.Fatal(err)
	}
	s.language = i18n.BrazilianPortuguese
	got := s.run("status")
	if got.code != exitFailure || !strings.Contains(got.stdout, "mods             alpha                guardados      faltando\n") {
		t.Errorf("got %+v, want a missing link", got)
	}
	if want := "erro: Algo mudou fora do Elo. A coluna ESTADO mostra onde.\n"; got.stderr != want {
		t.Errorf("stderr = %q, want %q", got.stderr, want)
	}
}

func TestResetWithoutAnActiveInstance(t *testing.T) {
	if got := newSession(t).mustRun(t, "instances", "reset"); got != "info: No instance is active.\n" {
		t.Errorf("got %q", got)
	}
}

func TestRemoveWithReset(t *testing.T) {
	s := newSessionWithInstances(t)
	s.mustRun(t, "instances", "activate", "alpha", "--yes")

	refused := s.run("instances", "remove", "alpha", "--yes")
	if refused.code != exitFailure || !strings.Contains(refused.stderr, "Instance 'alpha' is active.") {
		t.Errorf("got %+v, want a refusal", refused)
	}
	s.mustRun(t, "instances", "remove", "alpha", "--reset", "--yes")
	if _, err := os.Stat(s.home.InstanceDirectory("alpha")); !os.IsNotExist(err) {
		t.Errorf("the instance still exists: %v", err)
	}
	if entries, _ := os.ReadDir(s.minecraft(t)); len(entries) != 0 {
		t.Errorf("links left behind: %v", entries)
	}
}

func TestEveryLinkProblemIsExplained(t *testing.T) {
	s := newSessionWithInstances(t)
	minecraft := s.minecraft(t)
	for _, folder := range []string{"mods", "config"} {
		if err := os.Symlink(t.TempDir(), filepath.Join(minecraft, folder)); err != nil {
			t.Fatal(err)
		}
	}
	got := s.run("instances", "activate", "alpha", "--yes")
	if got.code != exitFailure || strings.Count(got.stderr, "error: ") != 2 || strings.Count(got.stderr, "is a link that Elo did not create") != 2 {
		t.Errorf("got %+v, want both links explained", got)
	}
}

func TestAPartialResetExplainsWhatIsLeft(t *testing.T) {
	s := newSessionWithInstances(t)
	mods := filepath.Join(s.minecraft(t), "mods")
	s.mustRun(t, "instances", "activate", "alpha", "--yes")
	if err := os.Remove(mods); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(mods, 0o755); err != nil {
		t.Fatal(err)
	}
	got := s.run("instances", "reset", "--yes")
	if got.code != exitFailure || got.stdout != "" || strings.Count(got.stderr, "error: ") != 2 ||
		!strings.Contains(got.stderr, "is no longer the link made by Elo") || !strings.Contains(got.stderr, "Reset incomplete") {
		t.Errorf("got %+v, want the problem and an incomplete reset", got)
	}
}

func TestIgnoredPathsAreShown(t *testing.T) {
	s := newSessionWithInstances(t)
	metadata, err := os.OpenFile(filepath.Join(s.home.InstanceDirectory("alpha"), "instance.conf"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := metadata.WriteString("MANAGED_PATHS=/a.js\n")
	if err := errors.Join(writeErr, metadata.Close()); err != nil {
		t.Fatal(err)
	}
	got := s.run("instances", "activate", "alpha", "--yes")
	if got.code != exitOK || !strings.HasPrefix(got.stderr, "warning: ") || !strings.HasSuffix(got.stderr, "\n  /a.js\n") {
		t.Errorf("got %+v, want a warning about /a.js", got)
	}
}

func TestInvalidMode(t *testing.T) {
	got := newSessionWithInstances(t).run("instances", "activate", "alpha", "--mode", "nope", "--yes")
	want := result{code: exitFailure, stderr: "error: Invalid mode: use backup or replace.\n"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
