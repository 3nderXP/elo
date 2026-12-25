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

// heir is an instance that must have the file that the game uses now.
type heir struct {
	name instance.Name
	copy step
}

// copySteps give what the game uses now to the instances that have none.
func (s situation) copySteps(at location, name instance.Name) ([]step, error) {
	if !at.isOwn || at.isNew {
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

func (s situation) heirs(at location, name instance.Name) []heir {
	if at.instance == name {
		return nil
	}
	if at.instance != "" {
		return s.heirsOfInstance(at, name)
	}
	if !at.isUsable() {
		return nil
	}
	selected := heir{name: name, copy: copyToSelected}
	active := s.workspace.active
	if active == name || !s.library.Contains(active) {
		return []heir{selected}
	}
	// The file is of nobody: the game saved it while the active instance was in use.
	return []heir{{name: active, copy: copyToActive}, selected}
}

// heirsOfInstance shares the choices of the player. What a mod wrote in another instance
// stays there, and only what the user had before Elo is copied.
func (s situation) heirsOfInstance(at location, name instance.Name) []heir {
	if at.isGameFile() && at.isUsable() {
		return []heir{{name: name, copy: copyToSelected}}
	}
	if !at.isGameFile() && at.original == BackedUp && at.hasBackup {
		return []heir{{name: name, copy: copyOriginalToSelected}}
	}
	return nil
}

// isUsable refuses a link that the user made, because it shares the file on purpose.
func (l location) isUsable() bool {
	if l.occupant == nothing || l.occupant == foreignLink {
		return false
	}
	info, err := os.Stat(l.place)
	return err == nil && (info.Mode().IsRegular() || info.IsDir() && !l.isGameFile())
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
