package history

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"slices"

	"github.com/3nderXP/elo/internal/storage"
)

// Renaming gives another name to a file that keeps its content.
type Renaming struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Edit replaces a text in a file that the game also writes. Undoing it changes only this text,
// so what the user chose after the change stays.
type Edit struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

func (e Edit) reversed() Edit { return Edit{Path: e.Path, Before: e.After, After: e.Before} }

func (e Edit) in(content []byte) []byte {
	return bytes.ReplaceAll(content, []byte(e.Before), []byte(e.After))
}

func (p Point) edit(edit Edit) error {
	path := p.inInstance(edit.Path)
	information, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	edited := edit.in(content)
	if bytes.Equal(content, edited) {
		return nil
	}
	return errors.Join(storage.WriteFile(path, edited), os.Chmod(path, information.Mode().Perm()))
}

func (p Point) takeBackEdits() error {
	var problems error
	for _, edit := range slices.Backward(p.record.Edited) {
		problems = errors.Join(problems, p.edit(edit.reversed()))
	}
	return problems
}

// takeBackNames never replaces a file that got the old name after the change.
func (k Keeper) takeBackNames(point Point) error {
	for _, renamed := range point.record.Renamed {
		_, err := os.Lstat(point.inInstance(renamed.From))
		if err == nil {
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		err = k.files.Move(point.inInstance(renamed.To), point.inInstance(renamed.From))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
