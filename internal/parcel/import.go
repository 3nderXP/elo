package parcel

import (
	"archive/zip"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/replica"
)

// Parcel is a checked file with an instance.
type Parcel struct {
	Name   string
	Target instance.Target
	Items  []replica.Item

	path     string
	manifest manifest
}

func (p Parcel) Size() int64 { return sizeOf(p.Items) }

// Open checks names and sizes. The content is checked as it is extracted.
func Open(path string) (Parcel, error) {
	info, err := os.Stat(path)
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
	return Parcel{
		Name:     described.Name,
		Target:   described.describe().Target,
		Items:    described.items(),
		path:     path,
		manifest: described,
	}, nil
}

func manifestOf(archive *zip.ReadCloser) (manifest, error) {
	content, err := archive.Open(manifestFile)
	if err != nil {
		return manifest{}, err
	}
	defer content.Close()
	described, err := readManifest(content)
	if err != nil {
		return manifest{}, err
	}
	return described, described.checkEntries(archive.File)
}

// checkEntries requires exactly the files that the manifest announces.
func (m manifest) checkEntries(entries []*zip.File) error {
	sizes := map[string]uint64{}
	for _, entry := range entries {
		if entry.Name == manifestFile || entry.FileInfo().IsDir() {
			continue
		}
		if !entry.Mode().IsRegular() {
			return errInvalid
		}
		sizes[entry.Name] = entry.UncompressedSize64
	}
	for _, file := range m.Files {
		size, exists := sizes[contentFolder+file.Path]
		if !exists || size != uint64(file.Size) {
			return errInvalid
		}
		delete(sizes, contentFolder+file.Path)
	}
	if len(sizes) > 0 {
		return errInvalid
	}
	return nil
}

func (m manifest) items() []replica.Item {
	var items []replica.Item
	for _, file := range m.Files {
		root, _, _ := strings.Cut(file.Path, "/")
		at := slices.IndexFunc(items, func(item replica.Item) bool { return item.Path == root })
		if at < 0 {
			at = len(items)
			items = append(items, replica.Item{Path: root})
		}
		items[at].Files++
		items[at].Size += file.Size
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
	if err := i.extract(ctx, staging, addon.EachPercent(report)); err != nil {
		return explained(err, i.path)
	}
	return i.manager.exclusively(func() error {
		return i.manager.library.Adopt(i.Instance, staging, i.manifest.describe())
	})
}

func (i Import) extract(ctx context.Context, directory string, report func(addon.Progress)) error {
	archive, err := zip.OpenReader(i.path)
	if err != nil {
		return err
	}
	defer archive.Close()
	for done, file := range i.manifest.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		root, _, _ := strings.Cut(file.Path, "/")
		report(addon.Progress{Name: root, Done: done, Total: len(i.manifest.Files)})
		if err := file.extract(archive, directory); err != nil {
			return err
		}
	}
	return nil
}

func (f packedFile) extract(archive *zip.ReadCloser, directory string) error {
	content, err := archive.Open(contentFolder + f.Path)
	if err != nil {
		return err
	}
	defer content.Close()
	path := filepath.Join(directory, filepath.FromSlash(f.Path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	sum := sha512.New()
	// One byte more reveals a file that is longer than it announced.
	size, err := io.Copy(io.MultiWriter(file, sum), io.LimitReader(content, f.Size+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if size != f.Size || hex.EncodeToString(sum.Sum(nil)) != f.SHA512 {
		return errInvalid
	}
	return nil
}
