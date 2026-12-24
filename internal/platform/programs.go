package platform

import (
	"context"
	"os"
	"os/exec"
)

// Programs runs other programs in the terminal of the user.
type Programs struct{}

func (Programs) Run(ctx context.Context, program string, arguments ...string) error {
	command := exec.CommandContext(ctx, program, arguments...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}
