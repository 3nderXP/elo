package addon

import (
	"slices"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
)

type NothingToUndoError struct{ Instance instance.Name }

func (e NothingToUndoError) Error() string { return "nothing to undo in " + string(e.Instance) }

// HistoryChangedError reports another change after the user was asked.
type HistoryChangedError struct{}

func (HistoryChangedError) Error() string { return "another change happened meanwhile" }

// History returns the changes that can be undone, the newest first.
func (m Manager) History(name instance.Name) ([]history.Point, error) {
	if _, err := m.library.Find(name); err != nil {
		return nil, err
	}
	return m.history.Points(m.directory(name))
}

// IsInterrupted tells whether the last change stopped in the middle, such as when the
// computer turns off. It must be undone before another one.
func (m Manager) IsInterrupted(name instance.Name) bool {
	points, err := m.history.Points(m.directory(name))
	return err == nil && slices.ContainsFunc(points, func(point history.Point) bool { return point.IsInterrupted })
}

// Undo is the checked undoing of the last change.
type Undo struct {
	history.Reversal
	instance instance.Name
	manager  Manager
}

func (m Manager) PlanUndo(name instance.Name) (Undo, error) {
	points, err := m.History(name)
	if err != nil {
		return Undo{}, err
	}
	if len(points) == 0 {
		return Undo{}, NothingToUndoError{Instance: name}
	}
	reversal, err := points[0].Reversal()
	return Undo{Reversal: reversal, instance: name, manager: m}, err
}

func (u Undo) Apply() error {
	return u.manager.exclusively(func() error {
		current, err := u.manager.PlanUndo(u.instance)
		if err != nil {
			return err
		}
		if !current.At.Equal(u.At) {
			return HistoryChangedError{}
		}
		return u.manager.history.Undo(current.Point, restorers)
	})
}
