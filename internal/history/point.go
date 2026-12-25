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
	"strings"
	"time"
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
		if !isPoint(entry) {
			continue
		}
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

// isPoint leaves out what file managers write, and what waits to be deleted.
func isPoint(entry fs.DirEntry) bool {
	return entry.IsDir() && !strings.HasPrefix(entry.Name(), ".")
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
		problems = errors.Join(problems, point.forget())
	}
	return problems
}

// forgottenPrefix marks a point that is not needed anymore.
const forgottenPrefix = ".forgotten-"

// forget gives the point another name first. A deletion can stop halfway, and half a point
// cannot be undone.
func (p Point) forget() error {
	forgotten := filepath.Join(filepath.Dir(p.path), forgottenPrefix+filepath.Base(p.path))
	if err := os.Rename(p.path, forgotten); err != nil {
		return err
	}
	deleteForgotten(filepath.Dir(p.path))
	return nil
}

// deleteForgotten ignores errors: what cannot be deleted is only wasted space.
func deleteForgotten(parent string) {
	entries, _ := os.ReadDir(parent)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), forgottenPrefix) {
			_ = os.RemoveAll(filepath.Join(parent, entry.Name()))
		}
	}
}

// nextOrder does not trust the clock, which may go back.
func nextOrder(parent string) (int, error) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return 0, err
	}
	last := 0
	for _, entry := range entries {
		number, _, _ := strings.Cut(strings.TrimPrefix(entry.Name(), forgottenPrefix), "-")
		order, err := strconv.Atoi(number)
		if err == nil {
			last = max(last, order)
		}
	}
	return last + 1, nil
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
		if p.isUntouched(placed.Path) || !hasFolder(p.inInstance(placed.Path)) {
			continue
		}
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
