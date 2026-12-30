package parcel

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/storage"
)

// Parcel is a checked file with an instance.
type Parcel struct {
	Name   string
	Target instance.Target
	Items  []replica.Item

	path     string
	manifest manifest
	files    []packedFile
}

type packedFile struct {
	path string
	size int64
}

func (f packedFile) root() string {
	root, _, _ := strings.Cut(f.path, "/")
	return root
}

func (p Parcel) Size() int64 { return sizeOf(p.Items) }

// Open checks names and sizes. The content is checked as it is extracted.
func Open(path string) (Parcel, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Parcel{}, storage.FileNotFoundError{Path: path}
	}
	if err != nil || !info.Mode().IsRegular() || filepath.Ext(path) != Extension {
		return Parcel{}, InvalidParcelError{Path: path}
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return Parcel{}, InvalidParcelError{Path: path}
	}
	defer archive.Close()
	if err := modpack.CheckEntries(archive.File); err != nil {
		return Parcel{}, err
	}
	described, err := manifestOf(archive)
	if err != nil {
		return Parcel{}, explained(err, path)
	}
	files, err := filesOf(archive.File)
	if err != nil {
		return Parcel{}, explained(err, path)
	}
	return Parcel{
		Name:     described.Name,
		Target:   described.target(),
		Items:    itemsOf(files),
		path:     path,
		manifest: described,
		files:    files,
	}, nil
}

func manifestOf(archive *zip.ReadCloser) (manifest, error) {
	content, err := archive.Open(manifestFile)
	if err != nil {
		return manifest{}, err
	}
	defer content.Close()
	return readManifest(content)
}

// filesOf refuses everything that an export would not have written.
func filesOf(entries []*zip.File) ([]packedFile, error) {
	var files []packedFile
	for _, entry := range entries {
		if entry.Name == manifestFile || entry.FileInfo().IsDir() {
			continue
		}
		path, isContent := strings.CutPrefix(entry.Name, contentFolder)
		if !isContent || !entry.Mode().IsRegular() || entry.UncompressedSize64 > math.MaxInt64 {
			return nil, errInvalid
		}
		if !accepts(path) {
			return nil, modpack.UnsafePathError{Path: path}
		}
		files = append(files, packedFile{path: path, size: int64(entry.UncompressedSize64)})
	}
	return files, nil
}

func itemsOf(files []packedFile) []replica.Item {
	var items []replica.Item
	for _, file := range files {
		at := slices.IndexFunc(items, func(item replica.Item) bool { return item.Path == file.root() })
		if at < 0 {
			at = len(items)
			items = append(items, replica.Item{Path: file.root()})
		}
		items[at].Files++
		items[at].Size += file.size
	}
	return items
}

// Import is a checked import that waits for the user's confirmation.
type Import struct {
	Parcel
	Instance instance.Name
	manager  Manager
}

func (m Manager) PlanImport(name instance.Name, opened Parcel) (Import, error) {
	return Import{Parcel: opened, Instance: name, manager: m}, m.library.CheckAvailable(name)
}

// Apply prepares everything in a separate directory, so a failure leaves nothing behind.
func (i Import) Apply(ctx context.Context, report func(addon.Progress)) error {
	instances := i.manager.home.InstancesDirectory()
	if err := os.MkdirAll(instances, 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(instances, link.TemporaryPrefix+"parcel-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := i.extract(staging, replica.NewMeter(ctx, i.Size(), report)); err != nil {
		return explained(err, i.path)
	}
	return i.manager.exclusively(func() error {
		return i.manager.library.Adopt(i.Instance, staging, i.manifest.describe(i.files))
	})
}

func (i Import) extract(directory string, meter *replica.Meter) error {
	archive, err := zip.OpenReader(i.path)
	if err != nil {
		return err
	}
	defer archive.Close()
	for _, file := range i.files {
		if err := file.extract(archive, directory, meter); err != nil {
			return err
		}
	}
	return nil
}

// extract finds damage, because the zip has a checksum of each file.
func (f packedFile) extract(archive *zip.ReadCloser, directory string, meter *replica.Meter) error {
	content, err := archive.Open(contentFolder + f.path)
	if err != nil {
		return err
	}
	defer content.Close()
	path := filepath.Join(directory, filepath.FromSlash(f.path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	// One byte more reveals a file that is longer than it announced.
	size, err := meter.Copy(f.root(), file, io.LimitReader(content, f.size+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if size != f.size {
		return errInvalid
	}
	return nil
}
