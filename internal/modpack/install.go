package modpack

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

// Installation is a checked installation that waits for the user's confirmation.
type Installation struct {
	Pack Pack
	Name instance.Name
	// IsEmpty tells that nothing in the instance can conflict with the modpack.
	IsEmpty bool
	isNew   bool
	manager Manager
}

// PlanImport prepares a new instance with the modpack.
func (m Manager) PlanImport(name instance.Name, pack Pack) (Installation, error) {
	planned := Installation{Pack: pack, Name: name, IsEmpty: true, isNew: true, manager: m}
	return planned, m.library.CheckAvailable(name)
}

// PlanInstallation prepares to add the modpack to an instance. One with something in
// it must be for the same game.
func (m Manager) PlanInstallation(name instance.Name, pack Pack) (Installation, error) {
	target, err := m.library.Find(name)
	if err != nil {
		return Installation{}, err
	}
	empty, err := m.isEmpty(name)
	if err != nil {
		return Installation{}, err
	}
	if !empty && !target.Target().Accepts(pack.Target) {
		return Installation{}, IncompatibleError{Name: name, Current: target.Target(), Required: pack.Target}
	}
	planned := Installation{Pack: pack, Name: name, IsEmpty: empty, manager: m}
	return planned, planned.checkFree()
}

func (m Manager) isEmpty(name instance.Name) (bool, error) {
	addons, err := m.addons.List(name)
	if err != nil || len(addons) > 0 {
		return false, err
	}
	return m.library.HasNoFiles(name)
}

// checkFree finds everything that the modpack would have to overwrite.
func (i Installation) checkFree() error {
	directory := i.manager.home.InstanceDirectory(string(i.Name))
	var taken []string
	for _, path := range i.Pack.paths() {
		if instance.IsGameFile(path) {
			continue
		}
		_, err := os.Lstat(filepath.Join(directory, filepath.FromSlash(path)))
		if err == nil {
			taken = append(taken, path)
			continue
		}
		// First, because Windows uses the code of ENOTDIR for a folder that is missing.
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		// A file may be where the modpack needs a folder.
		if !errors.Is(err, syscall.ENOTDIR) {
			return err
		}
		taken = append(taken, path)
	}
	if len(taken) > 0 {
		return CollisionError{Paths: taken}
	}
	return i.manager.addons.CheckUnmanaged(i.Name, i.Pack.records(i.manager.host))
}

// Apply prepares everything in a separate directory, so a failure changes nothing.
func (i Installation) Apply(ctx context.Context, report func(addon.Progress)) error {
	staging, err := os.MkdirTemp(i.manager.home.InstancesDirectory(), ".elo-mrpack-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	if i.Pack.Files, err = i.manager.downloadFiles(ctx, i.Pack.Files, staging, report); err != nil {
		return err
	}
	if err := i.Pack.extractOverrides(staging, func(string) bool { return true }); err != nil {
		return err
	}
	brought, err := i.Pack.baseline(i.manager.host)
	if err != nil {
		return err
	}
	err = i.manager.exclusively(func() error {
		if i.isNew {
			return i.publishNew(staging, brought)
		}
		return i.publishInto(staging, brought)
	})
	if err != nil {
		return err
	}
	i.manager.nameAddons(ctx, i.Name)
	return nil
}

func (p Pack) imported() instance.Imported {
	return instance.Imported{
		Target:        p.Target,
		LoaderVersion: p.LoaderVersion,
		Modpack:       p.Name,
		Version:       p.Version,
		Source:        p.source.provider,
		SourceVersion: p.source.release,
		ExtraPaths:    p.Extras(),
	}
}

func (i Installation) publishNew(staging string, brought baseline) error {
	if err := addon.Register(staging, i.Pack.records(i.manager.host)); err != nil {
		return err
	}
	if err := brought.write(staging); err != nil {
		return err
	}
	return i.manager.library.Adopt(i.Name, staging, i.Pack.imported())
}

// publishInto takes back what it moved when it cannot finish.
func (i Installation) publishInto(staging string, brought baseline) error {
	current, err := i.manager.PlanInstallation(i.Name, i.Pack)
	if err != nil {
		return err
	}
	directory := i.manager.home.InstanceDirectory(string(i.Name))
	restore, err := i.manager.addons.Snapshot(i.Name)
	if err != nil {
		return err
	}
	bringBack, err := i.settleGameFiles(staging, directory, current.IsEmpty)
	if err != nil {
		return errors.Join(err, bringBack())
	}
	moved, err := i.moveFiles(staging, directory)
	if err == nil {
		err = addon.Register(directory, i.Pack.records(i.manager.host))
	}
	// The one of another modpack is useless, because the instance follows the last one.
	if err == nil {
		err = brought.write(directory)
	}
	if err == nil {
		err = i.manager.library.AddModpack(i.Name, i.Pack.imported(), current.IsEmpty)
	}
	if err != nil {
		return errors.Join(err, removeAll(moved), bringBack(), restore())
	}
	return nil
}

// moveFiles returns the files and folders that it created, the outer ones first.
func (i Installation) moveFiles(staging, directory string) (created []string, err error) {
	err = filepath.WalkDir(staging, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == staging {
			return err
		}
		relative, err := filepath.Rel(staging, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(directory, relative)
		if err := i.create(path, destination, entry); err != nil {
			if entry.IsDir() && errors.Is(err, fs.ErrExist) {
				return nil
			}
			return err
		}
		created = append(created, destination)
		return nil
	})
	return created, err
}

func (i Installation) create(source, destination string, entry fs.DirEntry) error {
	if entry.IsDir() {
		return os.Mkdir(destination, 0o755)
	}
	return i.manager.files.Move(source, destination)
}

func removeAll(created []string) error {
	var problems error
	for _, path := range slices.Backward(created) {
		problems = errors.Join(problems, os.Remove(path))
	}
	return problems
}
