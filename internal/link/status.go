package link

import (
	"os"

	"github.com/3nderXP/elo/internal/instance"
)

type State int

const (
	Unmanaged State = iota
	Linked
	BrokenLink
	DivergentLink
	MissingLink
	InstanceMismatch
	ExternalLink
	RealDirectory
	// Rewritten files return to the instance the next time that Elo changes the links.
	Rewritten
	// Shared files are not of any instance until Elo changes the links.
	Shared
)

type Status struct {
	Minecraft string
	Active    instance.Name
	Paths     []PathStatus
}

type PathStatus struct {
	Path     Path
	Instance instance.Name
	Original Original
	State    State
}

// IsConsistent tells whether the disk agrees with the records.
func (s Status) IsConsistent() bool {
	for _, status := range s.Paths {
		switch status.State {
		case BrokenLink, DivergentLink, MissingLink, InstanceMismatch:
			return false
		}
	}
	return true
}

func (m Manager) Status() (Status, error) {
	current, err := m.current()
	if err != nil {
		return Status{}, err
	}
	selected, err := current.selectEverything()
	if err != nil {
		return Status{}, err
	}
	status := Status{Minecraft: current.workspace.minecraft, Active: current.workspace.active}
	for _, path := range selected.paths {
		at, err := current.workspace.inspect(path)
		if err != nil {
			return Status{}, err
		}
		if at.isAbsent() {
			continue
		}
		status.Paths = append(status.Paths, PathStatus{
			Path:     path,
			Instance: at.instance,
			Original: at.original,
			State:    at.state(current.workspace.active),
		})
	}
	return status, nil
}

// isAbsent tells that nobody ever had it. The mod that writes it may not be installed.
func (l location) isAbsent() bool {
	return l.isOwn && l.occupant == nothing && l.instance == "" && l.original == ""
}

func (l location) state(active instance.Name) State {
	// Files of the user are waiting in the backup, and nothing replaces them.
	if l.instance == "" && l.original == BackedUp {
		return MissingLink
	}
	if l.instance == "" {
		return l.unmanagedState()
	}
	if l.instance != active || l.isUnrecorded {
		return InstanceMismatch
	}
	switch l.occupant {
	case ownLink:
		return l.ownLinkState()
	case foreignLink:
		return DivergentLink
	case rewrittenFile:
		return Rewritten
	}
	return MissingLink
}

func (l location) unmanagedState() State {
	if l.isNew {
		return Rewritten
	}
	if l.isOwn && l.occupant == realFiles {
		return Shared
	}
	switch l.occupant {
	case foreignLink:
		return ExternalLink
	case realFiles:
		return RealDirectory
	}
	return Unmanaged
}

func (l location) ownLinkState() State {
	if _, err := os.Stat(l.place); err != nil {
		return BrokenLink
	}
	return Linked
}
