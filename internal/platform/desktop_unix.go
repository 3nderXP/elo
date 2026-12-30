//go:build unix

package platform

import (
	"errors"

	"github.com/3nderXP/elo/internal/update"
)

// createMenuLink is only for Windows.
func createMenuLink(string, update.Installation) error { return errors.ErrUnsupported }

// AddCommands leaves it to the user, because each shell has its own file for this.
func (Desktop) AddCommands(string) (isFound bool, err error) { return false, nil }

func (Desktop) RemoveCommands(string) error { return nil }
