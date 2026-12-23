package addon

import (
	"context"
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
	Action  Action
	address string
}

// Installation is a checked installation that waits for the user's confirmation. The
// first step is what the user asked for, and the others are what it needs.
type Installation struct {
	Instance instance.Name
	Steps    []Step
	manager  Manager
	provider Provider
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
	return Installation{Instance: order.Instance, Steps: planned.steps, manager: m, provider: provider}, nil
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

// Progress tells which download is running, and how many are done.
type Progress struct {
	Name  string
	Done  int
	Total int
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
		if err := fetch(ctx, i.provider, step, stagedPath(staging, step)); err != nil {
			return err
		}
	}
	report(Progress{Done: len(downloads), Total: len(downloads)})
	return i.manager.exclusively(func() error { return i.publish(staging) })
}

func (i Installation) downloads() []Step {
	return slices.DeleteFunc(slices.Clone(i.Steps), func(step Step) bool { return step.Action != Download })
}

// stagedPath does not use the name of the file, which two types may share.
func stagedPath(staging string, step Step) string {
	return filepath.Join(staging, hashText(string(step.Key)))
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
		if err := register(&registered, step.Record); err != nil {
			return err
		}
	}
	for _, step := range i.downloads() {
		destination := step.File.in(directory)
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		if err := i.manager.files.Move(stagedPath(staging, step), destination); err != nil {
			return err
		}
	}
	return registered.write()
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

// register replaces an adopted file by the addon it turned out to be.
func register(registered *registry, record Record) error {
	if previous, found := registered.findByFile(record.File); found && previous.Key != record.Key {
		if err := registered.remove(previous.Key); err != nil {
			return err
		}
	}
	return registered.put(record)
}

func actionFor(record Record, registered registry, directory string) (Action, error) {
	path := record.File.in(directory)
	_, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return Download, nil
	}
	if err != nil {
		return "", err
	}
	if existing, managed := registered.find(record.Key); managed && existing.File == record.File {
		return Keep, nil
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
