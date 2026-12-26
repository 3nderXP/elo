package tui

import (
	"cmp"
	"image"
	"slices"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	relationTree = "relations"

	// fewestBranches must be visible, or the relations are told in words.
	fewestBranches = 3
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
func (p *instancePanel) relationsOf(selected addon.File) []relation {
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
func (p *instancePanel) neededBy(selected addon.File) map[addon.File][]addon.File {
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

func (p *instancePanel) usersOf(selected addon.File) []addon.File {
	var users []addon.File
	for user, needed := range p.related.needs {
		if slices.Contains(needed, selected) {
			users = append(users, user)
		}
	}
	return p.byName(users)
}

func (p *instancePanel) byName(files []addon.File) []addon.File {
	return slices.SortedFunc(slices.Values(files), func(first, second addon.File) int {
		return cmp.Or(compareNames(p.addonIn(first).Name, p.addonIn(second).Name), compareNames(first.Name, second.Name))
	})
}

func (p *instancePanel) addonIn(file addon.File) addon.Installed {
	at := p.rowOf(file)
	if at < 0 {
		return addon.Installed{}
	}
	return p.opened.addons[at]
}

func (p *instancePanel) rowOf(file addon.File) int {
	return slices.IndexFunc(p.opened.addons, func(found addon.Installed) bool { return found.File == file })
}

func (p *instancePanel) receive(arrived related) {
	if p.related.instance != arrived.instance {
		return
	}
	p.related, p.rooted = arrived, addon.File{}
	p.moveAddons(0)
}

// tree draws the relations of the selected addon, with pictures where some of them fit.
func (p *instancePanel) tree(palette theme.Palette, relations []relation, height int) widget.Tree {
	tree := widget.Tree{ID: relationTree, Cursor: &p.branch}
	picture := iconSizes[len(iconSizes)-1]
	if p.icons.areShown() && height > fewestBranches*picture.Y {
		tree.Picture = picture
	}
	for _, one := range relations {
		if one.heading != "" {
			tree.Branches = append(tree.Branches, widget.Branch{Title: one.heading, IsHeading: true})
			continue
		}
		found := p.addonIn(one.file)
		tree.Branches = append(tree.Branches, widget.Branch{
			Depth: one.depth, Title: found.Name, Detail: found.ReleaseNumber,
			Picture: p.icons.picture(palette, portrait{key: found.Key, kind: found.File.Type}, picture),
		})
	}
	return tree
}

// describeWithTree puts the tree right below the icon, where its branches start.
func (p *instancePanel) describeWithTree(palette theme.Palette, selected addon.Installed, space image.Point, focused bool) (block widget.Block, fits bool) {
	relations := p.relationsOf(selected.File)
	const side, highest, enough = 2, 6, 16
	tallest := highest
	if space.Y < enough {
		tallest = tallIcon
	}
	icon, _ := p.icons.largest(image.Pt(space.X/3, tallest))
	root := p.describeInWords(palette, selected, space.X, p.origin(selected))
	if icon.X > 0 {
		words := p.describeInWords(palette, selected, space.X-icon.X-side, p.origin(selected))
		root = widget.Row(side, p.icons.draw(palette, portrait{key: selected.Key, kind: selected.File.Type}, icon), words)
	}
	height := space.Y - lipgloss.Height(root.Text)
	if len(relations) == 0 || height < fewestBranches {
		return widget.Block{}, false
	}
	return widget.Stack(root, p.tree(palette, relations, height).Draw(palette, image.Pt(space.X, height), focused)), true
}

func (p *instancePanel) pressOnTree(key string) response {
	selected, _ := p.selected()
	relations := p.relationsOf(selected.File)
	if rows, vertical := rowsOf(key); vertical {
		p.tree(theme.Palette{}, relations, 0).Step(rows)
		return response{}
	}
	switch key {
	case "left":
		p.area = addonsArea
	case "enter":
		p.openRelation(relations, p.branch.Position())
	}
	return response{}
}

// openRelation shows another addon of the same list.
func (p *instancePanel) openRelation(relations []relation, position int) {
	if position < len(relations) && relations[position].heading == "" {
		p.area = addonsArea
		p.selectAddon(p.rowOf(relations[position].file))
	}
}
