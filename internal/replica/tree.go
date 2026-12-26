package replica

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/link"
)

// Item is a file or a folder at the top of an instance, with everything inside.
type Item struct {
	Path  string
	Files int
	Size  int64
}

// entry is a file or folder to copy. Its path is relative to the instance.
type entry struct {
	path   string
	source string
	info   fs.FileInfo
	// edited replaces the content of the source, unless it is nil.
	edited []byte
}

func (e entry) size() int64 {
	if e.edited != nil {
		return int64(len(e.edited))
	}
	return e.info.Size()
}

func (e entry) top() string {
	first, _, _ := strings.Cut(filepath.ToSlash(e.path), "/")
	return first
}

func (e entry) isInside(path string) bool {
	return e.path == path || strings.HasPrefix(e.path, path+string(filepath.Separator))
}

// tree has every folder before what is inside it.
type tree []entry

// read lists a file or folder. It follows links, because a copied link would lead both
// copies to the same worlds.
func read(path, source string) (tree, error) {
	return readInside(path, source, nil)
}

func readInside(path, source string, parents []fs.FileInfo) (tree, error) {
	info, err := os.Stat(source)
	if isBrokenLink(source, err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	found := tree{{path: path, source: source, info: info}}
	if info.Mode().IsRegular() {
		return found, nil
	}
	isSame := func(parent fs.FileInfo) bool { return os.SameFile(parent, info) }
	if !info.IsDir() || slices.ContainsFunc(parents, isSame) {
		return nil, nil
	}
	children, err := os.ReadDir(source)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		if strings.HasPrefix(child.Name(), link.TemporaryPrefix) {
			continue
		}
		inside, err := readInside(filepath.Join(path, child.Name()), filepath.Join(source, child.Name()), append(parents, info))
		if err != nil {
			return nil, err
		}
		found = append(found, inside...)
	}
	return found, nil
}

func isBrokenLink(path string, err error) bool {
	if !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	_, err = os.Lstat(path)
	return err == nil
}

// replace puts other files where the tree has a path.
func (t tree) replace(path string, other tree) tree {
	kept := slices.DeleteFunc(t, func(e entry) bool { return e.isInside(path) })
	return append(kept, other...)
}

// items leaves out folders with nothing inside.
func (t tree) items() []Item {
	var items []Item
	for _, found := range t {
		if found.info.IsDir() {
			continue
		}
		position := slices.IndexFunc(items, func(item Item) bool { return item.Path == found.top() })
		if position < 0 {
			position = len(items)
			items = append(items, Item{Path: found.top()})
		}
		items[position].Files++
		items[position].Size += found.size()
	}
	return items
}

func (t tree) size() int64 {
	var total int64
	for _, found := range t {
		if !found.info.IsDir() {
			total += found.size()
		}
	}
	return total
}

func (t tree) copyTo(ctx context.Context, directory string, report func(addon.Progress)) error {
	meter := NewMeter(ctx, t.size(), report)
	for _, next := range t {
		if err := next.copyTo(filepath.Join(directory, next.path), meter); err != nil {
			return err
		}
	}
	return nil
}

func (e entry) copyTo(destination string, meter *Meter) error {
	if e.info.IsDir() {
		return os.MkdirAll(destination, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	// The owner must be able to change the copy, even of a protected file.
	file, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, e.info.Mode().Perm()|0o600)
	if err != nil {
		return err
	}
	if err := errors.Join(e.copyContent(file, meter), file.Close()); err != nil {
		return err
	}
	return os.Chtimes(destination, e.info.ModTime(), e.info.ModTime())
}

func (e entry) copyContent(destination io.Writer, meter *Meter) error {
	return e.read(func(content io.Reader) error {
		_, err := meter.Copy(e.top(), destination, content)
		return err
	})
}

// read checks the file again, because a game that is open may write meanwhile.
func (e entry) read(use func(io.Reader) error) error {
	if e.edited != nil {
		return use(bytes.NewReader(e.edited))
	}
	file, err := os.Open(e.source)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := use(file); err != nil {
		return err
	}
	now, err := os.Stat(e.source)
	if err != nil {
		return err
	}
	if now.Size() != e.info.Size() || !now.ModTime().Equal(e.info.ModTime()) {
		return link.ChangedError{Path: e.source}
	}
	return nil
}
