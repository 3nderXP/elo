package platform

import (
	"errors"
	"os"

	"github.com/3nderXP/elo/internal/link"
)

// Lock does not wait. The system releases the lock if the process dies.
func (Files) Lock(path string) (unlock func() error, err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	err = lockFile(file)
	if errors.Is(err, errLocked) {
		err = link.BusyError{}
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file.Close, nil
}
