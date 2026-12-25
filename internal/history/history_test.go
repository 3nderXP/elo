package history_test

import (
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/storage"
)

// place is an instance with files, where every content is the text of the test.
type place struct {
	t         *testing.T
	directory string
	keeper    history.Keeper
}

func newPlace(t *testing.T) *place {
	t.Helper()
	at := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { at = at.Add(time.Second); return at }
	return &place{t: t, directory: t.TempDir(), keeper: history.NewKeeper(platform.Files{}, clock)}
}

func (p *place) path(file string) string { return filepath.Join(p.directory, filepath.FromSlash(file)) }

func (p *place) write(file, content string) {
	p.t.Helper()
	if err := os.MkdirAll(filepath.Dir(p.path(file)), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(p.path(file), []byte(content), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *place) prepared(path, content string) history.Placement {
	p.t.Helper()
	source := filepath.Join(p.t.TempDir(), "prepared")
	if err := os.WriteFile(source, []byte(content), 0o644); err != nil {
		p.t.Fatal(err)
	}
	hash := sha512.Sum512([]byte(content))
	return history.Placement{Source: source, Path: path, SHA512: hex.EncodeToString(hash[:])}
}

func (p *place) apply(change history.Change) {
	p.t.Helper()
	if err := p.keeper.Apply(p.directory, change); err != nil {
		p.t.Fatal(err)
	}
}

func (p *place) last() history.Point {
	p.t.Helper()
	points, err := p.keeper.Points(p.directory)
	if err != nil || len(points) == 0 {
		p.t.Fatalf("points are %v, %v", points, err)
	}
	return points[0]
}

func (p *place) undo() {
	p.t.Helper()
	if err := p.keeper.Undo(p.last(), nil); err != nil {
		p.t.Fatal(err)
	}
}

// require compares files with their contents. An empty one must not exist.
func (p *place) require(files map[string]string) {
	p.t.Helper()
	for file, want := range files {
		content, err := os.ReadFile(p.path(file))
		if want == "" && !errors.Is(err, os.ErrNotExist) {
			p.t.Errorf("%s should not exist, %v", file, err)
		}
		if want != "" && string(content) != want {
			p.t.Errorf("%s has %q, %v; want %q", file, content, err, want)
		}
	}
}

func document(t *testing.T, lines ...string) storage.Document {
	t.Helper()
	var document storage.Document
	for _, line := range lines {
		key, value, _ := strings.Cut(line, "=")
		if err := document.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}
	return document
}

func (p *place) update() history.Change {
	return history.Change{
		Summary:   history.Summary{Action: history.Update, Subjects: []string{"Sodium"}},
		Removed:   []string{"mods/sodium-1.jar"},
		Placed:    []history.Placement{p.prepared("mods/sodium-2.jar", "two"), p.prepared("scripts/new/a.js", "script")},
		Copied:    []string{"config/sodium.json"},
		Documents: []history.Document{{Name: "addons.conf", After: document(p.t, "ids=a,c", "a=2", "c=1"), Lists: []string{"ids"}}},
	}
}

func newUpdatedPlace(t *testing.T) *place {
	p := newPlace(t)
	p.write("mods/sodium-1.jar", "one")
	p.write("config/sodium.json", "old settings")
	p.write("addons.conf", "ids=a,b\na=1\nb=1\n")
	p.apply(p.update())
	p.require(map[string]string{"mods/sodium-1.jar": "", "mods/sodium-2.jar": "two", "addons.conf": "ids=a,c\na=2\nc=1\n"})
	return p
}

func TestUndoBringsEverythingBack(t *testing.T) {
	p := newUpdatedPlace(t)
	if point := p.last(); point.Action != history.Update || point.Size == 0 || point.IsInterrupted {
		t.Errorf("point is %+v", point)
	}
	p.undo()
	p.require(map[string]string{
		"mods/sodium-1.jar": "one", "mods/sodium-2.jar": "", "scripts/new/a.js": "", "config/sodium.json": "old settings",
		"addons.conf": "ids=a,b\na=1\nb=1\n",
	})
	if _, err := os.Stat(p.path("scripts/new")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the empty folder stayed: %v", err)
	}
	if points, err := p.keeper.Points(p.directory); err != nil || len(points) != 0 {
		t.Errorf("points are %v, %v", points, err)
	}
}

func TestUndoKeepsWhatChangedLater(t *testing.T) {
	p := newUpdatedPlace(t)
	p.write("mods/sodium-2.jar", "changed by the user")
	p.write("config/sodium.json", "new settings")
	p.write("addons.conf", "ids=a,c,d\na=2\nc=1\nd=1\n")

	reversal, err := p.last().Reversal()
	if err != nil || len(reversal.Aside) != 1 || len(reversal.Restored) != 1 {
		t.Errorf("reversal is %+v, %v", reversal, err)
	}
	p.undo()
	p.require(map[string]string{
		"mods/sodium-2.jar": "", "mods/sodium-2.jar.previous": "changed by the user",
		"config/sodium.json": "old settings", "config/sodium.json.previous": "new settings",
		"addons.conf": "ids=a,d,b\na=1\nd=1\nb=1\n",
	})
}

func TestFailedChangeChangesNothing(t *testing.T) {
	p := newPlace(t)
	p.write("mods/sodium-1.jar", "one")
	p.write("mods/sodium-2.jar", "from the user")
	p.write("config/sodium.json", "old settings")
	p.write("addons.conf", "ids=a\n")
	if err := p.keeper.Apply(p.directory, p.update()); err == nil {
		t.Fatal("it replaced a file of the user")
	}
	p.require(map[string]string{"mods/sodium-1.jar": "one", "mods/sodium-2.jar": "from the user", "addons.conf": "ids=a\n"})
	if points, err := p.keeper.Points(p.directory); err != nil || len(points) != 0 {
		t.Errorf("points are %v, %v", points, err)
	}
}

// interrupt makes the last change look like one that the computer did not finish.
func (p *place) interrupt() {
	p.t.Helper()
	records, err := filepath.Glob(p.path(history.Directory + "/*/change.json"))
	if err != nil || len(records) != 1 {
		p.t.Fatalf("records are %v, %v", records, err)
	}
	content, err := os.ReadFile(records[0])
	if err != nil {
		p.t.Fatal(err)
	}
	unfinished := strings.Replace(string(content), `"finished": true`, `"finished": false`, 1)
	if err := os.WriteFile(records[0], []byte(unfinished), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func TestInterruptedChangeIsUndoneFirst(t *testing.T) {
	p := newUpdatedPlace(t)
	p.interrupt()
	// The computer stopped before the second file and the records.
	if err := os.RemoveAll(p.path("scripts")); err != nil {
		t.Fatal(err)
	}
	p.write("addons.conf", "ids=a,b\na=1\nb=1\n")

	if !p.last().IsInterrupted {
		t.Error("the interruption was not noticed")
	}
	if _, isRefused := errors.AsType[history.InterruptedError](p.keeper.Apply(p.directory, p.update())); !isRefused {
		t.Error("another change started")
	}
	p.undo()
	p.require(map[string]string{"mods/sodium-1.jar": "one", "mods/sodium-2.jar": "", "addons.conf": "ids=a,b\na=1\nb=1\n"})
}

// renamed changes a shader that the game has on, together with the mod that writes this choice.
func (p *place) renamed() history.Change {
	p.write("shaderpacks/one.zip.txt", "settings")
	p.write("config/iris.properties", "shaderPack=one.zip\n")
	return history.Change{
		Placed:  []history.Placement{p.prepared("shaderpacks/two.zip", "two")},
		Copied:  []string{"config/iris.properties"},
		Renamed: []history.Renaming{{From: "shaderpacks/one.zip.txt", To: "shaderpacks/two.zip.txt"}},
		Edited:  []history.Edit{{Path: "config/iris.properties", Before: "=one.zip", After: "=two.zip"}},
	}
}

func TestUndoFollowsNames(t *testing.T) {
	p := newPlace(t)
	p.apply(p.renamed())
	p.require(map[string]string{
		"shaderpacks/one.zip.txt": "", "shaderpacks/two.zip.txt": "settings", "config/iris.properties": "shaderPack=two.zip\n",
	})
	reversal, err := p.last().Reversal()
	if err != nil || len(reversal.Restored)+len(reversal.Aside) != 0 {
		t.Errorf("reversal is %+v, %v", reversal, err)
	}
	p.interrupt()
	p.undo()
	p.require(map[string]string{
		"shaderpacks/one.zip.txt": "settings", "shaderpacks/two.zip.txt": "", "config/iris.properties": "shaderPack=one.zip\n",
		"config/iris.properties.previous": "",
	})
}

func TestFailedChangeKeepsNames(t *testing.T) {
	p := newPlace(t)
	change := p.renamed()
	change.Edited = append(change.Edited, history.Edit{Path: "config", Before: "a", After: "b"})
	if err := p.keeper.Apply(p.directory, change); err == nil {
		t.Fatal("it edited a folder")
	}
	p.require(map[string]string{
		"shaderpacks/one.zip.txt": "settings", "shaderpacks/two.zip.txt": "", "shaderpacks/two.zip": "",
		"config/iris.properties": "shaderPack=one.zip\n",
	})
}

func TestOnlyTheLastChangesAreKept(t *testing.T) {
	p := newPlace(t)
	for _, name := range []string{"1", "2", "3", "4", "5", "6", "7"} {
		p.apply(history.Change{
			Summary: history.Summary{Action: history.Install, Subjects: []string{name}},
			Placed:  []history.Placement{p.prepared("mods/"+name+".jar", name)},
		})
	}
	points, err := p.keeper.Points(p.directory)
	if err != nil || len(points) != 5 || points[0].Subjects[0] != "7" || points[4].Subjects[0] != "3" {
		t.Errorf("points are %+v, %v", points, err)
	}
}

func TestEditedRecordCannotLeaveTheInstance(t *testing.T) {
	p := newUpdatedPlace(t)
	records, _ := filepath.Glob(p.path(history.Directory + "/*/change.json"))
	content, _ := os.ReadFile(records[0])
	if err := os.WriteFile(records[0], []byte(strings.Replace(string(content), "mods/sodium-1.jar", "../../evil", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.keeper.Points(p.directory); err == nil {
		t.Error("the path was accepted")
	}
}
