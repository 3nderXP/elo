package addon

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
)

// Action is what an installation does with one addon.
type Action string

const (
	Download Action = "download"
	// Keep leaves an addon that Elo already manages as it is.
	Keep Action = "keep"
	// Reuse manages a file that is already there and is exactly the right one.
	Reuse Action = "reuse"
	// Collide means that another file has the same name.
	Collide Action = "collide"
)

type Step struct {
	Record
	Action Action
	remote RemoteFile
}

// Installation is a checked installation that waits for the user's confirmation. The
// first step is what the user asked for, and the others are what it needs.
type Installation struct {
	Instance instance.Name
	Steps    []Step
	manager  Manager
	provider Provider
	loader   instance.Loader
}

// Order asks for an addon. Only shaders have a platform.
type Order struct {
	Instance instance.Name
	Addon    string
	Provider string
	Platform Platform
}

func (m Manager) PlanInstallation(ctx context.Context, order Order) (Installation, error) {
	registered, err := m.registry(order.Instance)
	if err != nil {
		return Installation{}, err
	}
	target, err := m.library.Find(order.Instance)
	if err != nil {
		return Installation{}, err
	}
	source, provider, err := m.provider(order.Provider)
	if err != nil {
		return Installation{}, err
	}
	planned := planner{
		source:     source,
		provider:   provider,
		needs:      needsOf(target),
		platform:   order.Platform,
		directory:  m.directory(order.Instance),
		registered: registered,
		visited:    map[Key]bool{},
	}
	if err := planned.request(ctx, order.Addon); err != nil {
		return Installation{}, err
	}
	return Installation{Instance: order.Instance, Steps: planned.steps, manager: m, provider: provider, loader: target.Loader}, nil
}

// Collisions returns the files that keep the installation from being applied.
func (i Installation) Collisions() []File {
	var files []File
	for _, step := range i.Steps {
		if step.Action == Collide {
			files = append(files, step.File)
		}
	}
	return files
}

// IsInPlace tells that the instance already has everything. Applying it still records that
// the user asked for the addon.
func (i Installation) IsInPlace() bool {
	return !slices.ContainsFunc(i.Steps, func(step Step) bool { return step.Action != Keep })
}

// LacksLoader tells that the game will ignore the mods, because nothing loads them. An
// unknown loader may be right, so only vanilla counts.
func (i Installation) LacksLoader() bool {
	return i.loader == instance.Vanilla && slices.ContainsFunc(i.Steps, func(step Step) bool { return step.File.Type == Mod })
}

// Progress tells which download is running, and how many are done.
type Progress struct {
	Name  string
	Done  int
	Total int
}

// EachPercent leaves out the progress that nobody would notice.
func EachPercent(report func(Progress)) func(Progress) {
	shown := -1
	return func(reached Progress) {
		if percent := 100 * reached.Done / max(1, reached.Total); percent != shown {
			shown = percent
			report(reached)
		}
	}
}

// Apply downloads and checks everything before it changes the instance.
func (i Installation) Apply(ctx context.Context, report func(Progress)) error {
	if collisions := i.Collisions(); len(collisions) > 0 {
		return CollisionError{Files: collisions}
	}
	staging, err := os.MkdirTemp(i.manager.directory(i.Instance), ".elo-download-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	downloads := i.downloads()
	for done, step := range downloads {
		report(Progress{Name: step.Name, Done: done, Total: len(downloads)})
		if err := fetch(ctx, i.provider, step.Name, step.remote, stagedFile(staging, step.Key)); err != nil {
			return err
		}
	}
	report(Progress{Done: len(downloads), Total: len(downloads)})
	return i.manager.exclusively(func() error { return i.publish(staging) })
}

func (i Installation) downloads() []Step {
	return slices.DeleteFunc(slices.Clone(i.Steps), func(step Step) bool { return step.Action != Download })
}

// publish registers the addons last. If it is interrupted, installing again finds the
// files in place and reuses them.
func (i Installation) publish(staging string) error {
	registered, err := i.manager.registry(i.Instance)
	if err != nil {
		return err
	}
	directory := i.manager.directory(i.Instance)
	if err := i.checkUnchanged(registered, directory); err != nil {
		return err
	}
	for _, step := range i.Steps {
		if err := register(&registered, step); err != nil {
			return err
		}
	}
	moved, err := i.moveDownloads(staging, directory)
	if err == nil {
		err = registered.write()
	}
	if err != nil {
		return errors.Join(err, removeAll(moved))
	}
	return nil
}

func (i Installation) moveDownloads(staging, directory string) (moved []string, err error) {
	for _, step := range i.downloads() {
		destination := step.File.in(directory)
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return moved, err
		}
		if err := i.manager.files.Move(stagedFile(staging, step.Key), destination); err != nil {
			return moved, err
		}
		moved = append(moved, destination)
	}
	return moved, nil
}

func removeAll(paths []string) error {
	var problems error
	for _, path := range paths {
		problems = errors.Join(problems, os.Remove(path))
	}
	return problems
}

func (i Installation) checkUnchanged(registered registry, directory string) error {
	for _, step := range i.Steps {
		action, err := actionFor(step.Record, registered, directory)
		if err != nil {
			return err
		}
		if action != step.Action {
			return ChangedError{File: step.File}
		}
	}
	return nil
}

// register never turns something that the user asked for, or adopted, into a dependency:
// a cleanup would delete it.
func register(registered *registry, step Step) error {
	record := step.Record
	existing, managed := registered.find(record.Key)
	if managed && step.Action == Keep {
		existing.IsDependency = existing.IsDependency && record.IsDependency
		return registered.put(existing)
	}
	record.IsDependency = record.IsDependency && (!managed || existing.IsDependency)
	adopted, found := registered.findByFile(record.File)
	if !found || adopted.Key == record.Key {
		return registered.put(record)
	}
	record.IsDependency = record.IsDependency && adopted.IsDependency
	return errors.Join(registered.remove(adopted.Key), registered.put(record))
}

func actionFor(record Record, registered registry, directory string) (Action, error) {
	existing, managed := registered.find(record.Key)
	if managed && existing.isPresent(directory) {
		return Keep, nil
	}
	// Another project has the same file, and others may need that one.
	if other, found := registered.findByFile(record.File); found && other.Key != record.Key && other.Key.Provider() != localSource {
		return Collide, nil
	}
	path := record.File.in(directory)
	if !exists(path) {
		return Download, nil
	}
	regular, err := isRegular(path)
	if err != nil || !regular {
		return Collide, err
	}
	hash, err := hashFile(path)
	if err != nil || hash != record.SHA512 {
		return Collide, err
	}
	return Reuse, nil
}

// exists also answers yes when it cannot know, so nothing is overwritten.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}
