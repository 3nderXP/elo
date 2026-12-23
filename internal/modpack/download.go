package modpack

import (
	"context"
	"crypto/sha512"
	"errors"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/addon"
)

// Modpacks have hundreds of small files, which one at a time take minutes.
const simultaneousDownloads = 6

func (i Installation) download(ctx context.Context, directory string, report func(addon.Progress)) error {
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousDownloads)
	for done, file := range i.Pack.Files {
		if ctx.Err() != nil {
			break
		}
		report(addon.Progress{Name: file.Path, Done: done, Total: len(i.Pack.Files)})
		group.Go(func() error { return i.downloadFile(ctx, file, directory) })
	}
	return group.Wait()
}

func (i Installation) downloadFile(ctx context.Context, file File, directory string) error {
	path := filepath.Join(directory, filepath.FromSlash(file.Path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	destination, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return errors.Join(i.tryAddresses(ctx, file, destination), destination.Close())
}

// tryAddresses uses the first address with the right content.
func (i Installation) tryAddresses(ctx context.Context, file File, destination *os.File) error {
	for _, address := range file.addresses {
		if err := restart(destination); err != nil {
			return err
		}
		content := &checkedContent{destination: destination, hash: sha512.New(), left: file.size}
		err := i.manager.host.Download(ctx, address, content)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil && content.matches(file) {
			return nil
		}
		if isLocal(err) {
			return err
		}
	}
	return CorruptFileError{Path: file.Path}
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
