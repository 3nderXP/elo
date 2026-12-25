package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/link"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func requireContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s has %q, want %q", path, got, want)
	}
}

// Each case is what a computer that was turned off leaves on the disks.
func TestSettleMoveAfterAnInterruption(t *testing.T) {
	const world = "level.dat"
	tests := map[string]struct {
		left         []string // directories with the original world
		new          string   // directory with a world the game made later
		atSource     string
		atDest       string
		wantInTheWay bool
	}{
		"during the copy":                          {left: []string{"source/saves", "destination/.elo-copy-saves"}, atSource: "original"},
		"source set aside":                         {left: []string{"source/.elo-moved-saves", "destination/.elo-copy-saves"}, atSource: "original"},
		"copy has its final name":                  {left: []string{"source/.elo-moved-saves", "destination/saves"}, atDest: "original"},
		"half deleted":                             {left: []string{"source/.elo-trash-1", "destination/saves"}, atDest: "original"},
		"complete":                                 {left: []string{"destination/saves"}, atDest: "original"},
		"source set aside, new files at the end":   {left: []string{"source/.elo-moved-saves", "destination/.elo-copy-saves"}, new: "destination/saves", atSource: "original", atDest: "new"},
		"source set aside, new files at the start": {left: []string{"source/.elo-moved-saves", "destination/.elo-copy-saves"}, new: "source/saves", atSource: "new", wantInTheWay: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for _, directory := range []string{"source", "destination"} {
				if err := os.Mkdir(filepath.Join(root, directory), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for _, directory := range test.left {
				writeFile(t, filepath.Join(root, directory, world), "original")
			}
			if test.new != "" {
				writeFile(t, filepath.Join(root, test.new, world), "new")
			}
			source, destination := filepath.Join(root, "source", "saves"), filepath.Join(root, "destination", "saves")

			err := Files{}.SettleMove(source, destination)
			if _, inTheWay := errors.AsType[link.InterruptedMoveError](err); inTheWay != test.wantInTheWay || !inTheWay && err != nil {
				t.Fatalf("got %v", err)
			}
			for path, want := range map[string]string{source: test.atSource, destination: test.atDest} {
				if want != "" {
					requireContent(t, filepath.Join(path, world), want)
				}
			}
			if test.wantInTheWay {
				requireContent(t, filepath.Join(root, "source", ".elo-moved-saves", world), "original")
				return
			}
			if left, _ := filepath.Glob(filepath.Join(root, "*", ".elo-*")); len(left) != 0 {
				t.Errorf("left behind: %v", left)
			}
		})
	}
}

func TestAnInterruptedCopyIsReplaced(t *testing.T) {
	source, destination := newTree(t), filepath.Join(t.TempDir(), "saves.bak")
	writeFile(t, filepath.Join(beside(destination, copyPrefix), "half"), "half")
	if err := moveByCopying(source, destination); err != nil {
		t.Fatal(err)
	}
	requireContent(t, filepath.Join(destination, "World", "level.dat"), "level")
	requireOnly(t, filepath.Dir(destination), "saves.bak")
}

func TestASourceThatChangedIsNotSetAside(t *testing.T) {
	changes := map[string]func(tree string){
		"content":  func(tree string) { writeFile(t, filepath.Join(tree, "World", "level.dat"), "newer") },
		"new file": func(tree string) { writeFile(t, filepath.Join(tree, "World", "empty", "region"), "new") },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			source := newTree(t)
			before, err := takeFingerprints(source)
			if err != nil {
				t.Fatal(err)
			}
			change(source)
			err = setAside(source, beside(source, asidePrefix), before)
			if _, changed := errors.AsType[link.ChangedError](err); !changed {
				t.Errorf("got %v, want ChangedError", err)
			}
			requireOnly(t, filepath.Dir(source), "saves")
		})
	}
}

func TestLockExcludesOthers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "elo.lock")
	unlock, err := Files{}.Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (Files{}).Lock(path); !errors.Is(err, link.BusyError{}) {
		t.Errorf("got %v, want BusyError", err)
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	unlock, err = Files{}.Lock(path)
	if err != nil {
		t.Fatalf("the lock was not released: %v", err)
	}
	unlock()
}

func TestCheckLinksLeavesNothing(t *testing.T) {
	directory := t.TempDir()
	if err := (Files{}).CheckLinks(directory); err != nil {
		t.Fatal(err)
	}
	requireEmpty(t, directory)
}

func TestCopyFollowsLinksAndNeverOverwrites(t *testing.T) {
	directory := t.TempDir()
	source, destination := filepath.Join(directory, "a", "options.txt"), filepath.Join(directory, "b", "options.txt")
	link := filepath.Join(directory, "options.txt")
	writeFile(t, source, "mine")
	writeFile(t, filepath.Join(directory, "b", ".elo-copy-options.txt"), "left by an interruption")
	if err := os.Symlink(source, link); err != nil {
		t.Skip(err)
	}
	if err := (Files{}).Copy(link, destination); err != nil {
		t.Fatal(err)
	}
	requireContent(t, destination, "mine")
	if info, err := os.Lstat(destination); err != nil || !info.Mode().IsRegular() {
		t.Errorf("the copy is not a file: %v, %v", info, err)
	}

	writeFile(t, destination, "changed")
	if err := (Files{}).Copy(link, destination); !errors.Is(err, os.ErrExist) {
		t.Errorf("got %v, want ErrExist", err)
	}
	requireContent(t, destination, "changed")
	if left, _ := filepath.Glob(filepath.Join(directory, "b", ".elo-*")); len(left) > 0 {
		t.Errorf("left behind: %q", left)
	}
}
