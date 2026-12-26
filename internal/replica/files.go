package replica

import (
	"archive/zip"
	"io"
	"path/filepath"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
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
	found, err = m.withSharedSettings(found)
	if err != nil {
		return nil, err
	}
	var files []File
	for _, listed := range found {
		if !listed.info.IsDir() {
			files = append(files, fileOf(listed))
		}
	}
	return files, nil
}

func fileOf(listed entry) File {
	return File{Path: filepath.ToSlash(listed.path), Size: listed.size(), entry: listed}
}

// withSharedSettings adds the settings that the user keeps in .minecraft for every instance,
// because the instance is played with them.
func (m Manager) withSharedSettings(files tree) (tree, error) {
	chosen, err := settings.Load(m.home)
	if err != nil {
		return nil, err
	}
	minecraft, err := chosen.MinecraftDirectory()
	if err != nil {
		return files, nil
	}
	ownerships := instance.OwnershipsIn(chosen)
	for _, path := range instance.SettingsFiles() {
		var shared tree
		if ownerships.Of(path) != instance.Common {
			continue
		}
		if err := m.add(&shared, minecraft, path); err != nil {
			return nil, err
		}
		if len(shared) > 0 {
			files = files.replace(path, shared)
		}
	}
	return files, nil
}

// For returns the file as an audience may see it.
func (f File) For(audience instance.Audience) (File, error) {
	if !instance.IsSettingsFile(f.Path) {
		return f, nil
	}
	var content []byte
	err := f.entry.read(func(original io.Reader) (err error) {
		content, err = io.ReadAll(original)
		return err
	})
	f.entry.edited = audience.Redact(content)
	return fileOf(f.entry), err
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
