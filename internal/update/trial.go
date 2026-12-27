package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	trialPrefix = ".trial-"
	wordsFile   = "words"
	openedFile  = "opened"

	// trialProgram leaves a file only when a person can see it, and waits so that the window
	// stays open.
	trialProgram = `#!/bin/sh
here="$(dirname "$0")"
[ -t 1 ] || exit 1
: >"$here/` + openedFile + `"
cat "$here/` + wordsFile + `"
read -r answer
`
)

const (
	timeBetweenLooks = 100 * time.Millisecond
	// timeAfterFailure is for a window that opened although its command says that it failed.
	timeAfterFailure = 500 * time.Millisecond
	timeForGuess     = 6 * time.Second
	timeForLastGuess = 10 * time.Second
	// timeForKnownWay is longer because some terminals ask the user before they run something.
	timeForKnownWay = 30 * time.Second
)

// Trial finds out how a terminal opens a program, by opening a small one in each way. Its files
// stay beside the program of Elo, because a terminal may not see every folder.
type Trial struct {
	desktop  Desktop
	folder   string
	program  string
	words    string
	ways     []Terminal
	attempts []attempt
	// Report tells how many ways were tried. It may be nil.
	Report func(tried, total int)
}

type attempt struct {
	way    Terminal
	folder string
	// hasFailed is true when the command said so, and isRefused when the user did.
	hasFailed, isRefused bool
}

func (a attempt) hasOpened() bool {
	_, err := os.Stat(filepath.Join(a.folder, openedFile))
	return err == nil && !a.isRefused
}

// NewTrial prepares a trial of a terminal. The window shows the words.
func (i Installation) NewTrial(desktop Desktop, terminal Terminal, words string) (*Trial, error) {
	if err := i.dropTrials(); err != nil {
		return nil, err
	}
	folder, err := os.MkdirTemp(i.root, trialPrefix)
	if err != nil {
		return nil, err
	}
	return &Trial{desktop: desktop, folder: folder, program: i.Program(), words: words, ways: desktop.WaysToOpen(terminal)}, nil
}

// dropTrials deletes what an interrupted one left.
func (i Installation) dropTrials() error {
	left, err := filepath.Glob(filepath.Join(i.root, trialPrefix+"*"))
	if err != nil {
		return err
	}
	return removeAll(left)
}

// Next opens the terminal until a window shows the words, and returns the way that did it. Each
// call goes on from the last one, which did not work for the user. It finds nothing when no
// way is left.
func (t *Trial) Next(ctx context.Context) (way Terminal, isFound bool, err error) {
	if len(t.attempts) > 0 {
		t.refuseOpened()
	}
	for len(t.ways) > 0 {
		t.report()
		way, t.ways = t.ways[0], t.ways[1:]
		if way.OpensOnlyElo() {
			return t.openWithFile(way)
		}
		way, isFound, err = t.try(ctx, way)
		if err != nil || isFound {
			return way, isFound, err
		}
	}
	return Terminal{}, false, nil
}

func (t *Trial) report() {
	if t.Report != nil {
		t.Report(len(t.attempts), len(t.attempts)+len(t.ways))
	}
}

func (t *Trial) refuseOpened() {
	for position := range t.attempts {
		t.attempts[position].isRefused = t.attempts[position].isRefused || t.attempts[position].hasOpened()
	}
}

// openWithFile opens Elo itself, because the file of the terminal has only the command of Elo.
// Only the user can tell whether it worked.
func (t *Trial) openWithFile(way Terminal) (Terminal, bool, error) {
	_, err := t.desktop.Open(way, t.program)
	return way, err == nil, nil
}

func (t *Trial) try(ctx context.Context, way Terminal) (found Terminal, isFound bool, err error) {
	started := attempt{way: way, folder: filepath.Join(t.folder, fmt.Sprint(len(t.attempts)))}
	program, err := started.prepare(t.words)
	if err != nil {
		return Terminal{}, false, err
	}
	t.attempts = append(t.attempts, started)
	ended, err := t.desktop.Open(way, program)
	if err != nil {
		return Terminal{}, false, nil
	}
	return t.wait(ctx, ended, t.timeFor(way))
}

func (t *Trial) timeFor(way Terminal) time.Duration {
	switch {
	case !way.IsGuess:
		return timeForKnownWay
	case len(t.ways) == 0:
		return timeForLastGuess
	}
	return timeForGuess
}

func (a attempt) prepare(words string) (program string, err error) {
	program = filepath.Join(a.folder, ProgramName)
	return program, errors.Join(
		os.Mkdir(a.folder, 0o755),
		os.WriteFile(filepath.Join(a.folder, wordsFile), []byte(words+"\n"), 0o644),
		os.WriteFile(program, []byte(trialProgram), 0o755),
	)
}

// wait also looks at the earlier attempts, because a slow window may open during the next one.
func (t *Trial) wait(ctx context.Context, ended <-chan error, limit time.Duration) (found Terminal, isFound bool, err error) {
	timeout, looks := time.NewTimer(limit), time.NewTicker(timeBetweenLooks)
	defer timeout.Stop()
	defer looks.Stop()
	for {
		if way, isFound := t.opened(); isFound {
			return way, true, nil
		}
		select {
		case <-ctx.Done():
			return Terminal{}, false, ctx.Err()
		case <-timeout.C:
			return Terminal{}, false, nil
		case problem := <-ended:
			ended = nil
			t.attempts[len(t.attempts)-1].hasFailed = problem != nil
			if problem != nil && !t.mayStillOpen() {
				timeout.Reset(timeAfterFailure)
			}
		case <-looks.C:
		}
	}
}

// mayStillOpen is true when nothing is left to try and the window of an earlier way may be late.
func (t *Trial) mayStillOpen() bool {
	isPending := func(made attempt) bool { return !made.hasFailed && !made.isRefused }
	return len(t.ways) == 0 && slices.ContainsFunc(t.attempts, isPending)
}

func (t *Trial) opened() (way Terminal, isFound bool) {
	for _, made := range t.attempts {
		if made.hasOpened() {
			return made.way, true
		}
	}
	return Terminal{}, false
}

// End deletes the files of the trial. A window that is still open goes on, because it already
// read them.
func (t *Trial) End() error { return os.RemoveAll(t.folder) }
