package tui

import (
	"cmp"
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// related has what each addon of an instance needs. Reading it from the files takes longer
// than the list, so it arrives later.
type related struct {
	instance instance.Name
	addons   []addon.Installed
	needs    map[addon.File][]addon.File
}

func (r related) isAbout(opened openedInstance) bool {
	isSame := func(first, second addon.Installed) bool {
		return first.File == second.File && first.ChangedAt.Equal(second.ChangedAt)
	}
	return r.instance == opened.Name && slices.EqualFunc(r.addons, opened.addons, isSame)
}

// relation is a branch of the tree of an addon. A heading has no file.
type relation struct {
	depth   int
	heading string
	file    addon.File
}

// relationsOf has what an addon needs, and then what needs it. Each addon appears only once
// below what is needed, as near the top as possible.
func (p *workshopPage) relationsOf(selected addon.File) []relation {
	var relations []relation
	if needed := p.neededBy(selected); len(needed[selected]) > 0 {
		relations = append(relations, relation{heading: p.text.Workshop.Needs})
		relations = append(relations, branchesOf(needed, selected, 1)...)
	}
	if users := p.usersOf(selected); len(users) > 0 {
		relations = append(relations, relation{heading: p.text.Workshop.UsedBy(len(users))})
		for _, user := range users {
			relations = append(relations, relation{depth: 1, file: user})
		}
	}
	return relations
}

// neededBy goes from the addon to what is farther from it, so what it needs directly is
// never hidden below something else.
func (p *workshopPage) neededBy(selected addon.File) map[addon.File][]addon.File {
	reached, found := map[addon.File]bool{selected: true}, map[addon.File][]addon.File{}
	for next := []addon.File{selected}; len(next) > 0; next = next[1:] {
		for _, needed := range p.byName(p.related.needs[next[0]]) {
			if reached[needed] {
				continue
			}
			reached[needed] = true
			found[next[0]] = append(found[next[0]], needed)
			next = append(next, needed)
		}
	}
	return found
}

func branchesOf(needed map[addon.File][]addon.File, from addon.File, depth int) []relation {
	var branches []relation
	for _, file := range needed[from] {
		branches = append(branches, relation{depth: depth, file: file})
		branches = append(branches, branchesOf(needed, file, depth+1)...)
	}
	return branches
}

func (p *workshopPage) usersOf(selected addon.File) []addon.File {
	var users []addon.File
	for user, needed := range p.related.needs {
		if slices.Contains(needed, selected) {
			users = append(users, user)
		}
	}
	return p.byName(users)
}

func (p *workshopPage) byName(files []addon.File) []addon.File {
	return slices.SortedFunc(slices.Values(files), func(first, second addon.File) int {
		return cmp.Or(compareNames(p.addonIn(first).Name, p.addonIn(second).Name), compareNames(first.Name, second.Name))
	})
}

func (p *workshopPage) addonIn(file addon.File) addon.Installed {
	at := p.rowOf(file)
	if at < 0 {
		return addon.Installed{}
	}
	return p.opened.addons[at]
}

func (p *workshopPage) rowOf(file addon.File) int {
	return slices.IndexFunc(p.opened.addons, func(found addon.Installed) bool { return found.File == file })
}

func (p *workshopPage) receive(arrived related) {
	if p.related.instance == arrived.instance {
		p.related, p.rooted = arrived, addon.File{}
	}
}

// branches are the relations as they are drawn. The function chooses the first one again when the
// tree belongs to another addon.
func (p *workshopPage) branches(selected addon.Installed) (branches []branch, choose func(*list)) {
	for _, one := range p.relationsOf(selected.File) {
		found := p.addonIn(one.file)
		branches = append(branches, branch{
			depth: one.depth, heading: one.heading, name: found.Name, detail: found.ReleaseNumber, portrait: portraitOfAddon(found),
		})
	}
	return branches, func(l *list) {
		l.rootAt(branches, p.rooted == selected.File)
		p.rooted = selected.File
	}
}

// rootAt starts at the first branch, unless the tree is the same one.
func (l *list) rootAt(branches []branch, isSame bool) {
	if at := l.chosen(); isSame && at < len(branches) && branches[at].heading == "" {
		return
	}
	l.cursor = widget.Cursor{}
	l.cursor.MoveTo(1, len(branches))
}

// openRelation chooses the addon of a branch in the list.
func (p *workshopPage) openRelation(position int) response {
	selected, _ := p.selected()
	relations := p.relationsOf(selected.File)
	if position >= len(relations) || relations[position].heading != "" {
		return response{}
	}
	p.list(addonRow).choose(p.rowOf(relations[position].file))
	return response{focus: spot{addonRow, p.list(addonRow).chosen()}}
}
