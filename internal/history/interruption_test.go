package history_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/platform"
)

type killed struct{}

// mortal stops the program right before one of its moves.
type mortal struct {
	platform.Files
	movesLeft *int
}

func (m mortal) Move(source, destination string) error {
	if *m.movesLeft == 0 {
		panic(killed{})
	}
	*m.movesLeft--
	return m.Files.Move(source, destination)
}

func (p *place) killAfter(moves int, work func(history.Keeper) error) {
	p.t.Helper()
	defer func() {
		if _, isKilled := recover().(killed); !isKilled {
			p.t.Fatal("the work reached the end")
		}
	}()
	_ = work(history.NewKeeper(mortal{movesLeft: &moves}, time.Now))
}

// files has the content of everything outside the history.
func (p *place) files() map[string]string {
	p.t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(p.directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == history.Directory {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		content, err := os.ReadFile(path)
		found[path] = string(content)
		return err
	})
	if err != nil {
		p.t.Fatal(err)
	}
	return found
}

func (p *place) requireFiles(want map[string]string) {
	p.t.Helper()
	if got := p.files(); !maps.Equal(got, want) {
		p.t.Errorf("files are %v, want %v", got, want)
	}
}

// sameNames replaces files by others with the same names.
func (p *place) sameNames() history.Change {
	p.write("mods/sodium.jar", "sodium 1")
	p.write("config/sound.txt", "sound 1")
	p.write("config/video.txt", "video, the same in both")
	return history.Change{
		Removed: []string{"mods/sodium.jar", "config/sound.txt", "config/video.txt"},
		Placed: []history.Placement{
			p.prepared("mods/sodium.jar", "sodium 2"), p.prepared("config/sound.txt", "sound 2"),
			p.prepared("config/video.txt", "video, the same in both"),
		},
	}
}

func TestInterruptedChangeGoesBack(t *testing.T) {
	for moves := range 6 {
		t.Run(fmt.Sprint("after ", moves, " moves"), func(t *testing.T) {
			p := newPlace(t)
			change := p.sameNames()
			before := p.files()
			p.killAfter(moves, func(keeper history.Keeper) error { return keeper.Apply(p.directory, change) })
			p.undo()
			p.requireFiles(before)
		})
	}
}

func TestInterruptedUndoIsRepeated(t *testing.T) {
	for moves := range 3 {
		t.Run(fmt.Sprint("after ", moves, " moves"), func(t *testing.T) {
			p := newPlace(t)
			change := p.sameNames()
			before := p.files()
			p.apply(change)
			p.killAfter(moves, func(keeper history.Keeper) error { return keeper.Undo(p.last(), nil) })
			p.undo()
			p.requireFiles(before)
		})
	}
}

// busyGame writes a file again as soon as Elo takes it away.
type busyGame struct {
	platform.Files
	writes string
}

func (g busyGame) Move(source, destination string) error {
	err := g.Files.Move(source, destination)
	if err == nil && source == g.writes {
		return os.WriteFile(source, []byte("from the game"), 0o644)
	}
	return err
}

func TestFileThatCannotGoBackIsKept(t *testing.T) {
	p := newPlace(t)
	p.write("config/video.txt", "from the user")
	keeper := history.NewKeeper(busyGame{writes: p.path("config/video.txt")}, time.Now)
	err := keeper.Apply(p.directory, history.Change{
		Removed: []string{"config/video.txt"}, Placed: []history.Placement{p.prepared("config/video.txt", "new")},
	})
	if err == nil {
		t.Fatal("it replaced what the game wrote")
	}
	p.undo()
	p.require(map[string]string{"config/video.txt": "from the user", "config/video.txt.previous": "from the game"})
}

func TestOrderDoesNotDependOnTheClock(t *testing.T) {
	p := newPlace(t)
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	p.keeper = history.NewKeeper(platform.Files{}, func() time.Time { return now })
	p.write("mods/a-1.jar", "1")
	p.apply(history.Change{Removed: []string{"mods/a-1.jar"}, Placed: []history.Placement{p.prepared("mods/a-2.jar", "2")}})
	now = now.Add(-3 * time.Hour)
	p.apply(history.Change{Removed: []string{"mods/a-2.jar"}, Placed: []history.Placement{p.prepared("mods/a-3.jar", "3")}})
	p.undo()
	p.require(map[string]string{"mods/a-1.jar": "", "mods/a-2.jar": "2", "mods/a-3.jar": ""})
}

func TestUndoKeepsLinkedFolders(t *testing.T) {
	p := newPlace(t)
	shared := t.TempDir()
	if err := os.WriteFile(filepath.Join(shared, "mine.toml"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	p.write("config/other.txt", "other")
	if err := os.Symlink(shared, p.path("config/shared")); err != nil {
		t.Skip("links are not allowed here:", err)
	}
	p.apply(history.Change{Placed: []history.Placement{p.prepared("config/shared/new.toml", "new")}})
	p.undo()
	p.require(map[string]string{"config/shared/mine.toml": "mine", "config/shared/new.toml": ""})
}

func TestFilesOfOtherProgramsAreIgnored(t *testing.T) {
	p := newUpdatedPlace(t)
	p.write(history.Directory+"/.directory", "from a file manager")
	p.write(history.Directory+"/.forgotten-000001/files/old.jar", "half deleted")
	p.apply(history.Change{Placed: []history.Placement{p.prepared("mods/new.jar", "new")}})
	if points, err := p.keeper.Points(p.directory); err != nil || len(points) != 2 {
		t.Errorf("points are %v, %v", points, err)
	}
	p.require(map[string]string{history.Directory + "/.forgotten-000001/files/old.jar": ""})
}

func TestFileThatBecameAFolderGoesBack(t *testing.T) {
	for moves := range 4 {
		t.Run(fmt.Sprint("after ", moves, " moves"), func(t *testing.T) {
			p := newPlace(t)
			p.write("config/thing", "file")
			p.write("config/other", "other")
			before := p.files()
			change := history.Change{
				Removed: []string{"config/thing", "config/other"},
				Placed:  []history.Placement{p.prepared("config/thing/inside.txt", "inside")},
			}
			if moves == 3 {
				p.apply(change)
				p.killAfter(1, func(keeper history.Keeper) error { return keeper.Undo(p.last(), nil) })
			} else {
				p.killAfter(moves, func(keeper history.Keeper) error { return keeper.Apply(p.directory, change) })
			}
			p.undo()
			p.requireFiles(before)
		})
	}
}

func TestMissingFileIsNotExpectedBack(t *testing.T) {
	p := newPlace(t)
	p.apply(history.Change{
		Removed: []string{"mods/a.jar"}, Placed: []history.Placement{p.prepared("mods/a.jar", "again")},
	})
	p.undo()
	p.require(map[string]string{"mods/a.jar": ""})
	if points, err := p.keeper.Points(p.directory); err != nil || len(points) != 0 {
		t.Errorf("points are %v, %v", points, err)
	}
}

func TestRefusedWhileInterrupted(t *testing.T) {
	p := newPlace(t)
	change := p.sameNames()
	p.killAfter(1, func(keeper history.Keeper) error { return keeper.Apply(p.directory, change) })
	err := p.keeper.Apply(p.directory, history.Change{})
	if _, isRefused := errors.AsType[history.InterruptedError](err); !isRefused {
		t.Errorf("error is %v", err)
	}
}
