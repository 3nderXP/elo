package link

import (
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
)

// situation is what Elo manages at this moment.
type situation struct {
	workspace workspace
	library   instance.Library
	folders   []string
}

func (m Manager) current() (situation, error) {
	chosen, err := settings.Load(m.home)
	if err != nil {
		return situation{}, err
	}
	// Without this check, a disk that is not mounted looks like empty paths.
	minecraft, err := chosen.MinecraftDirectory()
	if err != nil {
		return situation{}, err
	}
	active, err := parseOptionalName(chosen.ActiveInstance())
	if err != nil {
		return situation{}, err
	}
	records, err := readRecords(m.home, minecraft)
	if err != nil {
		return situation{}, err
	}
	place := workspace{home: m.home, minecraft: minecraft, active: active, files: m.files, records: records, ownerships: instance.OwnershipsIn(chosen)}
	return situation{
		workspace: place,
		library:   m.library,
		folders:   chosen.ManagedFolders(),
	}, place.checkMinecraft()
}

func parseOptionalName(text string) (instance.Name, error) {
	if text == "" {
		return "", nil
	}
	return instance.ParseName(text)
}

// selection has the paths of an operation. The ignored ones are listed by an
// instance, but cannot be linked safely.
type selection struct {
	paths   []Path
	ignored []string
}

// selectFor returns the paths of an instance together with every recorded path,
// which may belong to an instance that was active before.
func (s situation) selectFor(name instance.Name) (selection, error) {
	recorded, err := parsePaths(s.workspace.records.paths())
	if err != nil {
		return selection{}, err
	}
	backedUp, err := s.workspace.backedUpPaths()
	if err != nil {
		return selection{}, err
	}
	return s.selectWith(slices.Concat(recorded, s.hiddenIn(backedUp)), name)
}

// hiddenIn returns the backups that must go back before the folder around them is linked.
func (s situation) hiddenIn(backedUp []Path) []Path {
	return slices.DeleteFunc(backedUp, func(path Path) bool {
		return !slices.ContainsFunc(s.workspace.ownerships.OwnPaths(), func(own string) bool { return path.isInside(Path(own)) })
	})
}

// selectEverything also returns backups that no record mentions.
func (s situation) selectEverything() (selection, error) {
	recorded, err := parsePaths(s.workspace.records.paths())
	if err != nil {
		return selection{}, err
	}
	backedUp, err := s.workspace.backedUpPaths()
	if err != nil {
		return selection{}, err
	}
	return s.selectWith(slices.Concat(recorded, backedUp), s.workspace.active)
}

func (s situation) selectWith(inUse []Path, name instance.Name) (selection, error) {
	wanted, err := parsePaths(slices.Concat(s.folders, s.workspace.ownerships.OwnPaths()))
	if err != nil {
		return selection{}, err
	}
	own, err := s.ownPaths(name)
	if err != nil {
		return selection{}, err
	}
	var ignored []string
	for _, text := range own {
		path, err := ParsePath(text)
		if err != nil {
			ignored = append(ignored, text)
			continue
		}
		wanted = append(wanted, path)
	}
	paths, conflicting := selectPaths(inUse, wanted)
	for _, path := range conflicting {
		ignored = append(ignored, string(path))
	}
	return selection{paths: paths, ignored: ignored}, nil
}

func (s situation) ownPaths(name instance.Name) ([]string, error) {
	if name == "" {
		return nil, nil
	}
	return s.library.ManagedPaths(name)
}

func (s situation) provides(name instance.Name, path Path) (bool, error) {
	if path == settings.SavesFolder {
		return true, nil
	}
	return exists(s.workspace.source(name, path))
}
