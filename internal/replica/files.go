package replica

import (
	"archive/zip"
	"io"
	"path/filepath"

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
func (f File) CopyTo(destination io.Writer) error {
	return f.entry.read(func(content io.Reader) error {
		_, err := io.Copy(destination, content)
		return err
	})
}

// AddTo puts the file in an archive.
func (f File) AddTo(archive *zip.Writer, name string, meter *Meter) error {
	method, err := methodFor(f.entry.source, f.Size)
	if err != nil {
		return err
	}
	destination, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: f.entry.info.ModTime()})
	if err != nil {
		return err
	}
	return f.entry.copyContent(destination, meter)
}

// SizeOf is what the files need before they are compressed.
func SizeOf(files []File) int64 {
	var total int64
	for _, file := range files {
		total += file.Size
	}
	return total
}

// Summarize groups files by what is at the top of the instance.
func Summarize(files []File) []Item {
	var listed tree
	for _, file := range files {
		listed = append(listed, file.entry)
	}
	return listed.items()
}
