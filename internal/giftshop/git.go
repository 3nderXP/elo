package giftshop

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// git runs the program of the author's computer, which already knows how to sign in.
func git(ctx context.Context, folder string, arguments ...string) (string, error) {
	command := exec.CommandContext(ctx, "git", arguments...)
	command.Dir = folder
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w\n%s", strings.Join(arguments, " "), err, output)
	}
	return string(output), nil
}

// steps stops at the first command that fails.
func steps(ctx context.Context, folder string, commands ...[]string) error {
	for _, arguments := range commands {
		if _, err := git(ctx, folder, arguments...); err != nil {
			return err
		}
	}
	return nil
}
