package replica

import (
	"archive/zip"
	"crypto/sha512"
	"encoding/hex"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
)

// File is a file of an instance. It may be outside the instance while the game uses it.
type File struct {
	// Path is relative to the instance, with slashes on every system.
	Path  string
	Size  int64
	entry entry
}

// FilesOf lists everything that an instance has, with the newest version of each file.
func (m Manager) FilesOf(name instance.Name) ([]File, error) {
	if _, err := m.library.Find(name); err != nil {
		return nil, err
	}
	found, err := m.filesOf(name)
	if err != nil {
		return nil, err
	}
	var files []File
	for _, listed := range found {
		if !listed.info.IsDir() {
			files = append(files, File{Path: filepath.ToSlash(listed.path), Size: listed.info.Size(), entry: listed})
		}
	}
	return files, nil
}

// Root is the file or folder of the instance that has it.
func (f File) Root() string { return f.entry.top() }

// CopyTo fails when the file changed after it was listed.
func (f File) CopyTo(destination io.Writer) error { return f.entry.copyContent(destination) }

// AddTo puts the file in an archive and returns its SHA-512.
func (f File) AddTo(archive *zip.Writer, name string) (hash string, err error) {
	header := &zip.FileHeader{Name: name, Method: methodFor(name), Modified: f.entry.info.ModTime()}
	destination, err := archive.CreateHeader(header)
	if err != nil {
		return "", err
	}
	sum := sha512.New()
	if err := f.CopyTo(io.MultiWriter(destination, sum)); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// methodFor does not waste time on what is already compressed.
func methodFor(name string) uint16 {
	compressed := []string{".jar", ".zip", ".png", ".jpg", ".ogg", ".mca", ".gz"}
	if slices.Contains(compressed, strings.ToLower(path.Ext(name))) {
		return zip.Store
	}
	return zip.Deflate
}

// Summarize groups files by what is at the top of the instance.
func Summarize(files []File) []Item {
	var listed tree
	for _, file := range files {
		listed = append(listed, file.entry)
	}
	return listed.items()
}
