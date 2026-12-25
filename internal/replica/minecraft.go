package replica

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// Found is what the user has in .minecraft.
type Found struct {
	Items []Item
	// Unknown is what Elo cannot tell if it should be separate.
	Unknown []Item
	// Shared stays in .minecraft, where every instance uses it.
	Shared []string
	// Target is empty when nothing tells the version.
	Target instance.Target
}

type Choice struct {
	Name            instance.Name
	Target          instance.Target
	IncludesUnknown bool
}

// survey is Found with everything that is needed to copy it.
type survey struct {
	known, unknown tree
	shared         []string
	minecraft      string
}

// FindInMinecraft tells what an instance made from .minecraft would have.
func (m Manager) FindInMinecraft() (Found, error) {
	seen, err := m.survey()
	if err != nil {
		return Found{}, err
	}
	return Found{
		Items:   seen.known.items(),
		Unknown: seen.unknown.items(),
		Shared:  seen.shared,
		Target:  detectTarget(seen.minecraft),
	}, nil
}

func (m Manager) PlanFromMinecraft(chosen Choice) (Replica, error) {
	var unknown []Item
	return m.plan(Replica{
		Name: chosen.Name,
		gather: func() (tree, error) {
			seen, err := m.survey()
			if err != nil || !chosen.IncludesUnknown {
				return seen.known, err
			}
			unknown = seen.unknown.items()
			return append(seen.known, seen.unknown...), nil
		},
		publish: func(prepared string) error {
			imported := instance.Imported{Target: chosen.Target}
			for _, item := range unknown {
				imported.ExtraPaths = append(imported.ExtraPaths, item.Path)
			}
			return m.library.Adopt(chosen.Name, prepared, imported)
		},
	})
}

func (m Manager) survey() (survey, error) {
	chosen, err := settings.Load(m.home)
	if err != nil {
		return survey{}, err
	}
	// The files of the user are in the backups, and the ones in .minecraft are of the
	// instance.
	if active := chosen.ActiveInstance(); active != "" {
		return survey{}, InUseError{Name: instance.Name(active)}
	}
	minecraft, err := chosen.MinecraftDirectory()
	if err != nil {
		return survey{}, err
	}
	seen := survey{minecraft: minecraft}
	for _, folder := range chosen.ManagedFolders() {
		if err := m.add(&seen.known, minecraft, folder); err != nil {
			return survey{}, err
		}
	}
	if err := m.addExtras(&seen); err != nil {
		return survey{}, err
	}
	if len(seen.known.items())+len(seen.unknown.items()) == 0 {
		return survey{}, NothingFoundError{Path: minecraft}
	}
	return seen, nil
}

func (m Manager) addExtras(seen *survey) error {
	extras, err := m.links.ExtraFiles()
	if err != nil {
		return err
	}
	for _, extra := range extras {
		path := string(extra.Path)
		switch extra.Ownership {
		case instance.Own:
			err = m.add(&seen.known, seen.minecraft, path)
		case instance.Undecided:
			err = m.add(&seen.unknown, seen.minecraft, path)
		case instance.Common:
			seen.shared = append(seen.shared, path)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// add ignores what does not exist. A path that leads to Elo's own files would copy
// itself.
func (m Manager) add(to *tree, minecraft, path string) error {
	source := filepath.Join(minecraft, path)
	if _, err := os.Lstat(source); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if storage.Overlap(source, string(m.home)) {
		return storage.OverlapError{Path: source, Other: string(m.home)}
	}
	found, err := read(path, source)
	*to = append(*to, found...)
	return err
}
