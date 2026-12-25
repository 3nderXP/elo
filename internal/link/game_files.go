package link

import (
	"os"

	"github.com/3nderXP/elo/internal/instance"
)

// oldSuffix ends the name that the game gives to the file it is about to replace. When
// that file is a link, the link gets the name.
const oldSuffix = "_old"

func (l location) isGameFile() bool {
	return instance.IsGameFile(string(l.path))
}

// isAbsentGameFile tells that the game never saved the file. OptiFine, for example, may
// not be installed.
func (l location) isAbsentGameFile() bool {
	return l.isGameFile() && l.occupant == nothing && l.instance == "" && l.original == ""
}

// heir is an instance that must have the file that the game uses now.
type heir struct {
	name instance.Name
	copy step
}

// copySteps give the file that the game uses now to the instances that have none.
func (s situation) copySteps(at location, name instance.Name) ([]step, error) {
	if !at.isGameFile() || !at.isUsable() {
		return nil, nil
	}
	var steps []step
	for _, next := range s.heirs(at, name) {
		provided, err := s.provides(next.name, at.path)
		if err != nil {
			return nil, err
		}
		if !provided {
			steps = append(steps, next.copy)
		}
	}
	return steps, nil
}

// heirs has the active instance only when the file is of nobody: the game saved it while
// that instance was in use.
func (s situation) heirs(at location, name instance.Name) []heir {
	active := s.workspace.active
	selected := heir{name: name, copy: copyToSelected}
	if at.instance == name {
		return nil
	}
	if at.instance != "" || active == name || !s.library.Contains(active) {
		return []heir{selected}
	}
	return []heir{{name: active, copy: copyToActive}, selected}
}

// isUsable refuses a link that the user made, because it shares the file on purpose.
func (l location) isUsable() bool {
	if l.occupant == nothing || l.occupant == foreignLink {
		return false
	}
	info, err := os.Stat(l.place)
	return err == nil && info.Mode().IsRegular()
}

// collect takes a file that the game saved over a link to the instance of that link.
func (w workspace) collect(at location) error {
	owned := w.source(at.instance, at.path)
	target, isLink, err := w.files.LinkTarget(at.place + oldSuffix)
	if err != nil {
		return err
	}
	if isLink && target == owned {
		if err := w.files.Unlink(at.place + oldSuffix); err != nil {
			return err
		}
	}
	return w.move(at.place, owned)
}
