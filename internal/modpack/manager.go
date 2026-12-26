package modpack

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

// Origin identifies a file at a provider.
type Origin struct {
	Key     addon.Key
	Project string
	Release string
}

// Host knows the addresses that a modpack may use.
type Host interface {
	Trusts(address string) bool
	Origin(address string) (origin Origin, found bool)
	Download(ctx context.Context, address string, destination io.Writer) error
}

// Files changes files. Move must never overwrite. Lock must fail when another process
// has the lock.
type Files interface {
	Move(source, destination string) error
	Lock(path string) (unlock func() error, err error)
}

type Manager struct {
	home    storage.Home
	library instance.Library
	addons  addon.Manager
	host    Host
	files   Files
}

func NewManager(home storage.Home, library instance.Library, addons addon.Manager, host Host, files Files) Manager {
	return Manager{home: home, library: library, addons: addons, host: host, files: files}
}

// Open checks a modpack that is on the disk.
func (m Manager) Open(path string) (Pack, error) {
	return open(path, m.host)
}

// Order asks a provider for a modpack. With an instance, only a version for its game
// is accepted.
type Order struct {
	Modpack  string
	Provider string
	Instance instance.Name
	// Release is empty for the newest one of the channel.
	Release string
	Channel addon.Channel
}

func (o Order) toAddon() addon.Order {
	return addon.Order{Instance: o.Instance, Addon: o.Modpack, Provider: o.Provider, Release: o.Release, Channel: o.Channel}
}

// Fetch downloads a modpack and checks it. discard deletes what was downloaded, and
// must always be called.
func (m Manager) Fetch(ctx context.Context, order Order) (pack Pack, discard func(), err error) {
	found, err := m.addons.Find(ctx, order.toAddon())
	if err != nil {
		return Pack{}, func() {}, err
	}
	return m.fetch(ctx, found)
}

func (m Manager) fetch(ctx context.Context, found addon.Found) (pack Pack, discard func(), err error) {
	discard = func() {}
	if found.Project.Type != addon.Modpack {
		return Pack{}, discard, NotAModpackError{Name: found.Project.Name}
	}
	directory, err := os.MkdirTemp(m.home.InstancesDirectory(), ".elo-mrpack-source-*")
	if err != nil {
		return Pack{}, discard, err
	}
	discard = func() { _ = os.RemoveAll(directory) }
	path := filepath.Join(directory, "modpack"+Extension)
	if err := found.Download(ctx, path); err != nil {
		return Pack{}, discard, err
	}
	pack, err = m.Open(path)
	pack.source = source{provider: string(found.Key), release: found.Release.ID}
	pack.Changelog = found.Release.Changelog
	return pack, discard, err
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
