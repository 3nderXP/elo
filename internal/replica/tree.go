package replica

import (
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
		items[position].Size += found.info.Size()
	}
	return items
}

func (t tree) copyTo(ctx context.Context, directory string, report func(addon.Progress)) error {
	shown := -1
	for i, next := range t {
		if err := ctx.Err(); err != nil {
			return err
		}
		if percent := 100 * i / len(t); percent != shown {
			shown = percent
			report(addon.Progress{Name: next.top(), Done: i, Total: len(t)})
		}
		if err := next.copyTo(filepath.Join(directory, next.path)); err != nil {
			return err
		}
	}
	return nil
}

func (e entry) copyTo(destination string) error {
	if e.info.IsDir() {
		return os.MkdirAll(destination, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	if err := e.copyContent(destination); err != nil {
		return err
	}
	// A game that is open may write during the copy.
	now, err := os.Stat(e.source)
	if err != nil {
		return err
	}
	if now.Size() != e.info.Size() || !now.ModTime().Equal(e.info.ModTime()) {
		return link.ChangedError{Path: e.source}
	}
	return os.Chtimes(destination, now.ModTime(), now.ModTime())
}

func (e entry) copyContent(destination string) error {
	from, err := os.Open(e.source)
	if err != nil {
		return err
	}
	defer from.Close()
	// The owner must be able to change the copy, even of a protected file.
	to, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, e.info.Mode().Perm()|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(to, from)
	return errors.Join(err, to.Close())
}
