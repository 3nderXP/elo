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

// Hosts has who keeps the files of each kind of modpack.
type Hosts struct {
	// Archives is for every .mrpack file, wherever it came from.
	Archives Host
	// Lists has the providers without archives, by name.
	Lists map[string]Lister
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
	hosts   Hosts
	files   Files
}

func NewManager(home storage.Home, library instance.Library, addons addon.Manager, hosts Hosts, files Files) Manager {
	return Manager{home: home, library: library, addons: addons, hosts: hosts, files: files}
}

// Open checks a modpack that is on the disk.
func (m Manager) Open(path string) (Pack, error) {
	return open(path, m.hosts.Archives)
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
	if found.Project.Type != addon.Modpack {
		return Pack{}, func() {}, NotAModpackError{Name: found.Project.Name}
	}
	pack, discard, err = m.fetchContents(ctx, found)
	pack.source = source{provider: string(found.Key), release: found.Release.ID}
	pack.Changelog = found.Release.Changelog
	return pack, discard, err
}

func (m Manager) fetchContents(ctx context.Context, found addon.Found) (pack Pack, discard func(), err error) {
	if lister, isList := m.hosts.Lists[found.Key.Provider()]; isList {
		pack, err = m.fetchListing(ctx, lister, found)
		return pack, func() {}, err
	}
	return m.fetchArchive(ctx, found)
}

func (m Manager) fetchArchive(ctx context.Context, found addon.Found) (pack Pack, discard func(), err error) {
	directory, err := os.MkdirTemp(m.home.InstancesDirectory(), ".elo-mrpack-source-*")
	if err != nil {
		return Pack{}, func() {}, err
	}
	discard = func() { _ = os.RemoveAll(directory) }
	path := filepath.Join(directory, "modpack"+Extension)
	if err := found.Download(ctx, path); err != nil {
		return Pack{}, discard, err
	}
	pack, err = m.Open(path)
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
