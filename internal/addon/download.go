package addon

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"os"
)

// fetch downloads a file and refuses what is not exactly the expected content.
func fetch(ctx context.Context, provider Provider, step Step, path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	hash := sha512.New()
	err = provider.Download(ctx, step.address, io.MultiWriter(file, hash))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != step.SHA512 {
		return CorruptDownloadError{Name: step.Name}
	}
	return nil
}
