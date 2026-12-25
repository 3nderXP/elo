package tui

import (
	"context"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
)

// work is what the interface does for the user, one operation at a time. It lets the
// program end only after unfinished files are deleted.
type work struct {
	context context.Context
	cancel  context.CancelFunc
	// discard deletes what a question keeps on the disk until it is answered.
	discard func()

	running sync.WaitGroup
	mutex   sync.Mutex
	ended   bool
}

func newWork() *work {
	w := &work{discard: func() {}}
	w.context, w.cancel = context.WithCancel(context.Background())
	return w
}

// begin prepares an operation, which has its own cancellation.
func (w *work) begin(operation tea.Cmd) tea.Cmd {
	w.context, w.cancel = context.WithCancel(context.Background())
	return func() tea.Msg {
		if !w.enter() {
			return nil
		}
		defer w.running.Done()
		return operation()
	}
}

func (w *work) enter() bool {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if !w.ended {
		w.running.Add(1)
	}
	return !w.ended
}

// end cancels the operation, waits for it, and deletes what it left.
func (w *work) end() {
	w.mutex.Lock()
	w.ended = true
	w.mutex.Unlock()
	w.cancel()
	w.running.Wait()
	w.discard()
}

type longWork func(ctx context.Context, report func(addon.Progress)) tea.Msg

// watch runs long work and delivers its progress, one message at a time, and then its
// result. Nobody may be listening after a cancellation.
func (w *work) watch(long longWork) tea.Cmd { return w.watchAs("", long) }

// watchAs also says what the work is, when it is not a download.
func (w *work) watchAs(heading string, long longWork) tea.Cmd {
	return func() tea.Msg {
		ctx := w.context
		progress, result := make(chan tea.Msg), make(chan tea.Msg, 1)
		next := func() tea.Msg {
			select {
			case message := <-progress:
				return message
			case message := <-result:
				return message
			}
		}
		w.running.Go(func() {
			result <- long(ctx, func(reached addon.Progress) {
				select {
				case progress <- progressed{Progress: reached, heading: heading, next: next}:
				case <-ctx.Done():
				}
			})
		})
		return next()
	}
}
