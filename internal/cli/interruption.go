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
