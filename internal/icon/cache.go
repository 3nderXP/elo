// Package icon keeps the icons of projects, so that they show at once and offline.
package icon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	largestIcon     = 2 << 20
	largestCache    = 64 << 20
	freshness       = 30 * 24 * time.Hour
	downloadsAtOnce = 6
)

// Catalog tells where the icons are, and downloads them. Projects may leave out what
// does not exist.
type Catalog interface {
	Projects(ctx context.Context, ids []string) ([]addon.Project, error)
	Download(ctx context.Context, address string, destination io.Writer) error
}

// Catalogs has the catalogs by the name of the provider.
type Catalogs map[string]Catalog

// Cache keeps the original images, so that every interface can show them in its way.
type Cache struct {
	home     storage.Home
	catalogs Catalogs
	now      func() time.Time
}

func NewCache(home storage.Home, catalogs Catalogs, now func() time.Time) Cache {
	return Cache{home: home, catalogs: catalogs, now: now}
}

// Wanted is a project and the address of its icon, which is empty when not known.
type Wanted struct {
	Key     addon.Key
	Address string
}

// Report receives an icon, or nil when the project has none that can be shown. It is
// called from several goroutines at a time.
type Report func(key addon.Key, picture image.Image)

// Fetch reports what is on the disk first, and then downloads what is missing or old.
// An icon that fails does not stop the others.
func (c Cache) Fetch(ctx context.Context, wanted []Wanted, report Report) error {
	var missing []Wanted
	for _, one := range wanted {
		content, isFresh, err := c.read(one.Key)
		if err == nil {
			report(one.Key, pictureOf(content))
		}
		if !isFresh {
			missing = append(missing, one)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	located, problem := c.locate(ctx, missing)
	var downloads errgroup.Group
	downloads.SetLimit(downloadsAtOnce)
	for _, one := range located {
		downloads.Go(func() error {
			content, err := c.download(ctx, one)
			if err != nil {
				return err
			}
			report(one.Key, pictureOf(content))
			return c.save(one.Key, content)
		})
	}
	return errors.Join(problem, downloads.Wait(), c.prune())
}

func pictureOf(content []byte) image.Image {
	picture, err := Decode(content)
	if err != nil {
		return nil
	}
	return picture
}

// locate finds the addresses that are not known. What still has none has no icon.
func (c Cache) locate(ctx context.Context, wanted []Wanted) ([]Wanted, error) {
	var located []Wanted
	unknown := map[string][]Wanted{}
	for _, one := range wanted {
		if one.Address != "" {
			located = append(located, one)
			continue
		}
		unknown[one.Key.Provider()] = append(unknown[one.Key.Provider()], one)
	}
	var problems []error
	for provider, some := range unknown {
		found, err := c.ask(ctx, provider, some)
		located = append(located, found...)
		problems = append(problems, err)
	}
	return located, errors.Join(problems...)
}

func (c Cache) ask(ctx context.Context, provider string, wanted []Wanted) ([]Wanted, error) {
	catalog, exists := c.catalogs[provider]
	if !exists {
		return nil, nil
	}
	ids := make([]string, len(wanted))
	for i, one := range wanted {
		ids[i] = one.Key.Project()
	}
	projects, err := catalog.Projects(ctx, ids)
	if err != nil {
		return nil, err
	}
	// The Bash version may have registered a project by its slug.
	addresses := map[string]string{}
	for _, project := range projects {
		addresses[project.ID], addresses[project.Slug] = project.IconAddress, project.IconAddress
	}
	located := make([]Wanted, len(wanted))
	for i, one := range wanted {
		located[i] = Wanted{Key: one.Key, Address: addresses[one.Key.Project()]}
	}
	return located, nil
}

// download returns nothing for a project without an icon, which is remembered too.
func (c Cache) download(ctx context.Context, wanted Wanted) ([]byte, error) {
	catalog, exists := c.catalogs[wanted.Key.Provider()]
	if wanted.Address == "" || !exists {
		return nil, nil
	}
	content := limitedBuffer{limit: largestIcon}
	err := catalog.Download(ctx, wanted.Address, &content)
	if _, isTooLarge := errors.AsType[tooLargeError](err); isTooLarge {
		return nil, nil
	}
	return content.Bytes(), err
}

type tooLargeError struct{}

func (tooLargeError) Error() string { return "the icon is too large" }

type limitedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(content []byte) (int, error) {
	if b.Len()+len(content) > b.limit {
		return 0, tooLargeError{}
	}
	return b.Buffer.Write(content)
}

func (c Cache) read(key addon.Key) (content []byte, isFresh bool, err error) {
	path := c.path(key)
	description, err := os.Stat(path)
	if err != nil {
		return nil, false, err
	}
	content, err = os.ReadFile(path)
	return content, err == nil && c.now().Sub(description.ModTime()) < freshness, err
}

// path hides the key, because the ids of Modrinth differ only by letter case, which
// some disks ignore.
func (c Cache) path(key addon.Key) string {
	hash := sha256.Sum256([]byte(key))
	return filepath.Join(c.home.IconsDirectory(), hex.EncodeToString(hash[:]))
}

func (c Cache) save(key addon.Key, content []byte) error {
	if err := os.MkdirAll(c.home.IconsDirectory(), 0o755); err != nil {
		return err
	}
	return storage.WriteFile(c.path(key), content)
}
