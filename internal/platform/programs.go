package platform

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// Programs runs other programs in the terminal of the user.
type Programs struct{}

func (Programs) Run(ctx context.Context, program string, arguments ...string) error {
	command := exec.CommandContext(ctx, program, arguments...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}

// QuietPrograms runs other programs without touching the screen. A failure has the last
// line that the program wrote.
type QuietPrograms struct{}

// Leave starts a program that goes on alone, after this one ends.
func (QuietPrograms) Leave(program string, arguments ...string) error {
	command := exec.Command(program, arguments...)
	detach(command)
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

func (QuietPrograms) Run(ctx context.Context, program string, arguments ...string) error {
	output, err := exec.CommandContext(ctx, program, arguments...).CombinedOutput()
	if err == nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if last := lines[len(lines)-1]; last != "" {
		return errors.New(last)
	}
	return err
}
