package tui

import (
	"cmp"
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

// findProblems does not wait long to know which updates exist.
func (o operations) findProblems(name instance.Name) ([]addon.Finding, error) {
	ctx, cancel := context.WithTimeout(o.work.context, patienceForDependencies)
	defer cancel()
	return o.core.Addons.CheckUpdates(ctx, name)
}

// withProblemsLeft checks again after a change, and opens the window while there is something to solve.
func (o operations) withProblemsLeft(name instance.Name, done finished) finished {
	findings, err := o.findProblems(name)
	switch {
	case err != nil:
		// It must not hide what was just done.
		return done
	case len(findings) == 0:
		done.notice += "\n" + o.text.Problems.NoneLeft
		return done
	}
	done.window = newProblemsWindow(o, name, findings)
	return done
}

func (o operations) check(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		findings, err := o.findProblems(name)
		if err != nil {
			return failed{problem: err}
		}
		if len(findings) == 0 {
			return finished{heading: string(name), notice: o.text.Problems.None}
		}
		return offered{window: newProblemsWindow(o, name, findings)}
	}
}

// problemsBeforeOpening is empty when nothing serious is known. A check that fails must not
// keep the user from the game.
func (o operations) problemsBeforeOpening(name instance.Name) string {
	findings, _ := o.core.Addons.Check(name)
	count := addon.CountSerious(findings)
	if count == 0 {
		return ""
	}
	return o.text.Problems.BeforeOpening(count, string(name))
}

// warningAfter completes the notice of a change that leaves problems in an instance.
func (o operations) warningAfter(name instance.Name) string {
	problems := o.problemsBeforeOpening(name)
	if problems == "" {
		return ""
	}
	return "\n▲ " + problems
}

func (o operations) recognize(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		planned, err := o.core.Addons.PlanRecognition(o.work.context, name)
		if err != nil {
			return failed{problem: err}
		}
		text := o.text.Addons
		var notes []string
		if len(planned.Unknown) > 0 {
			notes = append(notes, text.NotRecognized(explain.Names(planned.Unknown)))
		}
		if len(planned.Repeated) > 0 {
			notes = append(notes, "▲ "+text.RepeatedFiles(filesOf(planned.Repeated)))
		}
		if len(planned.Records) == 0 {
			return offered{window: newNotice(o.text, o.text.Workshop.Recognize, strings.Join(append([]string{text.NoneRecognized}, notes...), "\n\n"))}
		}
		question := []string{text.ConfirmRecognized(len(planned.Records)), namesOf(planned.Records)}
		return asked{
			title:    o.text.Workshop.Recognize,
			question: strings.Join(append(question, notes...), "\n\n"),
			accept:   o.text.Workshop.Adopt,
			apply:    attempt(planned.Apply, text.RecognizedDone(len(planned.Records))),
		}
	}
}

func filesOf(records []addon.Record) []string {
	files := make([]string, len(records))
	for i, record := range records {
		files[i] = record.File.String()
	}
	return files
}

// undo takes back the last change. It is also the way out of an interrupted one.
func (o operations) undo(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		planned, err := o.core.Addons.PlanUndo(name)
		if err != nil {
			return failed{problem: err}
		}
		text := o.text.History
		change := explain.ChangeSummary(planned.Summary, text)
		question := []string{text.Confirm(change, planned.At.Local().Format(text.DateLayout))}
		if planned.IsInterrupted {
			question = []string{text.Interrupted(string(name)), change}
		}
		return asked{
			title:    o.text.Workshop.UndoLast,
			question: strings.Join(append(question, explain.Reversal(planned.Reversal, text)...), "\n\n"),
			accept:   o.text.Workshop.Undo,
			apply:    attempt(planned.Apply, text.Undone(cmp.Or(change, string(name)))),
		}
	}
}
