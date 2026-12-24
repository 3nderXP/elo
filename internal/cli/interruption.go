package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// stopWhenAsked lets an operation delete its unfinished files when the user presses
// ctrl+c or closes the terminal.
func stopWhenAsked(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}

// unlessStopped stops waiting for an answer that will not come. Reading from a terminal
// cannot be interrupted, so the abandoned work ends with the program.
func unlessStopped(ctx context.Context, work func() error) error {
	done := make(chan error, 1)
	go func() { done <- work() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
