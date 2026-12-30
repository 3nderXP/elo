package addon

import (
	"context"
	"errors"
	"os"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
)

// ChangeVersion changes only what the instance says about itself.
func (m Manager) ChangeVersion(name instance.Name, version instance.MinecraftVersion) error {
	if err := version.Check(); err != nil {
		return err
	}
	return m.exclusively(func() error {
		if _, err := m.library.Find(name); err != nil {
			return err
		}
		return m.library.SetVersion(name, version)
	})
}

// Apply downloads and checks every new file before it changes the instance. What does not work in
// the new version is turned off, or leaves with what no provider knows.
func (g Migration) Apply(ctx context.Context, removeIncompatible bool, report func(Progress)) error {
	steps := g.steps(removeIncompatible)
	if err := g.checkNames(steps); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(g.manager.directory(g.Instance), ".elo-download-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := g.manager.download(ctx, steps, staging, report); err != nil {
		return err
	}
	return g.manager.exclusively(func() error { return g.publish(steps, staging, removeIncompatible) })
}

func (g Migration) steps(removeIncompatible bool) []Step {
	var steps []Step
	for _, change := range g.Changes {
		if change.isDownloaded() {
			steps = append(steps, g.download(change))
		}
		if change.Fate == Returning && change.keepsRelease() {
			steps = append(steps, Step{Record: change.Current.turnedOn(), Previous: change.Current, Action: TurnOn})
		}
		if removeIncompatible && change.IsIncompatible() {
			steps = append(steps, Step{Record: change.Current, Action: Remove})
		}
		if !removeIncompatible && change.hasNothing() {
			steps = append(steps, Step{Record: change.Current.turnedOff(g.To), Previous: change.Current, Action: TurnOff})
		}
	}
	return steps
}

// checkNames finds another file with the name that an addon gets when it is turned off or on.
func (g Migration) checkNames(steps []Step) error {
	var taken []File
	for _, step := range steps {
		if !step.isSwitch() {
			continue
		}
		free, err := step.hasFreeName(g.manager.directory(g.Instance))
		if err != nil {
			return err
		}
		if !free {
			taken = append(taken, step.File)
		}
	}
	if len(taken) > 0 {
		return CollisionError{Files: taken}
	}
	return nil
}

func (g Migration) download(change Change) Step {
	step := Step{Record: change.Target, Previous: change.Current, Action: Replace, remote: change.release.File}
	step.Dependencies = g.dependencyKeys(change)
	if change.Fate == Added {
		step.Previous, step.Action = Record{}, Download
	}
	return step
}

func (g Migration) publish(steps []Step, staging string, removeIncompatible bool) error {
	registered, err := g.manager.registry(g.Instance)
	if err != nil {
		return err
	}
	directory := g.manager.directory(g.Instance)
	if err := errors.Join(g.checkUnchanged(registered, directory, removeIncompatible), g.checkNames(steps)); err != nil {
		return err
	}
	metadata, err := g.manager.library.WithVersion(g.Instance, g.To)
	if err != nil {
		return err
	}
	change := history.Change{
		Summary:   history.Summary{Action: history.ChangeVersion, Subjects: []string{string(g.From), string(g.To)}},
		Documents: []history.Document{metadata},
	}
	for _, step := range steps {
		if err := step.addTo(&change, staging, directory); err != nil {
			return err
		}
		if err := step.register(&registered); err != nil {
			return err
		}
	}
	return g.manager.commit(g.Instance, registered, change)
}

func (g Migration) checkUnchanged(registered registry, directory string, removeIncompatible bool) error {
	for _, change := range g.Changes {
		if change.Fate == Foreign {
			continue
		}
		if change.Fate == Added {
			if err := g.download(change).checkUnchanged(registered, directory); err != nil {
				return err
			}
			continue
		}
		record, found := registered.find(change.Current.Key)
		if !found || record.File != change.Current.File || record.SHA512 != change.Current.SHA512 {
			return ChangedError{File: change.Current.File}
		}
		if !change.arrives() && !change.hasNothing() && !(removeIncompatible && change.IsIncompatible()) {
			continue
		}
		if err := change.checkFile(directory); err != nil {
			return err
		}
	}
	return nil
}

// checkFile keeps what the user changed after the analysis.
func (c Change) checkFile(directory string) error {
	state, err := physicalState(c.Current, directory)
	if err != nil {
		return err
	}
	if state == Modified || (c.arrives() && (state == Missing) != (c.Fate == Restore)) {
		return ChangedError{File: c.Current.File}
	}
	return nil
}

func (g Migration) dependencyKeys(change Change) []Key {
	var keys []Key
	for _, needed := range change.needs {
		if found, ok := findNeeded(g.Changes, change.Current.Key.Provider(), needed); ok {
			keys = append(keys, found.Current.Key)
		}
	}
	return keys
}
