package history

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/3nderXP/elo/internal/storage"
)

// mostPoints is how many changes can be undone. Older ones are deleted by the next change.
const mostPoints = 5

// Point is a change that can be undone.
type Point struct {
	Summary
	At time.Time
	// IsInterrupted tells that the change, or its undoing, did not reach the end.
	IsInterrupted bool
	// Size is what the kept files take on the disk, in bytes.
	Size      int64
	directory string
	path      string
	record    record
}

// Points returns the newest first.
func (k Keeper) Points(directory string) ([]Point, error) {
	parent := filepath.Join(directory, Directory)
	entries, err := os.ReadDir(parent)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var points []Point
	for _, entry := range slices.Backward(entries) {
		point, err := readPoint(directory, filepath.Join(parent, entry.Name()))
		// Without a record, the change stopped before it touched the instance.
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, nil
}

func readPoint(directory, path string) (Point, error) {
	content, err := os.ReadFile(filepath.Join(path, recordFile))
	if err != nil {
		return Point{}, err
	}
	point := Point{directory: directory, path: path}
	if err := json.Unmarshal(content, &point.record); err != nil {
		return Point{}, err
	}
	for _, kept := range point.record.paths() {
		if !filepath.IsLocal(filepath.FromSlash(kept)) {
			return Point{}, fs.ErrInvalid
		}
	}
	point.Summary, point.At, point.IsInterrupted = point.record.Summary, point.record.At, !point.record.IsFinished
	point.Size, err = sizeOf(path)
	return point, err
}

func (r record) paths() []string {
	paths := slices.Concat(r.Removed, r.Copied)
	for _, placed := range r.Placed {
		paths = append(paths, placed.Path)
	}
	for _, renamed := range r.Renamed {
		paths = append(paths, renamed.From, renamed.To)
	}
	for _, edit := range r.Edited {
		paths = append(paths, edit.Path)
	}
	for _, document := range r.Documents {
		paths = append(paths, document.Name)
	}
	return paths
}

func sizeOf(directory string) (size int64, err error) {
	err = filepath.WalkDir(directory, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		size += info.Size()
		return nil
	})
	return size, err
}

// forgetOld receives the points from before the last change.
func forgetOld(points []Point) error {
	if len(points) < mostPoints {
		return nil
	}
	var problems error
	for _, point := range points[mostPoints-1:] {
		problems = errors.Join(problems, os.RemoveAll(point.path))
	}
	return problems
}

func (p Point) inInstance(path string) string {
	return filepath.Join(p.directory, filepath.FromSlash(path))
}

func (p Point) in(folder, path string) string {
	return filepath.Join(p.path, folder, filepath.FromSlash(path))
}

// Reversal tells what undoing a change means for the files that changed after it.
type Reversal struct {
	Point
	// Aside has files that will be kept with another name.
	Aside []string
	// Restored has copies that go back to their place.
	Restored []string
}

func (p Point) Reversal() (Reversal, error) {
	reversal := Reversal{Point: p}
	for _, placed := range p.record.Placed {
		hash, exists, err := hashOf(p.inInstance(placed.Path))
		if err != nil {
			return reversal, err
		}
		if exists && hash != placed.SHA512 {
			reversal.Aside = append(reversal.Aside, placed.Path)
		}
	}
	for _, copied := range p.record.Copied {
		differs, err := p.differs(copied)
		if err != nil {
			return reversal, err
		}
		if differs {
			reversal.Restored = append(reversal.Restored, copied)
		}
	}
	return reversal, nil
}

func (p Point) differs(copied string) (bool, error) {
	before, err := os.ReadFile(p.in(copiesFolder, copied))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	now, err := os.ReadFile(p.inInstance(copied))
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	for _, edit := range slices.Backward(p.record.Edited) {
		if edit.Path == copied {
			now = edit.reversed().in(now)
		}
	}
	return !bytes.Equal(now, before), err
}

// Undo can be repeated after an interruption. The caller must have the lock.
func (k Keeper) Undo(point Point) error {
	if err := errors.Join(point.write(false), point.takeBackEdits(), k.takeBackNames(point)); err != nil {
		return err
	}
	for _, placed := range point.record.Placed {
		if err := k.withdraw(point.inInstance(placed.Path), placed.SHA512); err != nil {
			return err
		}
		removeEmptyParents(point.directory, placed.Path)
	}
	for _, removed := range point.record.Removed {
		if err := k.bringBack(point.in(filesFolder, removed), point.inInstance(removed)); err != nil {
			return err
		}
	}
	for _, copied := range point.record.Copied {
		differs, err := point.differs(copied)
		if err != nil {
			return err
		}
		if !differs {
			continue
		}
		if err := k.bringBack(point.in(copiesFolder, copied), point.inInstance(copied)); err != nil {
			return err
		}
	}
	if err := point.restoreDocuments(); err != nil {
		return err
	}
	return os.RemoveAll(point.path)
}

// withdraw deletes a file that can be downloaded again, and keeps one that changed.
func (k Keeper) withdraw(path, expected string) error {
	hash, exists, err := hashOf(path)
	if err != nil || !exists {
		return err
	}
	if hash != expected {
		return k.setAside(path)
	}
	return os.Remove(path)
}

func (k Keeper) bringBack(kept, destination string) error {
	if _, err := os.Lstat(kept); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := k.setAside(destination); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	return k.files.Move(kept, destination)
}

// setAside gives a file the name that Elo also uses for what the game replaces.
func (k Keeper) setAside(path string) error {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	free := path + ".previous"
	for number := 2; ; number++ {
		if _, err := os.Lstat(free); errors.Is(err, fs.ErrNotExist) {
			return k.files.Move(path, free)
		}
		free = path + ".previous-" + strconv.Itoa(number)
	}
}

// removeEmptyParents keeps the first folder, which may be one that every instance has.
func removeEmptyParents(directory, path string) {
	parent := filepath.Dir(filepath.FromSlash(path))
	for filepath.Dir(parent) != "." {
		if err := os.Remove(filepath.Join(directory, parent)); err != nil {
			return
		}
		parent = filepath.Dir(parent)
	}
}

// restoreDocuments keeps what other commands wrote after the change.
func (p Point) restoreDocuments() error {
	for _, kept := range p.record.Documents {
		before, beforeErr := storage.ReadDocument(p.in(beforeFolder, kept.Name))
		after, afterErr := storage.ReadDocument(p.in(afterFolder, kept.Name))
		current, err := storage.ReadDocument(p.inInstance(kept.Name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := errors.Join(beforeErr, afterErr, err); err != nil {
			return err
		}
		if err := errors.Join(current.Revert(before, after, kept.Lists), current.Write(p.inInstance(kept.Name))); err != nil {
			return err
		}
	}
	return nil
}

func hashOf(path string) (hash string, exists bool, err error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	defer file.Close()
	sum := sha512.New()
	_, err = io.Copy(sum, file)
	return hex.EncodeToString(sum.Sum(nil)), true, err
}

func copyFile(source, destination string) error {
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	return os.WriteFile(destination, content, 0o644)
}
