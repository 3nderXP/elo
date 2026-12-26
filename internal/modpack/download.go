package modpack

import (
	"cmp"
	"context"
	"crypto/sha512"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/addon"
)

const (
	// Modpacks have hundreds of small files, which one at a time take minutes.
	simultaneousDownloads = 6
	// Some have thousands, and then a connection that breaks is common.
	attempts = 3
)

// download returns the files with only the addresses that were used, because they tell
// the project of each one.
func (p Pack) download(ctx context.Context, files []File, directory string, report func(addon.Progress)) ([]File, error) {
	files = slices.Clone(files)
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousDownloads)
	for done, file := range files {
		if running.Err() != nil {
			break
		}
		report(addon.Progress{Name: file.Path, Done: done, Total: len(files)})
		group.Go(func() error {
			address, err := downloadFile(running, p.host, file, directory)
			files[done].addresses = []string{address}
			return err
		})
	}
	return files, cmp.Or(group.Wait(), ctx.Err())
}

func downloadFile(ctx context.Context, host Host, file File, directory string) (address string, err error) {
	path := filepath.Join(directory, filepath.FromSlash(file.Path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	destination, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	address, err = tryAddresses(ctx, host, file, destination)
	return address, errors.Join(err, destination.Close())
}

// tryAddresses uses the first address with the right content.
func tryAddresses(ctx context.Context, host Host, file File, destination *os.File) (address string, err error) {
	for _, address := range slices.Repeat(file.addresses, attempts) {
		if err := restart(destination); err != nil {
			return "", err
		}
		content := &checkedContent{destination: destination, hash: sha512.New(), left: file.size}
		err := host.Download(ctx, address, content)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err == nil && content.matches(file) {
			return address, nil
		}
		if isLocal(err) {
			return "", err
		}
	}
	return "", CorruptFileError{Path: file.Path}
}

// isLocal finds problems that another address does not solve, such as a full disk.
func isLocal(err error) bool {
	_, remote := errors.AsType[addon.ProviderError](err)
	return err != nil && !remote && !errors.Is(err, errTooLong)
}

func restart(file *os.File) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	return file.Truncate(0)
}
