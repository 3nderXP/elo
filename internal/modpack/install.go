package modpack

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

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
	merged  merge
	// decidesTarget is true for the first content of an instance, and where nobody said what it is for.
	decidesTarget bool
}

// Kept names what the instance has and the modpack has in another way. It stays as it is.
func (i Installation) Kept() []string { return i.merged.kept }

// Downloads leaves out what the instance already has.
func (i Installation) Downloads() int { return len(i.coming()) }

func (i Installation) coming() []File {
	return slices.DeleteFunc(slices.Clone(i.Pack.Files), func(file File) bool { return i.merged.skips(file.Path) })
}

// PlanImport prepares a new instance with the modpack.
func (m Manager) PlanImport(name instance.Name, pack Pack) (Installation, error) {
	planned := Installation{Pack: pack, Name: name, IsEmpty: true, isNew: true, manager: m}
	return planned, m.library.CheckAvailable(name)
}

// PlanInstallation prepares to add the modpack to an instance. One with something in
// it must be for the same game, and keeps what it has.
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
	planned.decidesTarget = empty || target.MinecraftVersion == instance.UnknownVersion || target.Loader == instance.UnknownLoader
	planned.merged, err = planned.merge()
	return planned, err
}

func (m Manager) isEmpty(name instance.Name) (bool, error) {
	addons, err := m.addons.List(name)
	if err != nil || len(addons) > 0 {
		return false, err
	}
	return m.library.HasNoFiles(name)
}

// Apply prepares everything in a separate directory, so a failure changes nothing.
func (i Installation) Apply(ctx context.Context, report func(addon.Progress)) error {
	staging, err := os.MkdirTemp(i.manager.home.InstancesDirectory(), ".elo-mrpack-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	downloaded, err := i.Pack.download(ctx, i.coming(), staging, report)
	if err != nil {
		return err
	}
	i.Pack = i.Pack.with(downloaded)
	if err := i.Pack.extractOverrides(staging, func(path string) bool { return !i.merged.skips(path) }); err != nil {
		return err
	}
	brought, err := i.Pack.baseline()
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

// with has the addresses that were used in the files that were downloaded.
func (p Pack) with(downloaded []File) Pack {
	p.Files = slices.Clone(p.Files)
	for i, file := range p.Files {
		at := slices.IndexFunc(downloaded, func(other File) bool { return other.Path == file.Path })
		if at >= 0 {
			p.Files[i] = downloaded[at]
		}
	}
	return p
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
	if err := addon.Register(staging, i.Pack.records()); err != nil {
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
	if !maps.Equal(current.merged.skipped, i.merged.skipped) {
		return ChangedError{Name: i.Name}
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
		err = addon.Register(directory, current.merged.records)
	}
	// The one of another modpack is useless, because the instance follows the last one.
	if err == nil {
		err = brought.write(directory)
	}
	if err == nil {
		err = i.manager.library.AddModpack(i.Name, i.Pack.imported(), current.decidesTarget)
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
