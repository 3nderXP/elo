package parcel

import (
	"archive/zip"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/storage"
)

// Order says what to put in a file, and who it is for.
type Order struct {
	Instance instance.Name
	Path     string
	instance.Audience
}

// Export is a checked export that waits for the user's confirmation.
type Export struct {
	Order
	Items []replica.Item
	// LeftOut has the folders that the audience does not receive, and files whose names do
	// not work on every system.
	LeftOut []string

	manager Manager
}

func (m Manager) PlanExport(order Order) (Export, error) {
	if err := storage.CheckNewFile(order.Path); err != nil {
		return Export{}, err
	}
	planned := Export{Order: order, manager: m}
	files, leftOut, _, err := planned.choose()
	planned.Items, planned.LeftOut = replica.Summarize(files), leftOut
	return planned, err
}

func (e Export) choose() (files []replica.File, leftOut []string, described instance.Imported, err error) {
	listed, err := e.manager.contents.FilesOf(e.Instance)
	if err != nil {
		return nil, nil, instance.Imported{}, err
	}
	described, err = e.manager.library.Describe(e.Instance)
	if err != nil {
		return nil, nil, instance.Imported{}, err
	}
	// Many disks ignore letter case.
	seen := map[string]bool{}
	for _, file := range listed {
		folded := strings.ToLower(file.Path)
		switch {
		case !e.Includes(file.Root(), described.ExtraPaths):
			leftOut = append(leftOut, file.Root())
		case !accepts(file.Path) || seen[folded]:
			leftOut = append(leftOut, file.Path)
		default:
			seen[folded] = true
			shared, err := file.For(e.Audience)
			if err != nil {
				return nil, nil, instance.Imported{}, err
			}
			files = append(files, shared)
		}
	}
	return files, slices.Compact(leftOut), described, nil
}

func (e Export) Size() int64 { return sizeOf(e.Items) }

// Apply holds the lock, so that nothing moves the files meanwhile.
func (e Export) Apply(ctx context.Context, report func(addon.Progress)) error {
	return e.manager.exclusively(func() error {
		files, _, described, err := e.choose()
		if err != nil {
			return err
		}
		meter := replica.NewMeter(ctx, replica.SizeOf(files), report)
		return storage.WriteZip(e.Path, e.manager.files.Move, func(archive *zip.Writer) error {
			return fill(archive, newManifest(e.Instance, described), files, meter)
		})
	})
}

func fill(archive *zip.Writer, described manifest, files []replica.File, meter *replica.Meter) error {
	content, err := archive.Create(manifestFile)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(content).Encode(described); err != nil {
		return err
	}
	for _, file := range files {
		if err := file.AddTo(archive, contentFolder+file.Path, meter); err != nil {
			return err
		}
	}
	return nil
}
