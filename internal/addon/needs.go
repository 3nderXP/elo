package addon

import (
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// needs has what each addon requires, by what the providers and the files themselves say.
// Files that Elo does not manage are identified by their paths.
type needs struct {
	registered registry
	required   map[string][]string
}

func needsIn(registered registry, mods lineup.Lineup) needs {
	required := mods.Needs()
	for _, record := range registered.records {
		for _, key := range record.Dependencies {
			if _, managed := registered.find(key); managed {
				required[memberID(record)] = append(required[memberID(record)], string(key))
			}
		}
	}
	return needs{registered: registered, required: required}
}

// isWanted tells whether an addon is there for itself. A library that came with a modpack
// is there only for the others.
func (r Record) isWanted() bool {
	return r.Origin == Chosen || (r.Origin == FromModpack && !r.IsLibrary)
}

// orphans returns the addons that nothing needs: neither what the user wants, nor files
// added by hand, nor what stays for another reason.
func (n needs) orphans(external []Record, staying map[Key]bool) []Record {
	reached := map[string]bool{}
	for _, record := range external {
		n.reach(memberID(record), reached)
	}
	for _, record := range n.registered.records {
		if record.isWanted() || staying[record.Key] {
			n.reach(memberID(record), reached)
		}
	}
	return slices.DeleteFunc(slices.Clone(n.registered.records), func(record Record) bool { return reached[memberID(record)] })
}

func (n needs) reach(id string, reached map[string]bool) {
	if reached[id] {
		return
	}
	reached[id] = true
	for _, required := range n.required[id] {
		n.reach(required, reached)
	}
}

// Users tells what needs each managed addon. Files that Elo does not manage are identified by
// their paths, and the others by their keys.
func (m Manager) Users(name instance.Name) (map[Key][]string, error) {
	state, err := m.inspect(name)
	if err != nil {
		return nil, err
	}
	needed, users := needsIn(state.registered, state.mods), map[Key][]string{}
	for _, record := range state.registered.records {
		users[record.Key] = needed.usersOf(record)
	}
	return users, nil
}

// usersOf returns the identifiers of what requires an addon.
func (n needs) usersOf(record Record) []string {
	var users []string
	for id, required := range n.required {
		if id != memberID(record) && slices.Contains(required, memberID(record)) {
			users = append(users, id)
		}
	}
	slices.Sort(users)
	return users
}
