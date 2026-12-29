package concept

import (
	"image"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/widget"
)

func (c *Concept) kindName(kind addon.Type) string {
	text := c.text.Browser
	return map[addon.Type]string{addon.Mod: text.Mod, addon.ResourcePack: text.ResourcePack, addon.Shader: text.Shader, addon.Modpack: c.text.Concept.ShortPack}[kind]
}

// badge is what the user should notice about an installed addon, or empty.
func (c *Concept) badge(b brush, shown sampleAddon) string {
	switch {
	case shown.state == addon.Missing:
		return ink(b.Alert).Bold(true).Render("▲ " + c.text.Addons.Missing)
	case shown.state == addon.External:
		return b.quiet("◇ " + c.text.Addons.External)
	case shown.isPinned:
		return ink(b.Structure).Render("◆ " + c.text.Addons.Pinned)
	case shown.newer != "":
		return ink(b.Accent).Render("↻ " + c.text.Concept.NewVersion(shown.newer))
	}
	return ""
}

// origin tells why an addon is there, which matters before removing it.
func (c *Concept) origin(shown sampleAddon) string {
	text := c.text.Workshop
	switch {
	case shown.state == addon.External:
		return text.AddedByHand
	case shown.origin == addon.Needed && len(usersOf(shown.name, c.addons())) == 0:
		return text.NotNeeded
	case shown.origin == addon.Needed:
		return text.CameWithAnother
	}
	return text.ChosenByYou
}

// subject is an addon with all that its column shows, installed or found in a search.
type subject struct {
	addon sampleAddon
	// lines are beside the icon, below the name.
	lines []string
	about string
	// relations is the title of the tree, with the branches or why there are none.
	relations string
	branches  []relation
	alone     string
	actions   widget.Block
}

// drawAddon has the details of the chosen addon, in the same order as the column of the instance.
func (c *Concept) drawAddon(b brush, size image.Point) widget.Block {
	shown, found := c.selectedAddon()
	if !found {
		return b.wellOf(widget.Text(b.heading(c.text.Workshop.Selected)), size)
	}
	space := inside(size)
	return b.wellOf(c.drawSubject(b, c.installedSubject(b, shown, space), space), size)
}

func (c *Concept) installedSubject(b brush, shown sampleAddon, space image.Point) subject {
	state := c.badge(b, shown)
	if state == "" {
		state = b.quiet("✓ " + c.text.Addons.Managed)
	}
	about := strings.TrimSpace(shown.about + "\n" + b.quiet(c.origin(shown)))
	return subject{
		addon: shown, about: about, relations: c.text.Workshop.Relations, branches: c.relationsOf(shown), alone: c.text.Concept.NeedsNothing,
		lines: []string{
			b.quiet(shown.version + " · " + c.kindName(shown.kind)), state, b.quiet(c.text.Replicas.Size(int64(shown.kilobytes) * 1024)),
		},
		actions: c.addonActions(b, shown, space),
	}
}

// hasRowsFor tells whether the actions of an addon can have more than one line.
func hasRowsFor(height int) bool {
	const enough = 16
	return height >= enough
}

func (c *Concept) addonActions(b brush, shown sampleAddon, space image.Point) widget.Block {
	text := c.text.Workshop
	pin := button{id: pinButton, symbol: "◆", label: text.Pin}
	switch {
	case shown.state == addon.Missing:
		pin = button{id: restoreButton, symbol: "↓", label: text.DownloadAgain}
	case shown.state == addon.External:
		pin = button{id: adoptButton, symbol: "✓", label: text.Adopt}
	case shown.isPinned:
		pin.label = text.Unpin
	}
	remove := button{id: removeButton, symbol: "✕", label: c.text.Interface.Remove, weight: danger}
	if shown.newer == "" || shown.isPinned {
		return c.rowWithPictures(b, shown, space, pin, remove)
	}
	update := button{id: updateButton, symbol: "↻", label: c.text.Concept.UpdateTo(shown.newer), takesSpare: true}
	if !hasRowsFor(space.Y) {
		update.label = text.Update
		return b.row(space.X, c.withPictures(shown, update, pin, remove)...)
	}
	return widget.Stack(b.row(space.X, update), c.rowWithPictures(b, shown, space, pin, remove))
}

// rowWithPictures gives the album a row of its own where the names would not fit in one.
func (c *Concept) rowWithPictures(b brush, shown sampleAddon, space image.Point, buttons ...button) widget.Block {
	all := c.withPictures(shown, buttons...)
	if len(all) == len(buttons) || hasAllNames(all, space.X) || !hasRowsFor(space.Y) {
		return b.row(space.X, all...)
	}
	return widget.Stack(b.row(space.X, all[1]), b.row(space.X, buttons...))
}

// relationsOf has what an addon needs, and then what needs it, as the tree of the program.
func (c *Concept) relationsOf(shown sampleAddon) []relation {
	var branches []relation
	if needed := needsOf(shown, 1, map[string]bool{shown.name: true}); len(needed) > 0 {
		branches = append(append(branches, relation{heading: c.text.Workshop.Needs}), needed...)
	}
	users := usersOf(shown.name, c.addons())
	if len(users) > 0 {
		branches = append(branches, relation{heading: c.text.Workshop.UsedBy(len(users))})
	}
	for _, user := range users {
		branches = append(branches, relation{depth: 1, name: user})
	}
	return branches
}

// drawSubject has a card for who the addon is and another for its relations, with the actions at
// the bottom. The first card gives up its large icon and then its text before the tree goes away.
func (c *Concept) drawSubject(b brush, shown subject, space image.Point) widget.Block {
	const mostBranches = 4
	free := space.Y - sizeOf(shown.actions).Y
	least := edges + rowIcon.Y
	reserved := min(edges+1+max(1, min(len(shown.branches), mostBranches)), free-least)
	if reserved <= edges {
		reserved = 0
	}
	var variants []func() widget.Block
	if !c.isCompact() {
		variants = append(variants, func() widget.Block { return c.subjectAbove(b, shown, space.X, 5) })
	}
	for lines := 5; lines >= 0; lines-- {
		variants = append(variants, func() widget.Block { return c.subjectBeside(b, shown, space.X, lines) })
	}
	variants = append(variants, func() widget.Block { return c.subjectInShort(b, shown, space.X) })
	card := largest(free-reserved, variants...)
	if left := free - sizeOf(card).Y; left >= edges {
		card = widget.Stack(card, c.drawRelations(b, shown, image.Pt(space.X, left)))
	}
	return apart(card, shown.actions, space.Y)
}

func (c *Concept) subjectAbove(b brush, shown subject, width, lines int) widget.Block {
	space := width - 2*padding
	blocks := []widget.Block{
		widget.Centered(space, c.icon(shown.addon.name, 2, b.card, shown.addon.icon)),
		widget.Text(""), widget.Text(centered(b.subject(shown.addon.name), space)),
	}
	for _, line := range shown.lines {
		blocks = append(blocks, widget.Text(centered(line, space)))
	}
	blocks = append(blocks, widget.Text(""), widget.Text(wrap(shown.about, space, lines)))
	return b.cardOf(widget.Stack(blocks...), width)
}

func (c *Concept) subjectBeside(b brush, shown subject, width, lines int) widget.Block {
	space := width - 2*padding
	icon := c.icon(shown.addon.name, 1, b.card, shown.addon.icon)
	beside := space - sizeOf(icon).X - gutter
	words := []string{fit(b.subject(shown.addon.name), beside)}
	for _, line := range shown.lines {
		words = append(words, fit(line, beside))
	}
	content := widget.Row(gutter, icon, widget.Text(strings.Join(words, "\n")))
	if lines > 0 {
		content = widget.Stack(content, widget.Text(""), widget.Text(wrap(shown.about, space, lines)))
	}
	return b.cardOf(content, width)
}

// subjectInShort leaves space for the relations, which are more useful than a larger icon.
func (c *Concept) subjectInShort(b brush, shown subject, width int) widget.Block {
	icon := c.smallIcon(shown.addon.name, rowIcon, b.card, shown.addon.icon)
	beside := width - 2*padding - sizeOf(icon).X - gutter
	lines := []string{fit(b.subject(shown.addon.name), beside), fit(shown.lines[0], beside), fit(shown.lines[1], beside)}
	return b.cardOf(widget.Row(gutter, icon, widget.Text(strings.Join(lines, "\n"))), width)
}

// drawRelations shows icons in the tree where every branch fits with them, and leaves out the card
// and then the title where there are few rows.
func (c *Concept) drawRelations(b brush, shown subject, size image.Point) widget.Block {
	const fewest = 3
	card, space := b.cardOf, inside(size)
	if space.Y < fewest-1 {
		card, space = func(content widget.Block, _ int) widget.Block { return content }, size
	}
	title := widget.Text(b.heading(shown.relations))
	if len(shown.branches) == 0 {
		return card(widget.Stack(title, widget.Text(b.quiet(fit(shown.alone, space.X)))), size.X)
	}
	icon := rowIcon
	if c.gallery.isOpen() {
		icon = tightIcon
	}
	tree := c.treeOf(b, shown, icon)
	height, tall := tree.Height(), *tree
	tall.Picture = icon
	if c.hasIcons() && tall.Height() < space.Y {
		tree.Picture, height = icon, tall.Height()
	}
	isFocused, hasOwnTitles := b.focus.id == relationRow, shown.branches[0].heading != ""
	if hasOwnTitles && height >= space.Y {
		return card(tree.Draw(b.Palette, space, isFocused), size.X)
	}
	return card(widget.Stack(title, tree.Draw(b.Palette, image.Pt(space.X, min(height, space.Y-1)), isFocused)), size.X)
}

// treeOf starts at the first addon when another one is chosen.
func (c *Concept) treeOf(b brush, shown subject, icon image.Point) *widget.Tree {
	l := c.list(relationRow)
	l.tree = &widget.Tree{ID: relationRow, Cursor: &l.cursor}
	l.total, l.columns = len(shown.branches), 1
	for _, branch := range shown.branches {
		one := addonNamed(branch.name)
		drawn := widget.Branch{
			Depth: branch.depth, Title: branch.name, Detail: one.version,
			Picture: func() string { return c.smallIcon(one.name, icon, b.card, one.icon).Text },
		}
		if branch.heading != "" {
			drawn = widget.Branch{Depth: branch.depth, Title: branch.heading, IsHeading: true}
		}
		l.tree.Branches = append(l.tree.Branches, drawn)
	}
	at := l.chosen()
	if c.rooted != shown.addon.name || at >= len(shown.branches) || shown.branches[at].heading != "" {
		c.rooted = shown.addon.name
		l.cursor = widget.Cursor{}
		l.cursor.MoveTo(slices.IndexFunc(shown.branches, func(branch relation) bool { return branch.heading == "" }), len(shown.branches))
	}
	return l.tree
}
