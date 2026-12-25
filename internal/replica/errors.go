package replica

import "github.com/3nderXP/elo/internal/instance"

// InUseError means that .minecraft shows the files of an instance, and not of the user.
type InUseError struct {
	Name instance.Name
}

func (e InUseError) Error() string { return "an instance is active: " + string(e.Name) }

type NothingFoundError struct {
	Path string
}

func (e NothingFoundError) Error() string { return "nothing to copy in " + e.Path }
