// Package album finds the pictures that authors show on the pages of their addons.
package album

import (
	"context"
	"errors"
	"image"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/web"
)

const (
	largestPicture  = 16 << 20
	longestSide     = 960 // the interface shows fewer pixels than this
	downloadsAtOnce = 4
)

// Reader asks the same catalogs that have the icons. It keeps nothing on the disk, because
// pictures are large and somebody looks at them once.
type Reader struct{ catalogs icon.Catalogs }

func NewReader(catalogs icon.Catalogs) Reader { return Reader{catalogs: catalogs} }

// Find leaves out the addons without pictures.
func (r Reader) Find(ctx context.Context, keys []addon.Key) (map[addon.Key][]addon.Picture, error) {
	byProvider := map[string][]addon.Key{}
	for _, key := range keys {
		byProvider[key.Provider()] = append(byProvider[key.Provider()], key)
	}
	found := map[addon.Key][]addon.Picture{}
	var problems []error
	for provider, some := range byProvider {
		catalog, exists := r.catalogs[provider]
		if !exists {
			continue
		}
		projects, err := catalog.Projects(ctx, projectsOf(some))
		problems = append(problems, err)
		// The Bash version may have registered a project by its slug.
		pictures := map[string][]addon.Picture{}
		for _, project := range projects {
			pictures[project.ID], pictures[project.Slug] = project.Pictures, project.Pictures
		}
		for _, key := range some {
			if has := pictures[key.Project()]; len(has) > 0 {
				found[key] = has
			}
		}
	}
	return found, errors.Join(problems...)
}

func projectsOf(keys []addon.Key) []string {
	ids := make([]string, len(keys))
	for i, key := range keys {
		ids[i] = key.Project()
	}
	return ids
}

// Report receives a picture, or nil for one that cannot be shown. It is called from several
// goroutines at a time.
type Report func(address string, picture image.Image)

// Fetch downloads the pictures of one addon. One that fails does not stop the others.
func (r Reader) Fetch(ctx context.Context, key addon.Key, addresses []string, report Report) {
	catalog, exists := r.catalogs[key.Provider()]
	var downloads errgroup.Group
	downloads.SetLimit(downloadsAtOnce)
	for _, address := range addresses {
		downloads.Go(func() error {
			if !exists {
				report(address, nil)
				return nil
			}
			report(address, read(ctx, catalog, address))
			return nil
		})
	}
	_ = downloads.Wait()
}

func read(ctx context.Context, catalog icon.Catalog, address string) image.Image {
	content := web.LimitedBuffer{Limit: largestPicture}
	if err := catalog.Download(ctx, address, &content); err != nil {
		return nil
	}
	picture, err := icon.DecodeLarge(content.Bytes(), longestSide)
	if err != nil {
		return nil
	}
	return picture
}
