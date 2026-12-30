package tui

import (
	"cmp"
	"image"
	"slices"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	instanceTile = "instance"

	createButton  = "create"
	packButton    = "pack"
	captureButton = "capture"
	importButton  = "import"
	sortButton    = "sort"
)

// instancesPage is the library: the instances as tiles, what can be added to it above them, and the
// chosen one beside them.
type instancesPage struct {
	library
	instances   []listedInstance
	problem     string
	order       sorter[listedInstance]
	preferences func() settings.Preferences
}

func newInstancesPage(s *board, run operations, preferences func() settings.Preferences) *instancesPage {
	made := &instancesPage{library: library{board: s, run: run}, order: instanceSorter(s.text.Sorting), preferences: preferences}
	made.order.use(preferences().InstanceOrder)
	return made
}

func (p *instancesPage) show(data loaded) {
	chosen := cmp.Or(data.selected, p.selected().Name)
	p.data, p.instances, p.problem = data, p.order.sort(data.instances), ""
	if data.libraryProblem != nil {
		p.problem = explain.Error(data.libraryProblem, p.text)
	}
	p.list(instanceTile).total = len(p.instances)
	p.choose(chosen)
}

// selected is empty when there are no instances.
func (p *instancesPage) selected() listedInstance {
	if len(p.instances) == 0 {
		return listedInstance{}
	}
	return p.instances[max(0, min(p.list(instanceTile).chosen(), len(p.instances)-1))]
}

// choose follows an instance to its new place.
func (p *instancesPage) choose(name instance.Name) {
	at := slices.IndexFunc(p.instances, func(listed listedInstance) bool { return listed.Name == name })
	if at < 0 {
		return
	}
	p.list(instanceTile).choose(at)
	if p.focus.id == instanceTile {
		p.focus.index = at
	}
}

func (p *instancesPage) first() spot {
	if len(p.instances) == 0 {
		return spot{id: packButton}
	}
	return spot{instanceTile, p.list(instanceTile).chosen()}
}

func (p *instancesPage) keys() map[string]spot {
	if len(p.instances) == 0 {
		return map[string]spot{"n": {id: createButton}}
	}
	return map[string]spot{
		"n": {id: createButton}, "p": {id: playButton}, "a": {id: activateButton}, "o": {id: openButton}, "s": {id: sortButton}, "delete": {id: removeButton},
	}
}

func (p *instancesPage) choiceAt(at spot) (choice, bool) {
	if at.id != sortButton {
		return choice{}, false
	}
	return p.order.choice(p.reorder), true
}

// reorder starts at the top, where the user sees what comes first.
func (p *instancesPage) reorder() response {
	p.instances = p.order.sort(p.instances)
	p.list(instanceTile).choose(0)
	chosen := p.preferences()
	chosen.InstanceOrder = p.order.id()
	return prefer(chosen)
}

func (p *instancesPage) use(at spot) response {
	if at.id == instanceTile {
		return p.useInstance(p.selected(), openButton)
	}
	if answer, isStart := p.begin(at.id); isStart {
		return answer
	}
	return p.useInstance(p.selected(), at.id)
}

func (p *instancesPage) tip(at spot) tip {
	switch at.id {
	case captureButton:
		return tip{p.text.Replicas.FromMinecraft, p.text.Tips.FromMinecraft}
	case importButton:
		return tip{p.text.Interface.Import, p.text.Tips.Import}
	}
	return p.tipOfInstance(p.selected(), at)
}

func (p *instancesPage) draw(b brush, size image.Point) widget.Block {
	if len(p.instances) == 0 {
		return p.drawEmpty(b, size)
	}
	toolbar := p.drawTools(b, size.X)
	height := size.Y - sizeOf(toolbar).Y
	if size.X < narrow {
		return widget.Stack(toolbar, p.drawLibrary(b, image.Pt(size.X, height)))
	}
	side := sideWidth(size.X)
	return widget.Stack(toolbar, widget.Row(gutter,
		p.drawLibrary(b, image.Pt(size.X-side-gutter, height)),
		p.drawInstance(b, p.selected(), image.Pt(side, height),
			button{id: openButton, symbol: openSymbol, label: p.text.Interface.Open},
			p.activation(p.selected()),
			button{id: moreButton, symbol: moreSymbol, label: p.text.Pages.More},
		),
	))
}

// drawEmpty has the ways to have the first instance, or why the others are not here.
func (p *instancesPage) drawEmpty(b brush, size image.Point) widget.Block {
	if p.problem != "" {
		return b.wellOf(widget.Text(ink(b.Alert).Render(wrap(p.problem, inside(size).X, inside(size).Y))), size)
	}
	const widest = 80
	width := min(widest, size.X)
	content := p.drawStart(b, width, size.Y)
	return widget.Centered(size.X, content)
}

// drawTools has the ways to get an instance, and at the other side how they are sorted.
func (p *instancesPage) drawTools(b brush, width int) widget.Block {
	text, short := p.text.Interface, p.text.Pages
	sorting := p.order.button()
	if width < narrow {
		sorting.label, sorting.isTight = "", true
	}
	copying, shortCopying := button{id: captureButton, symbol: copySymbol, label: p.text.Replicas.FromMinecraft}, short.ShortCapture
	if p.data.waitsForMinecraft {
		copying, shortCopying = button{id: folderButton, symbol: folderSymbol, label: p.text.Folders.Choose}, ""
	}
	order := b.button(sorting)
	tools := b.toolbar(width-sizeOf(order).X-buttonGap, []button{
		{id: createButton, symbol: createSymbol, label: text.Create},
		{id: packButton, symbol: searchSymbol, label: text.FindModpack},
		copying,
		{id: importButton, symbol: fileSymbol, label: text.Import},
	}, []string{short.ShortCreate, short.ShortPack, shortCopying, short.ShortImport})
	return widget.Row(max(buttonGap, width-sizeOf(tools).X-sizeOf(order).X), tools, order)
}

const (
	tileHeight = iconSide/2 + 2 + edges
	leastTile  = 20
)

// drawLibrary has tiles with large icons, or rows where fewer than two rows of tiles would fit.
func (p *instancesPage) drawLibrary(b brush, size image.Point) widget.Block {
	space := inside(size)
	heading := b.titled(p.text.Interface.Library(len(p.instances)), p.order.label(), space.X)
	space.Y -= sizeOf(heading).Y
	if space.Y < 2*tileHeight || !p.icons.areShown() {
		icon := p.listIcon(space.Y)
		return b.wellOf(widget.Stack(heading, p.rows(b, instanceTile, space, len(p.instances), icon.Y, p.instanceRow(b, icon))), size)
	}
	columns := max(1, (space.X+gutter)/(leastTile+gutter))
	width := (space.X - gutter*(columns-1)) / columns
	l, fitting := p.list(instanceTile), space.Y/tileHeight
	first, end := l.show(len(p.instances), fitting, columns)
	var rows []widget.Block
	for row := first; row < end; row++ {
		var tiles []widget.Block
		for i := row * columns; i < min((row+1)*columns, len(p.instances)); i++ {
			tiles = append(tiles, p.tile(b, i, width))
		}
		rows = append(rows, widget.Row(gutter, tiles...))
	}
	return b.wellOf(widget.Stack(heading, p.scrolled(b, l, widget.Stack(rows...), space, fitting)), size)
}

func (p *instancesPage) tile(b brush, index, width int) widget.Block {
	shown, face, name := p.instances[index], b.card, ink(b.Text).Bold(true)
	label := string(shown.Name)
	if shown.Active {
		label = activateSymbol + " " + label
	}
	if index == p.list(instanceTile).chosen() {
		face, name = b.lifted, ink(b.Selection).Bold(true)
	}
	if b.has(instanceTile, index) {
		name, label = ink(b.Ink).Background(b.Selection).Bold(true), "▸ "+label+" ◂"
	}
	lines := widget.Stack(
		widget.Centered(width, p.large(portraitOf(shown.Instance), 1, face)),
		widget.Text(name.Render(centered(label, width))),
		widget.Text(centered(b.quiet(targetOf(shown.Instance)), width)),
	)
	return widget.Block{
		Text: b.edge("▄", width, face, b.well) + "\n" + widget.Paint(lines.Text, image.Pt(width, tileHeight-edges), b.Text, face) +
			"\n" + b.edge("▀", width, face, b.well),
		Targets: []widget.Target{{ID: instanceTile, Index: index, Area: image.Rect(0, 0, width, tileHeight)}},
	}
}

func (p *instancesPage) instanceRow(b brush, iconSize image.Point) rowDrawing {
	return func(index, width int, isChosen bool) []string {
		shown, face, name := p.instances[index], b.well, b.title
		if isChosen {
			face, name = b.lifted, b.subject
		}
		return beside(p.small(portraitOf(shown.Instance), iconSize, face), width, iconSize.Y,
			name(string(shown.Name)), b.quiet(targetOf(shown.Instance)), p.situation(b, shown))
	}
}
