//go:build unix

package update_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/update"
)

var kitty = update.Terminal{ID: "kitty", Command: "kitty", Mode: update.Direct}

type fakeDesktop struct {
	created []update.Shortcut
	removed []update.Shortcut
	problem error
	// isEmpty is true after the terminals were uninstalled.
	isEmpty bool
}

func (d *fakeDesktop) FindTerminal(command string) (update.Terminal, bool) {
	return kitty, command == kitty.Command
}
func (d *fakeDesktop) Terminals() []update.Terminal {
	if d.isEmpty {
		return nil
	}
	return []update.Terminal{kitty}
}
func (d *fakeDesktop) Has(terminal update.Terminal) bool {
	return !d.isEmpty && terminal.Command == kitty.Command
}
func (d *fakeDesktop) CanHideTitleBar(update.Terminal) bool { return false }
func (d *fakeDesktop) WaysToOpen(terminal update.Terminal) []update.Terminal {
	return []update.Terminal{terminal}
}
func (d *fakeDesktop) Open(update.Terminal, string) (<-chan error, error) { return nil, nil }
func (d *fakeDesktop) Place(terminal update.Terminal) (update.Shortcut, error) {
	return update.Shortcut{IsEnabled: true, Terminal: terminal, Path: "menu"}, nil
}
func (d *fakeDesktop) Create(shortcut update.Shortcut, _ update.Installation, _ string) error {
	d.created = append(d.created, shortcut)
	return d.problem
}
func (d *fakeDesktop) Remove(shortcut update.Shortcut) error {
	d.removed = append(d.removed, shortcut)
	return nil
}

type place struct {
	installer update.Installer
	request   update.Request
	desktop   *fakeDesktop
	clock     time.Time
}

func newPlace(t *testing.T) *place {
	t.Helper()
	folder := t.TempDir()
	program := filepath.Join(folder, "downloaded")
	if err := os.WriteFile(program, []byte("program"), 0o600); err != nil {
		t.Fatal(err)
	}
	where := &place{desktop: &fakeDesktop{}, clock: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)}
	where.installer = update.Installer{Program: program, Desktop: where.desktop, Now: func() time.Time {
		where.clock = where.clock.Add(time.Second)
		return where.clock
	}}
	where.request = update.Request{
		Root:          filepath.Join(folder, "root"),
		CommandFolder: filepath.Join(folder, "bin"),
		Repository:    update.DefaultRepository,
		Version:       "v1.0.0",
		Terminal:      kitty.Command,
	}
	if err := os.MkdirAll(where.request.Root, 0o755); err != nil {
		t.Fatal(err)
	}
	return where
}

func (p *place) setUp(t *testing.T) update.Installed {
	t.Helper()
	setup, err := p.installer.Plan(p.request)
	if err != nil {
		t.Fatal(err)
	}
	installed, err := setup.Apply()
	if err != nil {
		t.Fatal(err)
	}
	return installed
}

func (p *place) releases(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(p.request.Root, "releases"))
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestSetupKeepsTheTwoLastReleases(t *testing.T) {
	where := newPlace(t)
	first := where.setUp(t)
	where.setUp(t)
	where.setUp(t)
	if where.releases(t) != 2 || exists(first.Program) {
		t.Errorf("%d releases, first one exists: %t", where.releases(t), exists(first.Program))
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

func TestSetupRemembersTheTerminal(t *testing.T) {
	where := newPlace(t)
	where.setUp(t)
	where.request.Terminal = ""
	setup, err := where.installer.Plan(where.request)
	if err != nil || setup.NeedsTerminal {
		t.Errorf("asks again: %t, %v", setup.NeedsTerminal, err)
	}
	where.request.AsksAgain = true
	if setup, err = where.installer.Plan(where.request); err != nil || !setup.NeedsTerminal {
		t.Errorf("asks again: %t, %v", setup.NeedsTerminal, err)
	}
}

func TestSetupWithoutShortcutRemovesIt(t *testing.T) {
	where := newPlace(t)
	where.setUp(t)
	where.request.Terminal, where.request.WithoutShortcut = "", true
	where.setUp(t)
	if len(where.desktop.created) != 1 || where.desktop.removed[1].Path != "menu" {
		t.Errorf("created %v, removed %v", where.desktop.created, where.desktop.removed)
	}
}

func TestShortcutProblemDoesNotUndoTheSetup(t *testing.T) {
	where := newPlace(t)
	where.desktop.problem = errors.New("no menu")
	if installed := where.setUp(t); installed.ShortcutProblem == nil || !exists(installed.Command) {
		t.Errorf("got %+v", installed)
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

func TestSetupRefusesForeignFiles(t *testing.T) {
	where := newPlace(t)
	command := filepath.Join(where.request.CommandFolder, update.ProgramName)
	if err := errors.Join(os.MkdirAll(filepath.Dir(command), 0o755), os.WriteFile(command, nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	_, err := where.installer.Plan(where.request)
	if occupied, ok := errors.AsType[update.OccupiedPathError](err); !ok || occupied.Path != command {
		t.Errorf("got %v", err)
	}
}

func (p *place) planRemoval(t *testing.T, data storage.Home, purges bool) (update.Removal, error) {
	t.Helper()
	found, err := update.Locate(p.setUp(t).Command)
	if err != nil {
		t.Fatal(err)
	}
	return found.PlanRemoval(data, purges, p.desktop)
}

func newData(t *testing.T, folder string) storage.Home {
	t.Helper()
	data := storage.Home(folder)
	if err := errors.Join(
		os.MkdirAll(data.InstanceDirectory("alpha"), 0o755),
		os.WriteFile(data.ConfigFile(), nil, 0o600),
	); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRemovalKeepsTheData(t *testing.T) {
	where, data := newPlace(t), newData(t, t.TempDir())
	removal, err := where.planRemoval(t, data, false)
	if err != nil {
		t.Fatal(err)
	}
	left, err := removal.Apply()
	if err != nil || len(left) != 0 || exists(where.request.Root) || !exists(data.ConfigFile()) {
		t.Errorf("left %v, %v", left, err)
	}
}

func TestPurgeKeepsForeignFiles(t *testing.T) {
	where, data := newPlace(t), newData(t, t.TempDir())
	mine := filepath.Join(string(data), "mine.txt")
	if err := errors.Join(os.WriteFile(mine, nil, 0o600), os.Mkdir(data.GiftsDirectory(), 0o700)); err != nil {
		t.Fatal(err)
	}
	removal, err := where.planRemoval(t, data, true)
	if err != nil {
		t.Fatal(err)
	}
	left, err := removal.Apply()
	if err != nil || len(left) != 1 || !exists(mine) || exists(data.InstancesDirectory()) || exists(data.GiftsDirectory()) {
		t.Errorf("left %v, %v", left, err)
	}
}

func TestRemovalNeverTakesTheDataAlong(t *testing.T) {
	where := newPlace(t)
	_, err := where.planRemoval(t, newData(t, filepath.Join(where.request.Root, "data")), false)
	if _, isInside := errors.AsType[update.DataInsideError](err); !isInside {
		t.Errorf("got %v", err)
	}
}

func TestPurgeRefusesTheUserFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	_, err := newPlace(t).planRemoval(t, newData(t, home), true)
	if _, isUnsafe := errors.AsType[update.UnsafeHomeError](err); !isUnsafe {
		t.Errorf("got %v", err)
	}
}
