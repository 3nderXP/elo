package addon

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// Action is what a plan does with one addon.
type Action string

const (
	Download Action = "download"
	// Replace changes the release of an addon.
	Replace Action = "replace"
	Remove  Action = "remove"
	// Keep leaves an addon that Elo already manages as it is.
	Keep Action = "keep"
	// Reuse manages a file that is already there and is exactly the right one.
	Reuse Action = "reuse"
	// Collide means that another file has the same name.
	Collide Action = "collide"
	// TurnOff and TurnOn only change the name of the file.
	TurnOff Action = "turn off"
	TurnOn  Action = "turn on"
)

type Step struct {
	// Record is the addon after the change, or the one that leaves.
	Record
	Action Action
	// Previous is what a replacement takes the place of, or the addon before it is turned off or on.
	Previous Record
	// IsRequested is false for what the plan added because something else needs it.
	IsRequested bool
	remote      RemoteFile
}

func (s Step) isDownloaded() bool { return s.Action == Download || s.Action == Replace }

func (s Step) isSwitch() bool { return s.Action == TurnOff || s.Action == TurnOn }

// Plan is a checked change that waits for the user's confirmation.
type Plan struct {
	Instance instance.Name
	Steps    []Step
	// Problems has what would stop working after the change.
	Problems []lineup.Problem
	// Unverified has the names of the mods whose requirements are not known.
	Unverified []string
	// Unsupported has the names of what is turned on although no provider has it for this version
	// of the game.
	Unsupported []string
	action      history.Action
	manager     Manager
	loader      instance.Loader
}

// Collisions returns the files that keep the plan from being applied.
func (p Plan) Collisions() []File {
	var files []File
	for _, step := range p.Steps {
		if step.Action == Collide {
			files = append(files, step.File)
		}
	}
	return files
}

// IsInPlace tells that the instance already has everything. Applying it still records that
// the user asked for the addon.
func (p Plan) IsInPlace() bool {
	return !slices.ContainsFunc(p.Steps, func(step Step) bool { return step.Action != Keep })
}

// LacksLoader tells that the game will ignore the mods, because nothing loads them. An
// unknown loader may be right, so only vanilla counts.
func (p Plan) LacksLoader() bool {
	return p.loader == instance.Vanilla && slices.ContainsFunc(p.Steps, func(step Step) bool { return step.File.Type == Mod })
}

// Progress tells which download is running, and how many are done.
type Progress struct {
	Name  string
	Done  int
	Total int
	// IsPercent means that Done is not a count.
	IsPercent bool
}

// Apply downloads and checks everything before it changes the instance.
func (p Plan) Apply(ctx context.Context, report func(Progress)) error {
	if collisions := p.Collisions(); len(collisions) > 0 {
		return CollisionError{Files: collisions}
	}
	staging, err := os.MkdirTemp(p.manager.directory(p.Instance), ".elo-download-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := p.manager.download(ctx, p.Steps, staging, report); err != nil {
		return err
	}
	return p.manager.exclusively(func() error { return p.publish(staging) })
}

// A few requests at a time are much faster and stay within the limits of a provider.
const simultaneousRequests = 6

func (m Manager) download(ctx context.Context, steps []Step, staging string, report func(Progress)) error {
	steps = slices.DeleteFunc(slices.Clone(steps), func(step Step) bool { return !step.isDownloaded() })
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousRequests)
	for done, step := range steps {
		if running.Err() != nil {
			break
		}
		report(Progress{Name: step.Name, Done: done, Total: len(steps)})
		group.Go(func() error {
			provider, err := m.providers.find(step.Key.Provider())
			if err != nil {
				return err
			}
			return fetch(running, provider, step.Name, step.remote, stagedFile(staging, step.Key))
		})
	}
	if err := cmp.Or(group.Wait(), ctx.Err()); err != nil {
		return err
	}
	report(Progress{Done: len(steps), Total: len(steps)})
	return nil
}

func stagedFile(staging string, key Key) string {
	// The name of the file is not used, because two types may share it.
	return filepath.Join(staging, hashText(string(key)))
}

func (p Plan) publish(staging string) error {
	registered, err := p.manager.registry(p.Instance)
	if err != nil {
		return err
	}
	directory := p.manager.directory(p.Instance)
	change := history.Change{Summary: history.Summary{Action: p.action, Subjects: p.subjects()}}
	for _, step := range p.Steps {
		if err := step.checkUnchanged(registered, directory); err != nil {
			return err
		}
	}
	for _, step := range p.Steps {
		if err := step.addTo(&change, staging, directory); err != nil {
			return err
		}
		if err := step.register(&registered); err != nil {
			return err
		}
	}
	return p.manager.commit(p.Instance, registered, change)
}

// subjects names what the user asked for, or everything when nothing was.
func (p Plan) subjects() []string {
	var requested, all []string
	for _, step := range p.Steps {
		if step.Action == Keep {
			continue
		}
		all = append(all, step.Name)
		if step.IsRequested {
			requested = append(requested, step.Name)
		}
	}
	if len(requested) == 0 {
		return all
	}
	return requested
}

// commit writes the records together with the files, or alone when no file changes.
func (m Manager) commit(name instance.Name, registered registry, change history.Change) error {
	if len(change.Placed)+len(change.Removed)+len(change.Renamed)+len(change.Documents) == 0 {
		return registered.write()
	}
	records, err := registered.asDocument()
	if err != nil {
		return err
	}
	change.Documents = append(change.Documents, records)
	known, err := m.registry(name)
	if err != nil {
		return err
	}
	if err := followNames(m.directory(name), &change, known.renamesTo(registered)); err != nil {
		return err
	}
	return m.history.Apply(m.directory(name), change)
}

func (s Step) addTo(change *history.Change, staging, directory string) error {
	if s.Action == Remove && s.isPresent(directory) {
		change.Removed = append(change.Removed, s.File.String())
	}
	if s.isSwitch() {
		s.rename(change, directory)
	}
	if s.Action == Replace {
		if s.Previous.isPresent(directory) {
			change.Removed = append(change.Removed, s.Previous.File.String())
		}
		copied, err := configurationOf(s.Previous, directory)
		if err != nil {
			return err
		}
		change.Copied = append(change.Copied, copied...)
		// The user may have the new file already. Taking it away keeps the undoing simple.
		if s.File != s.Previous.File && exists(s.File.in(directory)) {
			change.Removed = append(change.Removed, s.File.String())
		}
	}
	if s.isDownloaded() {
		change.Placed = append(change.Placed, history.Placement{
			Source: stagedFile(staging, s.Key), Path: s.File.String(), SHA512: s.SHA512,
		})
	}
	return nil
}

// rename does nothing for a file that is gone, or for an addon that was off already.
func (s Step) rename(change *history.Change, directory string) {
	if s.File == s.Previous.File || !s.Previous.isPresent(directory) {
		return
	}
	// It is the very same file, or the plan would have a collision.
	if exists(s.File.in(directory)) {
		change.Removed = append(change.Removed, s.File.String())
	}
	change.Renamed = append(change.Renamed, history.Renaming{From: s.Previous.File.String(), To: s.File.String()})
}

func (s Step) checkUnchanged(registered registry, directory string) error {
	if s.Action == Replace {
		return checkReplaceable(s.Previous, s.Record, registered, directory)
	}
	if s.isSwitch() {
		return s.checkSwitch(registered, directory)
	}
	action, err := actionFor(s.Record, registered, directory)
	if err != nil {
		return err
	}
	if action != s.Action {
		return ChangedError{File: s.File}
	}
	return nil
}

// checkSwitch accepts a file that the user changed, because its content stays.
func (s Step) checkSwitch(registered registry, directory string) error {
	record, managed := registered.findByFile(s.Previous.File)
	if record.Key != s.Previous.Key || (managed && record.SHA512 != s.Previous.SHA512) {
		return ChangedError{File: s.Previous.File}
	}
	if !managed || s.Previous.isPresent(directory) {
		if err := requireRegular(s.Previous.File, directory); err != nil {
			return err
		}
	}
	free, err := s.hasFreeName(directory)
	if err == nil && !free {
		err = ChangedError{File: s.File}
	}
	return err
}

// hasFreeName also accepts the very same file, because the user or another launcher may have
// changed the name.
func (s Step) hasFreeName(directory string) (bool, error) {
	if s.File == s.Previous.File || !exists(s.File.in(directory)) {
		return true, nil
	}
	if regular, err := isRegular(s.File.in(directory)); err != nil || !regular {
		return false, err
	}
	other, err := hashFile(s.File.in(directory))
	if err != nil || !s.Previous.isPresent(directory) {
		return other == s.SHA512, err
	}
	hash, err := hashFile(s.Previous.File.in(directory))
	return hash == other, err
}

// checkReplaceable keeps what the user changed after the plan.
func checkReplaceable(current, target Record, registered registry, directory string) error {
	record, found := registered.find(current.Key)
	if !found || record.File != current.File || record.SHA512 != current.SHA512 {
		return ChangedError{File: current.File}
	}
	state, err := physicalState(current, directory)
	if err != nil {
		return err
	}
	if state == Modified {
		return ChangedError{File: current.File}
	}
	if target.File == current.File {
		return nil
	}
	free, err := isFreeFor(target, directory)
	if err != nil {
		return err
	}
	if !free {
		return ChangedError{File: target.File}
	}
	return nil
}

// register never turns something that the user asked for, or adopted, into a dependency:
// a cleanup would delete it.
func (s Step) register(registered *registry) error {
	if s.Action == Remove {
		return registered.remove(s.Key)
	}
	// Elo does not manage a file that was only turned off or on.
	if s.Key == "" {
		return nil
	}
	record := s.Record
	existing, managed := registered.find(record.Key)
	if managed {
		record.Origin = strongest(existing.Origin, record.Origin)
		record.IsPinned = existing.IsPinned
	}
	if managed && s.Action == Keep {
		existing.Origin = record.Origin
		return registered.put(existing)
	}
	adopted, found := registered.findByFile(record.File)
	if !found || adopted.Key == record.Key {
		return registered.put(record)
	}
	record.Origin = strongest(record.Origin, adopted.Origin)
	return errors.Join(registered.remove(adopted.Key), registered.put(record))
}

func actionFor(record Record, registered registry, directory string) (Action, error) {
	existing, managed := registered.find(record.Key)
	if managed && existing.isPresent(directory) {
		return Keep, nil
	}
	// Another project has the same file, and others may need that one.
	if other, found := registered.findByFile(record.File); found && other.Key != record.Key && !other.Key.IsLocal() {
		return Collide, nil
	}
	if !exists(record.File.in(directory)) {
		return Download, nil
	}
	state, err := physicalState(record, directory)
	if err != nil || state != Managed {
		return Collide, err
	}
	return Reuse, nil
}

// physicalState reads the file, because the answer decides what will be replaced.
func physicalState(record Record, directory string) (State, error) {
	if !record.File.isValid() {
		return Missing, nil
	}
	path := record.File.in(directory)
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return Missing, nil
	}
	regular, err := isRegular(path)
	if err != nil || !regular {
		return Modified, err
	}
	hash, err := hashFile(path)
	if err != nil || hash != record.SHA512 {
		return Modified, err
	}
	return Managed, nil
}

// isFreeFor also accepts the very same file.
func isFreeFor(record Record, directory string) (bool, error) {
	state, err := physicalState(record, directory)
	return state != Modified, err
}

// exists also answers yes when it cannot know, so nothing is overwritten.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}
