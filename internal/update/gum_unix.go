//go:build unix

package update

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func (i Installation) tools() string { return filepath.Join(i.root, "tools") }

// gum returns the private copies that the installer of the Bash version downloaded.
func (i Installation) gum() ([]string, error) {
	return filepath.Glob(filepath.Join(i.tools(), "gum-*"))
}

// dropGum deletes what only the Bash version uses, once none of its releases is left to go
// back to.
func (i Installation) dropGum(commandFolder string) error {
	interfaces, err := filepath.Glob(filepath.Join(i.releases(), "*", bashInterfaceFile))
	if err != nil || len(interfaces) > 0 {
		return err
	}
	tools, err := i.gum()
	if err != nil || len(tools) == 0 {
		return err
	}
	if err := i.preserveGum(commandFolder); err != nil {
		return err
	}
	if err := removeAll(tools); err != nil {
		return err
	}
	wasEmpty(i.tools())
	return nil
}

// preserveGum keeps the command that old versions of the installer shared with other
// programs. It is a link to a file that is about to be deleted.
func (i Installation) preserveGum(commandFolder string) error {
	tools, err := filepath.EvalSymlinks(i.tools())
	if err != nil {
		return nil
	}
	command := filepath.Join(commandFolder, "gum")
	target, err := filepath.EvalSymlinks(command)
	if err != nil || !strings.HasPrefix(target, filepath.Join(tools, "gum-")) {
		return nil
	}
	copied := filepath.Join(commandFolder, ".elo-gum-preserved")
	if err := copyProgram(target, copied); err != nil {
		return errors.Join(err, os.Remove(copied))
	}
	return os.Rename(copied, command)
}
