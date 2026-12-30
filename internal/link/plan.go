package link

import (
	"errors"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
)

// plan is a set of changes checked before the user confirms them, and the problems
// of the paths that cannot be changed.
type plan struct {
	workspace workspace
	instance  instance.Name // linked by the plan; empty when it only releases
	decide    decision
	changes   []change
	problems  []error
}

type decision func(location) ([]step, error)

type change struct {
	at    location
	steps []step
}

// newPlan checks every path, so a problem with one of them is found before
// anything is changed.
func newPlan(w workspace, name instance.Name, paths []Path, decide decision) plan {
	planned := plan{workspace: w, instance: name, decide: decide}
	for _, path := range paths {
		next, err := planned.check(path)
		if err != nil {
			planned.problems = append(planned.problems, err)
			continue
		}
		if len(next.steps) > 0 {
			planned.changes = append(planned.changes, next)
		}
	}
	return planned
}

func (p plan) check(path Path) (change, error) {
	at, err := p.workspace.inspect(path)
	if err != nil {
		return change{}, err
	}
	steps, err := p.decide(at)
	return change{at: at, steps: steps}, err
}

func (p plan) problem() error {
	return errors.Join(p.problems...)
}

func (p plan) has(wanted step) bool {
	return slices.ContainsFunc(p.changes, func(planned change) bool {
		return slices.Contains(planned.steps, wanted)
	})
}

func (p plan) apply() error {
	records, err := readRecords(p.workspace.home, p.workspace.minecraft)
	if err != nil {
		return err
	}
	if !slices.Equal(records.paths(), p.workspace.records.paths()) {
		return ChangedError{Path: p.workspace.home.StateFile()}
	}
	p.workspace.records = records

	if err := p.checkSystem(); err != nil {
		return err
	}
	started := false
	for _, planned := range p.changes {
		if err := p.applyChange(planned, &started); err != nil {
			return incompleteIf(started, err)
		}
	}
	return nil
}

// checkSystem looks for what would stop the changes in the middle. Found only after a deletion, a
// directory without links would leave neither files nor link.
func (p plan) checkSystem() error {
	if p.has(createLink) {
		if err := p.workspace.files.CheckLinks(p.workspace.minecraft); err != nil {
			return err
		}
	}
	for _, planned := range p.changes {
		if err := p.workspace.files.CheckUnused(planned.at.place); err != nil {
			return err
		}
	}
	return nil
}

func (p plan) applyChange(planned change, started *bool) error {
	// The game or another program may have changed something while the user decided.
	current, err := p.check(planned.at.path)
	if err != nil {
		return err
	}
	if !slices.Equal(current.steps, planned.steps) {
		return ChangedError{Path: current.at.place}
	}
	for _, next := range current.steps {
		*started = true
		if err := p.workspace.run(next, current.at, p.instance); err != nil {
			return err
		}
	}
	return nil
}

func incompleteIf(started bool, err error) error {
	if !started {
		return err
	}
	return IncompleteError{Cause: err}
}
