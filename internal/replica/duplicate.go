package replica

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
)

// PlanDuplicate prepares another instance with everything that one has.
func (m Manager) PlanDuplicate(original, name instance.Name) (Replica, error) {
	if _, err := m.library.Find(original); err != nil {
		return Replica{}, err
	}
	return m.plan(Replica{
		Name:    name,
		gather:  func() (tree, error) { return m.filesOf(original) },
		publish: func(prepared string) error { return m.library.AdoptDuplicate(original, name, prepared) },
	})
}

func (m Manager) filesOf(name instance.Name) (tree, error) {
	directory := m.home.InstanceDirectory(string(name))
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	metadata := filepath.Base(m.library.MetadataFile(name))
	var files tree
	for _, found := range entries {
		if found.Name() == metadata || strings.HasPrefix(found.Name(), link.TemporaryPrefix) || strings.HasSuffix(found.Name(), instance.PreviousSuffix) {
			continue
		}
		inside, err := read(found.Name(), filepath.Join(directory, found.Name()))
		if err != nil {
			return nil, err
		}
		files = append(files, inside...)
	}
	return m.withUncollected(name, files)
}

// withUncollected prefers what the game saved in .minecraft since the activation.
func (m Manager) withUncollected(name instance.Name, files tree) (tree, error) {
	uncollected, err := m.links.Uncollected(name)
	if err != nil {
		return nil, err
	}
	for path, place := range uncollected {
		local := filepath.FromSlash(string(path))
		newer, err := read(local, place)
		if err != nil {
			return nil, err
		}
		files = files.replace(local, newer)
	}
	slices.SortFunc(files, func(first, second entry) int { return strings.Compare(first.path, second.path) })
	return files, nil
}
