package link

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
)

// ExtraFile is something in .minecraft, or in an instance, beside the standard folders.
type ExtraFile struct {
	Path      Path
	Ownership instance.Ownership
}

// ExtraFiles lists what the user can keep separate or share, by name. What nobody decided
// comes first.
func (m Manager) ExtraFiles() ([]ExtraFile, error) {
	current, err := m.current()
	if err != nil {
		return nil, err
	}
	names, err := namesIn(current.workspace.minecraft)
	if err != nil {
		return nil, err
	}
	instances, err := m.library.List()
	if err != nil {
		return nil, err
	}
	for _, listed := range instances {
		// Only the paths that Elo links count: an instance also has files of its own.
		for _, path := range current.workspace.ownerships.OwnPaths() {
			provided, err := exists(current.workspace.source(listed.Name, Path(path)))
			if err != nil {
				return nil, err
			}
			if provided {
				names = append(names, path)
			}
		}
	}
	slices.Sort(names)
	var found []ExtraFile
	for _, name := range slices.Compact(names) {
		ownership := current.workspace.ownerships.Of(name)
		path, err := ParsePath(name)
		if err != nil || ownership == instance.Untouched || slices.Contains(current.folders, name) {
			continue
		}
		found = append(found, ExtraFile{Path: path, Ownership: ownership})
	}
	isDecided := func(file ExtraFile) int { return min(1, int(file.Ownership)) }
	slices.SortStableFunc(found, func(first, second ExtraFile) int { return cmp.Compare(isDecided(first), isDecided(second)) })
	return found, nil
}

func namesIn(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

// Uncollected tells where the newest files of an instance are when the game or a mod put
// them in .minecraft, outside the instance.
func (m Manager) Uncollected(name instance.Name) (map[Path]string, error) {
	chosen, err := settings.Load(m.home)
	if err != nil || chosen.ActiveInstance() != string(name) {
		return nil, err
	}
	current, err := m.current()
	if err != nil {
		return nil, err
	}
	selected, err := current.selectEverything()
	if err != nil {
		return nil, err
	}
	found := map[Path]string{}
	for _, path := range selected.paths {
		at, err := current.workspace.inspect(path)
		if err != nil {
			return nil, err
		}
		provided, err := exists(current.workspace.source(name, path))
		if err != nil {
			return nil, err
		}
		state := at.state(name)
		if state == Rewritten || state == Shared && !provided {
			found[path] = at.place
		}
	}
	return found, nil
}

// ChooseOwnership takes effect when an instance is activated.
func (m Manager) ChooseOwnership(text string, isOwn bool) error {
	path, err := ParsePath(text)
	if err != nil {
		return err
	}
	return m.exclusively(func() error {
		chosen, err := settings.Load(m.home)
		if err != nil {
			return err
		}
		if !canChoose(path, chosen) {
			return NotChoosableError{Path: path}
		}
		return settings.ChoosePath(m.home, text, isOwn)
	})
}

func canChoose(path Path, chosen settings.Settings) bool {
	text := string(path)
	return !path.isNested() &&
		!slices.Contains(chosen.ManagedFolders(), text) &&
		instance.OwnershipsIn(chosen).Of(text) != instance.Untouched
}

// shareSteps leave in .minecraft the one that every instance uses: what the user had
// before Elo or, without it, the one in use.
func shareSteps(at location) ([]step, error) {
	hadNothing := at.original == Absent || at.original == Removed
	if at.instance == "" || !hadNothing {
		return releaseSteps(at)
	}
	switch at.occupant {
	case ownLink:
		return []step{removeLink, copyToMinecraft, forgetLink, forgetOriginal}, nil
	case nothing:
		return []step{copyToMinecraft, forgetLink, forgetOriginal}, nil
	case realFiles, rewrittenFile:
		return []step{forgetLink, forgetOriginal}, nil
	}
	return releaseSteps(at)
}

// recordMissing remembers which paths do not exist when an instance starts to be used.
// What appears at one of them was written by its mods.
func (w workspace) recordMissing(name instance.Name) error {
	// The plan changed the records after the workspace read them.
	records, err := readRecords(w.home, w.minecraft)
	if err != nil {
		return err
	}
	var missing []string
	for _, path := range w.ownerships.OwnPaths() {
		if instance.IsGameFile(path) {
			continue
		}
		_, err := os.Lstat(w.place(Path(path)))
		if errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, path)
		}
	}
	return records.setMissing(name, missing)
}

func (w workspace) forgetMissing() error {
	records, err := readRecords(w.home, w.minecraft)
	if err != nil {
		return err
	}
	return records.setMissing("", nil)
}

// isNew tells that mods of the active instance made what is at the path.
func (w workspace) isNew(at location) (bool, error) {
	hasRecord := at.instance != "" || at.original != ""
	if !at.isOwn || hasRecord || at.occupant != realFiles || !w.records.wasMissing(w.active, at.path) {
		return false, nil
	}
	provided, err := exists(w.source(w.active, at.path))
	return !provided, err
}
