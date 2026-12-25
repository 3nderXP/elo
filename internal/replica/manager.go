// Package replica makes instances from what already exists: the files of the user in
// .minecraft, or another instance. It only reads the originals.
package replica

import (
	"context"
	"os"
	"path/filepath"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/storage"
)

const stagingPrefix = link.TemporaryPrefix + "replica-"

// Links knows what is in .minecraft and whose it is.
type Links interface {
	ExtraFiles() ([]link.ExtraFile, error)
	Uncollected(name instance.Name) (map[link.Path]string, error)
}

// Locker fails when another process has the lock.
type Locker interface {
	Lock(path string) (unlock func() error, err error)
}

type Manager struct {
	home    storage.Home
	library instance.Library
	links   Links
	locker  Locker
}

func NewManager(home storage.Home, library instance.Library, links Links, locker Locker) Manager {
	return Manager{home: home, library: library, links: links, locker: locker}
}

// Replica is a checked copy that waits for the user's confirmation.
type Replica struct {
	Name  instance.Name
	Items []Item

	manager Manager
	gather  func() (tree, error)
	publish func(prepared string) error
}

func (m Manager) plan(planned Replica) (Replica, error) {
	if err := m.library.CheckAvailable(planned.Name); err != nil {
		return Replica{}, err
	}
	planned.manager = m
	files, err := planned.gather()
	planned.Items = files.items()
	return planned, err
}

func (r Replica) Size() int64 {
	var total int64
	for _, item := range r.Items {
		total += item.Size
	}
	return total
}

// Apply prepares the copy in a separate directory, so a failure leaves nothing behind.
// The lock keeps the originals from being linked elsewhere meanwhile.
func (r Replica) Apply(ctx context.Context, report func(addon.Progress)) error {
	unlock, err := r.manager.locker.Lock(r.manager.home.LockFile())
	if err != nil {
		return err
	}
	defer unlock()
	if err := r.manager.library.CheckAvailable(r.Name); err != nil {
		return err
	}
	// Time has passed since the plan.
	files, err := r.gather()
	if err != nil {
		return err
	}
	staging, err := r.manager.newStaging()
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := files.copyTo(ctx, staging, report); err != nil {
		return err
	}
	return r.publish(staging)
}

// newStaging deletes what an interrupted copy left. The lock guarantees that no other
// copy is running.
func (m Manager) newStaging() (string, error) {
	instances := m.home.InstancesDirectory()
	if err := os.MkdirAll(instances, 0o755); err != nil {
		return "", err
	}
	abandoned, err := filepath.Glob(filepath.Join(instances, stagingPrefix+"*"))
	if err != nil {
		return "", err
	}
	for _, directory := range abandoned {
		if err := os.RemoveAll(directory); err != nil {
			return "", err
		}
	}
	return os.MkdirTemp(instances, stagingPrefix+"*")
}
