//go:build unix

package update_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/update"
)

// commandsOf is beside the installation, as ~/.local/bin is.
func commandsOf(root string) string { return filepath.Join(filepath.Dir(root), "bin") }

// installed returns an installation whose version in use is v1.0.0.
func installed(t *testing.T) update.Installation {
	t.Helper()
	root := t.TempDir()
	release := filepath.Join(root, "releases", "20260101000000-1")
	manifest := "REPOSITORY=3nderXP/elo\nBIN_DIR=/bin/dir\nCURRENT_VERSION=v1.0.0\n"
	program := filepath.Join(release, update.ProgramName)
	if err := errors.Join(
		os.MkdirAll(release, 0o755),
		os.WriteFile(program, []byte("old"), 0o755),
		os.WriteFile(filepath.Join(root, "install.conf"), []byte(manifest), 0o600),
		os.Symlink(release, filepath.Join(root, "current")),
	); err != nil {
		t.Fatal(err)
	}
	found, err := update.Locate(program)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func (p *place) releases(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(p.request.Root, "releases"))
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

func TestSetupKeepsTheTwoLastReleases(t *testing.T) {
	where := newPlace(t)
	first := where.setUp(t)
	oldest, err := os.Readlink(filepath.Join(where.request.Root, "current"))
	if err != nil {
		t.Fatal(err)
	}
	where.setUp(t)
	where.setUp(t)
	if where.releases(t) != 2 || exists(oldest) {
		t.Errorf("%d releases, first one exists: %t", where.releases(t), exists(oldest))
	}
	if _, err := update.Locate(first.Command); err != nil {
		t.Errorf("the command leads nowhere: %v", err)
	}
}

// shareGum leaves what old versions of the installer did: a command for every program that
// is a link to the private copy.
func (p *place) shareGum(t *testing.T) (gum, command string) {
	t.Helper()
	gum = filepath.Join(p.request.Root, "tools", "gum-0.17.0", "gum")
	command = filepath.Join(p.request.CommandFolder, "gum")
	if err := errors.Join(
		os.MkdirAll(filepath.Dir(gum), 0o755),
		os.WriteFile(gum, []byte("gum"), 0o600),
		os.Symlink(gum, command),
	); err != nil {
		t.Fatal(err)
	}
	return gum, command
}

func TestSharedGumSurvivesAFailedCopy(t *testing.T) {
	where := newPlace(t)
	where.setUp(t)
	gum, command := where.shareGum(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(command), ".elo-gum-preserved"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if installed := where.setUp(t); installed.ShortcutProblem == nil || !exists(gum) {
		t.Errorf("problem %v, Gum exists: %t", installed.ShortcutProblem, exists(gum))
	}
	if installed := where.setUp(t); installed.ShortcutProblem != nil || exists(gum) {
		t.Errorf("problem %v, Gum exists: %t", installed.ShortcutProblem, exists(gum))
	}
}

func TestSharedGumIsRecognizedBehindALink(t *testing.T) {
	where := newPlace(t)
	linked := where.request.Root + "-linked"
	if err := os.Symlink(where.request.Root, linked); err != nil {
		t.Skip("cannot make links:", err)
	}
	where.request.Root = linked
	where.setUp(t)
	_, command := where.shareGum(t)
	where.setUp(t)
	if content, err := os.ReadFile(command); err != nil || string(content) != "gum" {
		t.Errorf("the shared command has %q: %v", content, err)
	}
}

func TestFailedSetupKeepsThePreviousRelease(t *testing.T) {
	where := newPlace(t)
	previous := where.setUp(t)
	before, err := os.ReadFile(filepath.Join(where.request.Root, "install.conf"))
	if err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	where.request.Version, where.request.CommandFolder = "v2.0.0", filepath.Join(blocked, "bin")
	setup, err := where.installer.Plan(where.request)
	if err == nil {
		_, err = setup.Apply()
	}
	if err == nil {
		t.Fatal("the setup should fail")
	}
	after, err := os.ReadFile(filepath.Join(where.request.Root, "install.conf"))
	if err != nil || string(after) != string(before) {
		t.Errorf("the choices changed: %s, %v", after, err)
	}
	if _, err := update.Locate(previous.Command); err != nil || where.releases(t) != 1 {
		t.Errorf("the previous release is not in use: %v", err)
	}
}
