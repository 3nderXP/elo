package parcel

import (
	"archive/zip"
	"context"
	"encoding/json"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/storage"
)

// Export is a checked export that waits for the user's confirmation.
type Export struct {
	Path  string
	Items []replica.Item
	// LeftOut has files whose names do not work on every system.
	LeftOut []string

	name    instance.Name
	manager Manager
}

func (m Manager) PlanExport(name instance.Name, path string) (Export, error) {
	if err := storage.CheckNewFile(path); err != nil {
		return Export{}, err
	}
	listed, err := m.contents.FilesOf(name)
	if err != nil {
		return Export{}, err
	}
	files, leftOut := portable(listed)
	return Export{Path: path, Items: replica.Summarize(files), LeftOut: leftOut, name: name, manager: m}, nil
}

// portable leaves out what an import would refuse. Many disks ignore letter case.
func portable(listed []replica.File) (files []replica.File, leftOut []string) {
	seen := map[string]bool{}
	for _, file := range listed {
		folded := strings.ToLower(file.Path)
		if !accepts(file.Path) || seen[folded] {
			leftOut = append(leftOut, file.Path)
			continue
		}
		seen[folded] = true
		files = append(files, file)
	}
	return files, leftOut
}

func (e Export) Size() int64 { return sizeOf(e.Items) }

// Apply holds the lock, so that nothing moves the files meanwhile.
func (e Export) Apply(ctx context.Context, report func(addon.Progress)) error {
	return e.manager.exclusively(func() error {
		listed, err := e.manager.contents.FilesOf(e.name)
		if err != nil {
			return err
		}
		described, err := e.manager.library.Describe(e.name)
		if err != nil {
			return err
		}
		files, _ := portable(listed)
		return storage.WriteZip(e.Path, e.manager.files.Move, func(archive *zip.Writer) error {
			return fill(ctx, archive, newManifest(e.name, described), files, addon.EachPercent(report))
		})
	})
}

func fill(ctx context.Context, archive *zip.Writer, described manifest, files []replica.File, report func(addon.Progress)) error {
	for i, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		report(addon.Progress{Name: file.Root(), Done: i, Total: len(files)})
		hash, err := file.AddTo(archive, contentFolder+file.Path)
		if err != nil {
			return err
		}
		described.Files = append(described.Files, packedFile{Path: file.Path, Size: file.Size, SHA512: hash})
	}
	content, err := archive.Create(manifestFile)
	if err != nil {
		return err
	}
	return json.NewEncoder(content).Encode(described)
}
