package tui

// finding is a choice among what Elo found. After that come another one, which the user looks
// for, and none.
type finding[T any] struct {
	found  []T
	chosen int
	other  *textField
}

func newFinding[T any](found []T) finding[T] {
	return finding[T]{found: found, other: newTextField(description{}, "")}
}

func (f *finding[T]) chooseOther() { f.chosen = len(f.found) }
func (f *finding[T]) chooseNone()  { f.chosen = len(f.found) + 1 }

func (f finding[T]) isOther() bool { return f.chosen == len(f.found) }

// known is empty for another one and for none.
func (f finding[T]) known() (chosen T, exists bool) {
	if f.chosen >= len(f.found) {
		return chosen, false
	}
	return f.found[f.chosen], true
}
