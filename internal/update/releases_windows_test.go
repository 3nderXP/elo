package update_test

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/update"
)

const waits = "ELO_TEST_WAITS"

// TestMain lets a copy of the tests be the program that is running during an update.
func TestMain(m *testing.M) {
	if os.Getenv(waits) != "" {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func commandsOf(root string) string { return filepath.Join(root, "bin") }

// installed returns an installation whose version in use is v1.0.0.
func installed(t *testing.T) update.Installation {
	t.Helper()
	root := t.TempDir()
	program := filepath.Join(root, "bin", update.ProgramName)
	manifest := "REPOSITORY=3nderXP/elo\nBIN_DIR=/bin/dir\nCURRENT_VERSION=v1.0.0\n"
	if err := errors.Join(
		os.MkdirAll(filepath.Dir(program), 0o755),
		os.WriteFile(program, []byte("old"), 0o755),
		os.WriteFile(filepath.Join(root, "install.conf"), []byte(manifest), 0o600),
	); err != nil {
		t.Fatal(err)
	}
	found, err := update.Locate(program)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// installRunning installs a program and leaves it open.
func (p *place) installRunning(t *testing.T) (command string) {
	t.Helper()
	itself, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	downloaded := p.installer.Program
	p.installer.Program = itself
	command = p.setUp(t).Command
	p.installer.Program = downloaded
	running := exec.Command(command)
	running.Env = append(os.Environ(), waits+"=1")
	input, err := running.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := errors.Join(input.Close(), running.Wait()); err != nil {
			t.Errorf("the program that was running stopped: %v", err)
		}
	})
	return command
}

func (p *place) earlierPrograms(t *testing.T) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(p.request.Root, "releases", "*", update.ProgramName))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestSetupReplacesTheProgramThatIsRunning(t *testing.T) {
	where := newPlace(t)
	command := where.installRunning(t)
	if len(where.earlierPrograms(t)) != 0 {
		t.Errorf("the first installation left %v", where.earlierPrograms(t))
	}
	for range 3 {
		if installed := where.setUp(t); installed.ShortcutProblem != nil {
			t.Fatal(installed.ShortcutProblem)
		}
	}
	if content, err := os.ReadFile(command); err != nil || string(content) != "program" {
		t.Errorf("the command has %d bytes: %v", len(content), err)
	}
	// One is the version before this one, and the other is still running.
	if found := where.earlierPrograms(t); len(found) != 2 {
		t.Errorf("found %v", found)
	}
	if _, err := update.Locate(command); err != nil {
		t.Errorf("the command leads nowhere: %v", err)
	}
	if exists(command + ".new") {
		t.Error("the download is still there")
	}
}

func TestRemovalOfTheProgramThatIsRunning(t *testing.T) {
	t.Setenv("TMP", t.TempDir())
	where := newPlace(t)
	found, err := update.Locate(where.installRunning(t))
	if err != nil {
		t.Fatal(err)
	}
	removal, err := found.PlanRemoval(newData(t, t.TempDir()), false, where.desktop)
	if err != nil {
		t.Fatal(err)
	}
	if left, err := removal.Apply(); err != nil || len(left) != 0 || exists(where.request.Root) {
		t.Errorf("left %v, %v", left, err)
	}
}

func TestFailedSetupKeepsThePreviousProgram(t *testing.T) {
	where := newPlace(t)
	command := where.setUp(t).Command
	manifest := filepath.Join(where.request.Root, "install.conf")
	before, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	// The program in use has nowhere to go.
	if err := os.WriteFile(filepath.Join(where.request.Root, "releases"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	where.request.Version = "v2.0.0"
	setup, err := where.installer.Plan(where.request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := setup.Apply(); err == nil {
		t.Fatal("the setup should fail")
	}
	after, err := os.ReadFile(manifest)
	if err != nil || string(after) != string(before) {
		t.Errorf("the choices changed: %s, %v", after, err)
	}
	if _, err := update.Locate(command); err != nil || exists(command+".new") {
		t.Errorf("the previous program is not in use: %v", err)
	}
}
