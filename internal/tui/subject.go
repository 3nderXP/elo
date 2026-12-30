package tui

import (
	"image"
	"strings"

	"github.com/3nderXP/elo/internal/tui/widget"
)

// subject is an addon with all that its column shows, installed or found in a search.
type subject struct {
	portrait portrait
	name     string
	// lines are beside the icon, below the name.
	lines []string
	about string
	// note is quiet, below the text. It may be empty.
	note string
	// relations is the title of the tree, with the branches or why there are none.
	relations string
	branches  []branch
	alone     string
	// chooseBranch starts at the first branch when the tree belongs to another addon.
	chooseBranch func(*list)
	actions      widget.Block
}

// branch is an addon of a tree, or a title in it.
type branch struct {
	depth    int
	heading  string
	name     string
	detail   string
	portrait portrait
}

// drawSubject has a card for who the addon is and another for its relations, with the actions at
// the bottom. The first card gives up its large icon and then its text before the tree goes away.
func (s *board) drawSubject(b brush, shown subject, space image.Point) widget.Block {
	const mostBranches, mostLines = 4, 5
	free := space.Y - heightOf(shown.actions)
	least := edges + rowIcon.Y
	reserved := min(edges+1+max(1, min(len(shown.branches), mostBranches)), free-least)
	if reserved <= edges || shown.relations == "" {
		reserved = 0
	}
	var variants []func() widget.Block
	if !s.isCompact() && s.icons.areShown() {
		variants = append(variants, func() widget.Block { return s.subjectAbove(b, shown, space.X, mostLines) })
	}
	for lines := mostLines; lines >= 0; lines-- {
		variants = append(variants, func() widget.Block { return s.subjectBeside(b, shown, space.X, lines) })
	}
	variants = append(variants, func() widget.Block { return s.subjectInShort(b, shown, space.X) })
	card := largest(free-reserved, variants...)
	if left := free - sizeOf(card).Y; left >= edges && shown.relations != "" {
		card = widget.Stack(card, s.drawRelations(b, shown, image.Pt(space.X, left)))
	}
	if shown.actions.Text == "" {
		return card
	}
	return apart(card, shown.actions, space.Y)
}

func (s *board) subjectAbove(b brush, shown subject, width, lines int) widget.Block {
	space := width - 2*padding
	blocks := []widget.Block{
		widget.Centered(space, s.large(shown.portrait, 2, b.card)),
		widget.Text(""), widget.Text(centered(b.subject(shown.name), space)),
	}
	for _, line := range shown.lines {
		blocks = append(blocks, widget.Text(centered(line, space)))
	}
	blocks = append(blocks, widget.Text(""), b.told(shown, space, lines))
	return b.cardOf(widget.Stack(blocks...), width)
}

func (s *board) subjectBeside(b brush, shown subject, width, lines int) widget.Block {
	content := s.withWords(b, shown, s.large(shown.portrait, 1, b.card), width, shown.lines)
	if lines > 0 {
		content = widget.Stack(content, widget.Text(""), b.told(shown, width-2*padding, lines))
	}
	return b.cardOf(content, width)
}

// told has the text and then the note, each one with its color on every line.
func (b brush) told(shown subject, width, lines int) widget.Block {
	about := wrap(shown.about, width, lines)
	left := lines - heightOf(widget.Text(about))
	if shown.note == "" || left < 1 {
		return widget.Text(about)
	}
	return widget.Text(about + "\n" + b.quiet(wrap(shown.note, width, left)))
}

// subjectInShort leaves space for the relations, which are more useful than a larger icon.
func (s *board) subjectInShort(b brush, shown subject, width int) widget.Block {
	lines := shown.lines[:min(len(shown.lines), rowIcon.Y-1)]
	return b.cardOf(s.withWords(b, shown, s.small(shown.portrait, rowIcon, b.card), width, lines), width)
}

func (s *board) withWords(b brush, shown subject, icon widget.Block, width int, lines []string) widget.Block {
	space := width - 2*padding
	if icon.Text != "" {
		space -= sizeOf(icon).X + gutter
	}
	words := []string{fit(b.subject(shown.name), space)}
	for _, line := range lines {
		words = append(words, fit(line, space))
	}
	return withIcon(icon, gutter, widget.Text(strings.Join(words, "\n")))
}

// drawRelations shows icons in the tree where every branch fits with them, and leaves out the card
// and then the title where there are few rows.
func (s *board) drawRelations(b brush, shown subject, size image.Point) widget.Block {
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
	if s.gallery.isOpen() {
		icon = tightIcon
	}
	tree := s.treeOf(b, shown, icon)
	height, tall := tree.Height(), *tree
	tall.Picture = icon
	if s.icons.areShown() && tall.Height() < space.Y {
		tree.Picture, height = icon, tall.Height()
	}
	isFocused, hasOwnTitles := b.focus.id == relationRow, shown.branches[0].heading != ""
	if hasOwnTitles && height >= space.Y {
		return card(tree.Draw(b.Palette, space, isFocused), size.X)
	}
	return card(widget.Stack(title, tree.Draw(b.Palette, image.Pt(space.X, min(height, space.Y-1)), isFocused)), size.X)
}

func (s *board) treeOf(b brush, shown subject, icon image.Point) *widget.Tree {
	l := s.list(relationRow)
	l.tree = &widget.Tree{ID: relationRow, Cursor: &l.cursor}
	l.total, l.columns = len(shown.branches), 1
	for _, one := range shown.branches {
		drawn := widget.Branch{Depth: one.depth, Title: one.heading, IsHeading: true}
		if one.heading == "" {
			drawn = widget.Branch{
				Depth: one.depth, Title: one.name, Detail: one.detail,
				Picture: func() string { return s.small(one.portrait, icon, b.card).Text },
			}
		}
		l.tree.Branches = append(l.tree.Branches, drawn)
	}
	shown.chooseBranch(l)
	return l.tree
}

// withAlbum adds the button of the pictures. It has a row of its own where the names would not fit.
func (b brush) withAlbum(hasPictures bool, space image.Point, buttons ...button) widget.Block {
	const enoughForRows = 16
	if len(buttons) == 0 && !hasPictures {
		return widget.Text("")
	}
	if !hasPictures {
		return b.row(space.X, buttons...)
	}
	album := button{id: albumButton, symbol: albumSymbol, label: b.board.text.Pages.Gallery, isExtra: true}
	if len(buttons) == 0 {
		return b.row(space.X, album)
	}
	all := append([]button{buttons[0], album}, buttons[1:]...)
	if hasAllNames(all, space.X) || space.Y < enoughForRows {
		return b.row(space.X, all...)
	}
	return widget.Stack(b.row(space.X, album), b.row(space.X, buttons...))
}

// addonActions has two rows where the names would not fit in one, because a symbol alone does not
// tell turning off from removing.
func (b brush) addonActions(hasPictures bool, space image.Point, buttons ...button) widget.Block {
	const mostTogether, enoughForRows = 2, 14
	if len(buttons) <= mostTogether || hasAllNames(buttons, space.X) || space.Y < enoughForRows {
		return b.withAlbum(hasPictures, space, buttons...)
	}
	return widget.Stack(b.withAlbum(hasPictures, image.Pt(space.X, 0), buttons[0]), b.row(space.X, buttons[1:]...))
}

// aloneWindow has the column of an addon, where there is no space for it.
type aloneWindow struct {
	heading string
	start   spot
	subject func(b brush, size image.Point) subject
	act     func(at spot) response
}

func (w *aloneWindow) title() string { return w.heading }

func (w *aloneWindow) first() spot { return w.start }

func (w *aloneWindow) leave() response { return response{} }

// use comes back here after an album.
func (w *aloneWindow) use(at spot) response {
	answer := w.act(at)
	if opened, isAlbum := answer.overlay.(*albumWindow); isAlbum {
		opened.over = w
	}
	return answer
}

func (w *aloneWindow) draw(b brush, size image.Point) widget.Block {
	const widest, highest = 56, 22
	space := image.Pt(min(widest, size.X), min(highest, size.Y))
	return b.wellOf(b.board.drawSubject(b, w.subject(b, inside(space)), inside(space)), space)
}
