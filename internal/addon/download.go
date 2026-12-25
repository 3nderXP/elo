package addon

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
)

// fetch downloads a file and refuses what is not exactly the expected content.
func fetch(ctx context.Context, provider Provider, name string, remote RemoteFile, path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	hash := sha512.New()
	err = provider.Download(ctx, remote.Address, io.MultiWriter(file, hash))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), remote.SHA512) {
		return CorruptDownloadError{Name: name}
	}
	return nil
}
