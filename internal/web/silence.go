package web

import (
	"context"
	"errors"
	"io"
	"time"
)

var errSilent = errors.New("the connection stopped sending data")

// silenceWatch reads an answer and gives up when nothing arrives for a while. A limit
// for the whole answer would break large downloads on slow connections.
type silenceWatch struct {
	body     io.ReadCloser
	context  context.Context
	cancel   context.CancelCauseFunc
	timer    *time.Timer
	patience time.Duration
}

func watchSilence(ctx context.Context, patience time.Duration) (context.Context, *silenceWatch) {
	watched, cancel := context.WithCancelCause(ctx)
	timer := time.AfterFunc(patience, func() { cancel(errSilent) })
	return watched, &silenceWatch{context: watched, cancel: cancel, timer: timer, patience: patience}
}

func (w *silenceWatch) Read(content []byte) (int, error) {
	count, err := w.body.Read(content)
	w.timer.Reset(w.patience)
	return count, w.explain(err)
}

// explain tells silence apart from an interruption by the user.
func (w *silenceWatch) explain(err error) error {
	if err != nil && context.Cause(w.context) == errSilent {
		return errSilent
	}
	return err
}

func (w *silenceWatch) stop() {
	w.timer.Stop()
	w.cancel(nil)
}

func (w *silenceWatch) Close() error {
	defer w.stop()
	return w.body.Close()
}
