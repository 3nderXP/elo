// Package parcel puts a complete instance in one file, to keep it or to take it to another
// computer.
package parcel

import (
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/storage"
)

// Extension ends the name of every parcel.
const Extension = ".elo"

// Contents knows every file of an instance.
type Contents interface {
	FilesOf(name instance.Name) ([]replica.File, error)
}

// Files changes files. Move must never overwrite. Lock must fail when another process
// has the lock.
type Files interface {
	Move(source, destination string) error
	Lock(path string) (unlock func() error, err error)
}

type Manager struct {
	home     storage.Home
	library  instance.Library
	contents Contents
	files    Files
}

func NewManager(home storage.Home, library instance.Library, contents Contents, files Files) Manager {
	return Manager{home: home, library: library, contents: contents, files: files}
}

// exclusively keeps other Elo processes from changing anything during the work.
func (m Manager) exclusively(work func() error) error {
	unlock, err := m.files.Lock(m.home.LockFile())
	if err != nil {
		return err
	}
	defer unlock()
	return work()
}

func sizeOf(items []replica.Item) int64 {
	var total int64
	for _, item := range items {
		total += item.Size
	}
	return total
}
