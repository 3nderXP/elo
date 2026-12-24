package cli

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/storage"
)

func TestListShowsEveryInstance(t *testing.T) {
	s := newSession(t)
	s.mustRun(t, "instances", "create", "alpha", "--version", "1.20.1", "--loader", "fabric")
	s.mustRun(t, "instances", "create", "beta")

	want := "NAME                     VERSION      LOADER       STATUS\n" +
		"alpha                    1.20.1       fabric       -\n" +
		"beta                     unknown      vanilla      -\n"
	if got := s.mustRun(t, "instances", "list"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestListWithoutInstances(t *testing.T) {
	if got := newSession(t).mustRun(t, "instances", "list"); !strings.HasSuffix(got, "info: No instances found.\n") {
		t.Errorf("got %q", got)
	}
}

func TestRemoveObeysTheAnswer(t *testing.T) {
	tests := map[string]struct {
		language i18n.Language
		answer   string
		args     []string
		removed  bool
	}{
		"yes":                    {i18n.English, "y\n", nil, true},
		"yes in Portuguese":      {i18n.BrazilianPortuguese, "Sim\n", nil, true},
		"no":                     {i18n.English, "n\n", nil, false},
		"only Enter":             {i18n.English, "\n", nil, false},
		"something else":         {i18n.English, "maybe\n", nil, false},
		"no terminal":            {i18n.English, "", nil, false},
		"--yes without terminal": {i18n.English, "", []string{"--yes"}, true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			s := newSession(t)
			s.mustRun(t, "instances", "create", "alpha")
			s.language, s.answer = test.language, test.answer

			got := s.run(append([]string{"instances", "remove", "alpha"}, test.args...)...)
			if succeeded := got.code == exitOK; succeeded != test.removed {
				t.Errorf("got %+v", got)
			}
			_, err := os.Stat(s.home.InstanceDirectory("alpha"))
			if removed := os.IsNotExist(err); removed != test.removed {
				t.Errorf("removed = %v, want %v", removed, test.removed)
			}
		})
	}
}

func TestRefusedCommandsExplainWhy(t *testing.T) {
	s := newSession(t)
	s.mustRun(t, "instances", "create", "alpha")
	missing := filepath.Join(t.TempDir(), "missing")

	tests := map[string]struct {
		args []string
		want string
	}{
		"duplicate name":       {[]string{"instances", "create", "alpha"}, "error: Instance 'alpha' already exists.\n"},
		"name with a path":     {[]string{"instances", "create", "../x"}, "error: Invalid instance name: use only letters, numbers, '_' and '-'.\n"},
		"no name":              {[]string{"instances", "create"}, "error: Missing argument: <name>\n"},
		"two names":            {[]string{"instances", "create", "a", "b"}, "error: Unexpected argument: b\n"},
		"option with no value": {[]string{"instances", "create", "a", "--loader"}, "error: Option --loader requires a value.\n"},
		"newline in a value":   {[]string{"instances", "create", "a", "--loader", "x\ny"}, "error: Configuration values cannot contain newlines.\n"},
		"unknown instance":     {[]string{"instances", "remove", "beta", "--yes"}, "error: Instance not found: beta\n"},
		"needs confirmation":   {[]string{"instances", "remove", "alpha"}, "error: Permanently remove instance 'alpha'? Use --yes for non-interactive execution.\n"},
		"second init":          {[]string{"init", "--minecraft-path", t.TempDir()}, "error: Elo is already initialized in " + string(s.home) + ".\n"},
		"init without a path":  {[]string{"init"}, "error: Provide --minecraft-path.\n"},
		"missing directory":    {[]string{"init", "--minecraft-path", missing}, "error: Directory not found: " + missing + "\n"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := s.run(test.args...)
			want := result{code: exitFailure, stderr: test.want}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestInstancesRequireInitialization(t *testing.T) {
	s := session{language: i18n.English, home: storage.Home(filepath.Join(t.TempDir(), "elo"))}
	for _, args := range [][]string{{"list"}, {"create", "alpha"}, {"remove", "alpha", "--yes"}} {
		got := s.run(append([]string{"instances"}, args...)...)
		if got.code != exitFailure || !strings.Contains(got.stderr, "Elo is not initialized") {
			t.Errorf("%v: got %+v", args, got)
		}
	}
}

func TestUnknownInstancesCommand(t *testing.T) {
	got := run("instances", "nope")
	want := result{
		code:   exitUnknownCommand,
		stderr: "error: Unknown command: nope\nRun 'elo instances --help' to see the available commands.\n",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestInstanceIcon(t *testing.T) {
	s := newSession(t)
	s.mustRun(t, "instances", "create", "alpha")
	painting := filepath.Join(t.TempDir(), "painting.png")
	file, err := os.Create(painting)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(png.Encode(file, image.NewGray(image.Rect(0, 0, 16, 16))), file.Close()); err != nil {
		t.Fatal(err)
	}
	if got := s.mustRun(t, "instances", "icon", "alpha", painting); got != "info: 'alpha' has a new icon.\n" {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat(s.home.InstanceIcon("alpha")); err != nil {
		t.Error(err)
	}
	if got := s.mustRun(t, "instances", "icon", "alpha", "--remove"); got != "info: 'alpha' has the default icon again.\n" {
		t.Errorf("got %q", got)
	}
	if got := s.run("instances", "icon", "alpha"); got.code != exitFailure || !strings.Contains(got.stderr, "<image>") {
		t.Errorf("without an image: %+v", got)
	}
	if got := s.run("instances", "icon", "alpha", "--remove", painting); got.code != exitFailure {
		t.Errorf("with an image to remove: %+v", got)
	}
}
