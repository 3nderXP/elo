// Package history changes the files of an instance and keeps what is needed to undo it.
package history

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/3nderXP/elo/internal/storage"
)

// Directory is inside each instance, so that files move without being copied.
const Directory = ".elo-history"

const (
	recordFile = "change.json"

	// Folders of a point.
	filesFolder  = "files"
	copiesFolder = "copies"
	beforeFolder = "before"
	afterFolder  = "after"
)

type Action string

const (
	Install       Action = "install"
	Update        Action = "update"
	Remove        Action = "remove"
	ChangeVersion Action = "change-version"
	UpdateModpack Action = "update-modpack"
)

// Summary tells the user what a change was.
type Summary struct {
	Action   Action   `json:"action"`
	Subjects []string `json:"subjects"`
}

// Change is known completely before it starts, so an interruption can be undone. Paths are
// relative to the instance, with slashes.
type Change struct {
	Summary
	Removed []string
	Placed  []Placement
	// Copied has files that the game may write again after the change.
	Copied []string
	// Renamed and Edited make the game find what got another name.
	Renamed   []Renaming
	Edited    []Edit
	Documents []Document
}

// Placement puts a prepared file in the instance.
type Placement struct {
	Source string `json:"-"`
	Path   string `json:"path"`
	SHA512 string `json:"sha512"`
}

// Document is a .conf file of the instance after the change.
type Document struct {
	Name  string           `json:"name"`
	After storage.Document `json:"-"`
	// Lists has the keys whose values are separated by commas.
	Lists []string `json:"lists"`
}

// record is what the disk knows about a change.
type record struct {
	Summary
	At         time.Time   `json:"at"`
	IsFinished bool        `json:"finished"`
	Removed    []string    `json:"removed"`
	Placed     []Placement `json:"placed"`
	Copied     []string    `json:"copied"`
	Renamed    []Renaming  `json:"renamed"`
	Edited     []Edit      `json:"edited"`
	Documents  []Document  `json:"documents"`
}

// InterruptedError refuses a new change while another waits to be undone.
type InterruptedError struct{ Instance string }

func (e InterruptedError) Error() string { return "a change was interrupted in " + e.Instance }

// Files moves files. Move must never overwrite.
type Files interface {
	Move(source, destination string) error
}

// Keeper makes changes. The caller must have the lock.
type Keeper struct {
	files Files
	now   func() time.Time
}

func NewKeeper(files Files, now func() time.Time) Keeper {
	return Keeper{files: files, now: now}
}

// Apply does everything or nothing. Whatever it replaces stays in the history.
func (k Keeper) Apply(directory string, change Change) error {
	points, err := k.Points(directory)
	if err != nil {
		return err
	}
	if len(points) > 0 && points[0].IsInterrupted {
		return InterruptedError{Instance: filepath.Base(directory)}
	}
	point, err := k.prepare(directory, change)
	if err != nil {
		return errors.Join(err, os.RemoveAll(point.path))
	}
	moves := moves{files: k.files}
	if err := moves.carryOut(point, change); err != nil {
		return errors.Join(err, point.takeBackEdits(), moves.takeBack(), point.restoreDocuments(), os.RemoveAll(point.path))
	}
	if err := point.write(true); err != nil {
		return err
	}
	return forgetOld(points)
}

// prepare writes what the change will do before anything moves.
func (k Keeper) prepare(directory string, change Change) (Point, error) {
	parent := filepath.Join(directory, Directory)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return Point{}, err
	}
	at := k.now().UTC()
	path, err := os.MkdirTemp(parent, at.Format("20060102T150405.000000Z")+"-*")
	if err != nil {
		return Point{}, err
	}
	point := Point{directory: directory, path: path, Summary: change.Summary, At: at, record: record{
		Summary: change.Summary, At: at,
		Removed: change.Removed, Placed: change.Placed, Copied: change.Copied,
		Renamed: change.Renamed, Edited: change.Edited, Documents: change.Documents,
	}}
	for _, document := range change.Documents {
		if err := point.keepDocument(document); err != nil {
			return point, err
		}
	}
	for _, copied := range change.Copied {
		if err := copyFile(point.inInstance(copied), point.in(copiesFolder, copied)); err != nil {
			return point, err
		}
	}
	return point, point.write(false)
}

func (p Point) keepDocument(document Document) error {
	before, err := storage.ReadDocument(p.inInstance(document.Name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return errors.Join(
		writeDocument(before, p.in(beforeFolder, document.Name)),
		writeDocument(document.After, p.in(afterFolder, document.Name)),
	)
}

func writeDocument(document storage.Document, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return document.Write(path)
}

func (p Point) write(isFinished bool) error {
	p.record.IsFinished = isFinished
	content, err := json.MarshalIndent(p.record, "", "  ")
	if err != nil {
		return err
	}
	return storage.WriteFile(filepath.Join(p.path, recordFile), append(content, '\n'))
}

// moves remembers what was moved, to take it back when a change fails.
type moves struct {
	files Files
	done  [][2]string
}

func (m *moves) carryOut(point Point, change Change) error {
	for _, removed := range change.Removed {
		err := m.move(point.inInstance(removed), point.in(filesFolder, removed))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for _, placed := range change.Placed {
		if err := m.move(placed.Source, point.inInstance(placed.Path)); err != nil {
			return err
		}
	}
	for _, renamed := range change.Renamed {
		err := m.move(point.inInstance(renamed.From), point.inInstance(renamed.To))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for _, edit := range change.Edited {
		if err := point.edit(edit); err != nil {
			return err
		}
	}
	for _, document := range change.Documents {
		if err := document.After.Write(point.inInstance(document.Name)); err != nil {
			return err
		}
	}
	return nil
}

func (m *moves) move(source, destination string) error {
	if _, err := os.Lstat(source); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	if err := m.files.Move(source, destination); err != nil {
		return err
	}
	m.done = append(m.done, [2]string{source, destination})
	return nil
}

func (m *moves) takeBack() error {
	var problems error
	for i := len(m.done) - 1; i >= 0; i-- {
		problems = errors.Join(problems, m.files.Move(m.done[i][1], m.done[i][0]))
	}
	return problems
}
