package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTree(t *testing.T) string {
	t.Helper()
	tree := filepath.Join(t.TempDir(), "saves")
	if err := os.MkdirAll(filepath.Join(tree, "World", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	level := filepath.Join(tree, "World", "level.dat")
	if err := os.WriteFile(level, []byte("level"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(level, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("World", "level.dat"), filepath.Join(tree, "shortcut")); err != nil {
		t.Fatal(err)
	}
	return tree
}

var oldTime = time.Date(2011, time.November, 18, 12, 0, 0, 0, time.UTC)

func TestMoveKeepsEverything(t *testing.T) {
	moves := map[string]func(source, destination string) error{
		"same disk":     Files{}.Move,
		"between disks": moveByCopying,
	}
	for name, move := range moves {
		t.Run(name, func(t *testing.T) {
			source, destination := newTree(t), filepath.Join(t.TempDir(), "saves.bak")
			if err := move(source, destination); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(filepath.Join(destination, "World", "level.dat"))
			if err != nil {
				t.Fatal(err)
			}
			if info.Size() != 5 || !info.ModTime().Equal(oldTime) {
				t.Errorf("got size %d and time %v", info.Size(), info.ModTime())
			}
			if _, err := os.Stat(filepath.Join(destination, "World", "empty")); err != nil {
				t.Error(err)
			}
			if target, _ := os.Readlink(filepath.Join(destination, "shortcut")); target != filepath.Join("World", "level.dat") {
				t.Errorf("link points to %q", target)
			}
			requireEmpty(t, filepath.Dir(source))
			requireOnly(t, filepath.Dir(destination), "saves.bak")
		})
	}
}

func TestMoveByCopyingAcceptsASingleFile(t *testing.T) {
	source, destination := filepath.Join(t.TempDir(), "options.txt"), filepath.Join(t.TempDir(), "options.txt.bak")
	if err := os.WriteFile(source, []byte("options"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := moveByCopying(source, destination); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(destination); string(got) != "options" {
		t.Errorf("got %q", got)
	}
	requireEmpty(t, filepath.Dir(source))
}

func TestMoveNeverOverwrites(t *testing.T) {
	source, destination := newTree(t), newTree(t)
	if err := (Files{}).Move(source, destination); !errors.Is(err, fs.ErrExist) {
		t.Errorf("got %v, want ErrExist", err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Error(err)
	}
}

func TestUnlinkRefusesWhatIsNotALink(t *testing.T) {
	path := filepath.Join(t.TempDir(), "options.txt")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).Unlink(path); err == nil {
		t.Error("a real file was removed")
	}
	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
}

func TestUnlinkKeepsTheTarget(t *testing.T) {
	target, path := newTree(t), filepath.Join(t.TempDir(), "saves")
	if err := (Files{}).Link(target, path); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).Unlink(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "World", "level.dat")); err != nil {
		t.Error(err)
	}
}

func requireEmpty(t *testing.T, directory string) {
	t.Helper()
	requireOnly(t, directory)
}

func requireOnly(t *testing.T, directory string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(names) {
		t.Fatalf("%s has %v, want %v", directory, entries, names)
	}
	for i, entry := range entries {
		if entry.Name() != names[i] {
			t.Errorf("%s has %v, want %v", directory, entries, names)
		}
	}
}
