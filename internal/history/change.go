// Package history changes the files of an instance and keeps what is needed to undo it.
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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
	TurnOff       Action = "turn-off"
	TurnOn        Action = "turn-on"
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

// Files changes files. Move must never overwrite, and SettleMove must finish or undo a Move
// that was interrupted. SyncDirectory makes sure that new names are on the disk.
type Files interface {
	Move(source, destination string) error
	SettleMove(source, destination string) error
	SyncDirectory(path string) error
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
	if slices.ContainsFunc(points, func(point Point) bool { return point.IsInterrupted }) {
		return InterruptedError{Instance: filepath.Base(directory)}
	}
	point, err := k.prepare(directory, change)
	if err != nil {
		return errors.Join(err, os.RemoveAll(point.path))
	}
	moves := moves{files: k.files}
	if err := moves.carryOut(point); err != nil {
		return errors.Join(err, moves.giveUp(point))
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
	deleteForgotten(parent)
	order, err := nextOrder(parent)
	if err != nil {
		return Point{}, err
	}
	at := k.now().UTC()
	path := filepath.Join(parent, fmt.Sprintf("%06d-%s", order, at.Format("20060102T150405Z")))
	if err := os.Mkdir(path, 0o755); err != nil {
		return Point{}, err
	}
	point := Point{directory: directory, path: path, Summary: change.Summary, At: at, record: record{
		Summary: change.Summary, At: at,
		Removed: present(directory, change.Removed), Placed: change.Placed, Copied: change.Copied,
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
	// The record must survive a power cut that happens after the first move.
	return point, errors.Join(point.write(false), k.files.SyncDirectory(path), k.files.SyncDirectory(parent))
}

// present leaves out what does not exist, so an undo knows that the rest must come back.
func present(directory string, paths []string) []string {
	var found []string
	for _, path := range paths {
		_, err := os.Lstat(filepath.Join(directory, filepath.FromSlash(path)))
		if err == nil && !slices.Contains(found, path) {
			found = append(found, path)
		}
	}
	return found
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

func (m *moves) carryOut(point Point) error {
	change := point.record
	for _, removed := range change.Removed {
		if err := m.move(point.inInstance(removed), point.in(filesFolder, removed)); err != nil {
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

// giveUp keeps the record when something could not go back, because it still can later.
func (m *moves) giveUp(point Point) error {
	if err := errors.Join(point.takeBackEdits(), m.takeBack(), point.restoreDocuments(nil)); err != nil {
		return err
	}
	return point.forget()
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
