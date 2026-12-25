package addon

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
)

// exchange moves old files to a backup and new ones to their place, and can take back
// everything it did.
type exchange struct {
	files     Files
	directory string
	staging   string
	backup    string
	moves     []move
}

type move struct {
	source      string
	destination string
}

func stagedFile(staging string, key Key) string {
	// The name of the file is not used, because two types may share it.
	return filepath.Join(staging, hashText(string(key)))
}

func (e *exchange) replace(change Change) error {
	if err := e.retire(change.Current); err != nil {
		return err
	}
	destination := change.Target.File.in(e.directory)
	if _, err := os.Lstat(destination); err == nil {
		// Only an identical file is accepted by the plan. See isFreeFor.
		if state, err := physicalState(change.Target, e.directory); err != nil || state != Managed {
			return errors.Join(err, ChangedError{File: change.Target.File})
		}
		return nil
	}
	return e.move(stagedFile(e.staging, change.Target.Key), destination)
}

// retire moves a file to the backup, if there is one.
func (e *exchange) retire(record Record) error {
	if !record.File.isValid() {
		return nil
	}
	source := record.File.in(e.directory)
	if _, err := os.Lstat(source); os.IsNotExist(err) {
		return nil
	}
	return e.move(source, filepath.Join(e.backup, "files", string(record.File.Type), record.File.Name))
}

func (e *exchange) move(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	if err := e.files.Move(source, destination); err != nil {
		return err
	}
	e.moves = append(e.moves, move{source: source, destination: destination})
	return nil
}

func (e *exchange) undo() error {
	var problems error
	for _, done := range slices.Backward(e.moves) {
		problems = errors.Join(problems, e.files.Move(done.destination, done.source))
	}
	return problems
}
