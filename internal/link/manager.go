// Package link connects the Minecraft directory to an instance and brings back
// what was there before.
package link

import (
	"errors"
	"os"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// TemporaryPrefix starts the names of what Files creates for its own use.
const TemporaryPrefix = ".elo-"

// Links makes links in the way the operating system allows. Unlink must refuse
// what is not a link.
type Links interface {
	CheckLinks(directory string) error
	Link(target, path string) error
	LinkTarget(path string) (target string, isLink bool, err error)
	Unlink(path string) error
}

// Files changes files. Move must never overwrite, and SettleMove must finish or
// undo a Move that was interrupted. Copy follows links, never overwrites, and never shows
// half of a file. Lock fails with BusyError when another process
// has the lock. CheckUnused fails with InUseError where a program that has a file open
// would stop a change in the middle.
type Files interface {
	Links
	CheckUnused(path string) error
	Move(source, destination string) error
	SettleMove(source, destination string) error
	Copy(source, destination string) error
	Delete(path string) error
	Lock(path string) (unlock func() error, err error)
}

// Mode is what an activation does to the files it finds in the way.
type Mode string

const (
	Backup  Mode = "backup"
	Replace Mode = "replace"
)

func ParseMode(text string) (Mode, error) {
	mode := Mode(text)
	if mode != Backup && mode != Replace {
		return "", InvalidModeError{Text: text}
	}
	return mode, nil
}

type Manager struct {
	home    storage.Home
	library instance.Library
	files   Files
}

func NewManager(home storage.Home, library instance.Library, files Files) Manager {
	return Manager{home: home, library: library, files: files}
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

// Activation is a checked activation that waits for the user's confirmation.
type Activation struct {
	Name     instance.Name
	Previous instance.Name
	// Ignored has paths of the instance that Elo cannot link safely.
	Ignored []string
	manager Manager
	plan    plan
}

func (m Manager) PlanActivation(name instance.Name, mode Mode) (Activation, error) {
	current, err := m.current()
	if err != nil {
		return Activation{}, err
	}
	if !m.library.Contains(name) {
		return Activation{}, instance.NotFoundError{Name: name}
	}
	selected, err := current.selectFor(name)
	if err != nil {
		return Activation{}, err
	}
	if err := m.settle(current.workspace, selected.paths); err != nil {
		return Activation{}, err
	}
	planned := newPlan(current.workspace, name, selected.paths, func(at location) ([]step, error) {
		if slices.ContainsFunc(selected.paths, at.path.isInside) {
			return releaseSteps(at)
		}
		return current.activationSteps(at, name, mode)
	})
	return Activation{
		Name:     name,
		Previous: current.workspace.active,
		Ignored:  selected.ignored,
		manager:  m,
		plan:     planned,
	}, planned.problem()
}

func (s situation) activationSteps(at location, name instance.Name, mode Mode) ([]step, error) {
	if s.workspace.ownerships.Of(string(at.path)) == instance.Common {
		return shareSteps(at)
	}
	copies, err := s.copySteps(at, name)
	if err != nil {
		return nil, err
	}
	provided, err := s.provides(name, at.path)
	if err != nil {
		return nil, err
	}
	isWaiting := at.occupant == rewrittenFile && at.instance == name || at.isNew && s.workspace.active == name
	if !provided && !isWaiting && !givesToSelected(copies) {
		return releaseSteps(at)
	}
	steps, err := linkSteps(at, name, mode)
	if err != nil {
		return nil, err
	}
	return slices.Concat(copies, steps), s.workspace.checkOverlap(at, name)
}

func givesToSelected(copies []step) bool {
	return slices.Contains(copies, copyToSelected) || slices.Contains(copies, copyOriginalToSelected)
}

// Deletes returns the files and directories that Apply deletes for good.
func (a Activation) Deletes() []string {
	var deleted []string
	for _, planned := range a.plan.changes {
		if slices.Contains(planned.steps, deleteFiles) {
			deleted = append(deleted, planned.at.place)
		}
	}
	return deleted
}

func (a Activation) Apply() error {
	return a.manager.exclusively(a.apply)
}

func (a Activation) apply() error {
	if !a.manager.library.Contains(a.Name) {
		return instance.NotFoundError{Name: a.Name}
	}
	// Instances from old versions of Elo have no directory for worlds.
	if err := os.MkdirAll(a.plan.workspace.source(a.Name, settings.SavesFolder), 0o755); err != nil {
		return err
	}
	if err := a.plan.apply(); err != nil {
		return err
	}
	if err := errors.Join(
		a.plan.workspace.recordMissing(a.Name),
		settings.SetActiveInstance(a.manager.home, string(a.Name)),
	); err != nil {
		return IncompleteError{Cause: err}
	}
	// Only the order of a list depends on it, so it is not worth a failure.
	_ = a.manager.library.RecordUse(a.Name)
	return nil
}

// Reset is a checked return to the original files that waits for confirmation.
type Reset struct {
	active  instance.Name
	manager Manager
	plan    plan
}

// PlanReset fails only when nothing can be released. Problems with some of the
// paths do not keep the others from their original files.
func (m Manager) PlanReset() (Reset, error) {
	current, err := m.current()
	if err != nil {
		return Reset{}, err
	}
	selected, err := current.selectEverything()
	if err != nil {
		return Reset{}, err
	}
	if err := m.settle(current.workspace, selected.paths); err != nil {
		return Reset{}, err
	}
	planned := newPlan(current.workspace, "", selected.paths, releaseSteps)
	if len(planned.changes) == 0 {
		err = planned.problem()
	}
	return Reset{active: current.workspace.active, manager: m, plan: planned}, err
}

// IsNeeded tells whether Elo is managing anything.
// GiveBack resets everything, if there is something to reset.
func (m Manager) GiveBack() error {
	reset, err := m.PlanReset()
	if _, isNew := errors.AsType[settings.NotInitializedError](err); isNew {
		return nil
	}
	if err != nil || !reset.IsNeeded() {
		return err
	}
	return reset.Apply()
}

func (r Reset) IsNeeded() bool {
	return r.active != "" || len(r.plan.changes) > 0
}

func (r Reset) Apply() error {
	return r.manager.exclusively(r.apply)
}

func (r Reset) apply() error {
	current, err := settings.Load(r.manager.home)
	if err != nil {
		return err
	}
	if current.ActiveInstance() != string(r.active) {
		return ChangedError{Path: r.manager.home.ConfigFile()}
	}
	if err := r.plan.apply(); err != nil {
		return err
	}
	if len(r.plan.problems) > 0 {
		return errors.Join(append(r.plan.problems, PartialResetError{})...)
	}
	if err := errors.Join(
		r.plan.workspace.forgetMissing(),
		settings.SetActiveInstance(r.manager.home, ""),
	); err != nil {
		return IncompleteError{Cause: err}
	}
	return nil
}

// settle finishes or undoes moves that were interrupted, so that the files of the
// user are in one of the two places a plan looks at.
func (m Manager) settle(w workspace, paths []Path) error {
	return m.exclusively(func() error {
		for _, path := range paths {
			if err := w.settle(path); err != nil {
				return err
			}
		}
		return nil
	})
}
