package addon

import (
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/storage"
)

func hashText(text string) string {
	sum := sha512.Sum512([]byte(text))
	return hex.EncodeToString(sum[:])
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha512.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// isRegular tells whether there is a file, and not a link or a directory.
func isRegular(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil && info.Mode().IsRegular(), err
}

const integrityFile = "integrity.conf"

// integrity remembers the hashes of files that did not change, because a list would
// otherwise read every mod again. It only informs: before deleting a file, Elo reads it.
type integrity struct {
	path       string
	remembered map[string]string
	current    storage.Document
}

func readIntegrity(directory string) integrity {
	path := filepath.Join(directory, integrityFile)
	document, _ := storage.ReadDocument(path)
	return integrity{path: path, remembered: document.Values()}
}

func (i *integrity) hash(key Key, path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	fingerprint := fmt.Sprintf("%d:%d:", info.Size(), info.ModTime().UnixNano())
	hash, unchanged := strings.CutPrefix(i.remembered[string(key)], fingerprint)
	if !unchanged {
		hash, err = hashFile(path)
	}
	if err != nil {
		return "", err
	}
	return hash, i.current.Set(string(key), fingerprint+hash)
}

func (i *integrity) save() error {
	if maps.Equal(i.current.Values(), i.remembered) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(i.path), 0o755); err != nil {
		return err
	}
	return i.current.Write(i.path)
}
