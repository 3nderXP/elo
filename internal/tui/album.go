package tui

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"golang.org/x/image/draw"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	// pictureRow is a picture of the album.
	pictureRow = "picture"
	// pictureArrow goes to another picture, only with the mouse.
	pictureArrow = "picture-arrow"

	// slideLength is how fine the way between two pictures is.
	slideLength = 1000
)

// albums know which addons have pictures, and keep the ones that somebody saw.
type albums struct {
	board *board
	run   operations
	// isAnimated tells whether a picture comes from a side.
	isAnimated func() bool
	pictures   map[addon.Key][]addon.Picture
	// described are the addons whose provider told everything. A search has only the addresses.
	described map[addon.Key]bool
	arrived   map[string]image.Image
	asked     map[string]bool
}

func newAlbums(s *board, run operations, isAnimated func() bool) *albums {
	return &albums{
		board: s, run: run, isAnimated: isAnimated,
		pictures: map[addon.Key][]addon.Picture{}, described: map[addon.Key]bool{},
		arrived: map[string]image.Image{}, asked: map[string]bool{},
	}
}

// has is false for many addons, as libraries, and where a picture would not be recognized.
func (a *albums) has(key addon.Key) bool {
	canShow := a.board.profile >= colorprofile.ANSI256 || a.board.gallery.isOpen()
	return canShow && len(a.pictures[key]) > 0
}

// requestInstalled asks once for all the addons of an instance.
func (a *albums) requestInstalled(installed []addon.Installed) tea.Cmd {
	var keys []addon.Key
	for _, one := range installed {
		if one.Key != "" && !one.Key.IsLocal() && !a.described[one.Key] {
			keys = append(keys, one.Key)
		}
	}
	return a.request(keys)
}

func (a *albums) request(keys []addon.Key) tea.Cmd {
	if len(keys) == 0 {
		return nil
	}
	for _, key := range keys {
		a.described[key] = true
	}
	return a.run.findPictures(keys)
}

func (a *albums) receiveResults(results []addon.Result) {
	for _, result := range results {
		if !a.described[result.Key] {
			a.pictures[result.Key] = result.Pictures
		}
	}
}

func (a *albums) receive(answer picturesFound) {
	for _, key := range answer.asked {
		if found := answer.found[key]; len(found) > 0 {
			a.pictures[key] = found
		}
		// What did not answer can be asked for again.
		a.described[key] = len(answer.found[key]) > 0
	}
}

func (a *albums) keep(arrived pictureArrived) tea.Cmd {
	if arrived.address != "" {
		a.arrived[arrived.address] = arrived.picture
	}
	return arrived.next
}

func (a *albums) fetch(key addon.Key, addresses ...string) tea.Cmd {
	missing := slices.DeleteFunc(addresses, func(address string) bool { return address == "" || a.asked[address] })
	if len(missing) == 0 {
		return nil
	}
	for _, address := range missing {
		a.asked[address] = true
	}
	return a.run.fetchPictures(key, missing)
}

func (a *albums) open(key addon.Key, name string) response {
	opened := &albumWindow{albums: a, key: key, name: name}
	a.board.list(pictureRow).choose(0)
	var previews []string
	for _, one := range a.pictures[key] {
		previews = append(previews, one.Preview)
	}
	describe := a.request(slices.DeleteFunc([]addon.Key{key}, func(key addon.Key) bool { return a.described[key] }))
	return response{overlay: opened, effect: tea.Batch(describe, a.fetch(key, previews...), opened.fetchShown())}
}

// albumWindow shows the pictures of an addon as large as they can be, to see whether it is what somebody
// wants.
type albumWindow struct {
	*albums
	key  addon.Key
	name string
	// over is what the album covers, and comes back after it. It may be nil.
	over  overlay
	shown int
	// main is what can be done with the addon, or nil.
	main *button
	act  func(at spot) response
	// before is the picture that leaves while another one comes, from the side of the direction.
	before    int
	direction int
	slide     motion.Area
}

func (p *albumWindow) title() string { return p.name + " · " + p.board.text.Pages.Gallery }

func (p *albumWindow) first() spot { return spot{pictureRow, p.shown} }

func (p *albumWindow) leave() response {
	if p.over == nil {
		return response{}
	}
	return response{overlay: p.over, focus: spot{id: albumButton}}
}

func (p *albumWindow) use(at spot) response {
	switch {
	case at.id == pictureArrow:
		return response{overlay: p, effect: p.turn(map[int]int{0: -1, 1: 1}[at.index])}
	case at.id == pictureRow:
		return response{overlay: p, effect: p.turn(1)}
	}
	return p.act(at)
}

func (p *albumWindow) shots() []addon.Picture { return p.pictures[p.key] }

// turn starts again after the last one.
func (p *albumWindow) turn(pages int) tea.Cmd {
	total := len(p.shots())
	return p.show((p.shown+pages+total)%total, pages)
}

// focused follows a picture that was chosen among the small ones.
func (p *albumWindow) focused(at spot) tea.Cmd {
	if at.id != pictureRow || at.index == p.shown {
		return nil
	}
	return p.show(at.index, at.index-p.shown)
}

// show brings a picture from the side of the direction.
func (p *albumWindow) show(next, direction int) tea.Cmd {
	before := p.shown
	p.shown = next
	p.board.list(pictureRow).choose(next)
	if p.board.focus.id == pictureRow {
		p.board.focus.index = next
	}
	canSlide := p.isAnimated() && next != before && p.photograph(next) != nil && p.photograph(before) != nil
	if canSlide {
		p.before, p.direction = before, direction
		p.slide.JumpTo(image.Rectangle{})
		p.slide.LeaveTo(image.Rect(slideLength, 0, slideLength, 0))
	}
	return p.fetchShown()
}

// fetchShown also brings the ones beside it, so the next one is there when somebody wants it.
func (p *albumWindow) fetchShown() tea.Cmd {
	shots := p.shots()
	next, last := (p.shown+1)%len(shots), (p.shown+len(shots)-1)%len(shots)
	return p.fetch(p.key, slices.Compact([]string{shots[p.shown].Address, shots[next].Address, shots[last].Address})...)
}

// receive looks for the best picture again, because the provider only now told where it is.
func (p *albumWindow) receive(message tea.Msg) response {
	if _, isAnswer := message.(picturesFound); !isAnswer {
		return response{overlay: p}
	}
	p.shown = min(p.shown, len(p.shots())-1)
	return response{overlay: p, effect: p.fetchShown()}
}

func (p *albumWindow) isMoving() bool { return p.slide.IsMoving() }

func (p *albumWindow) step() (hasMoved bool) { return p.slide.Step() }

// photograph is the best one that arrived, or nil.
func (p *albumWindow) photograph(index int) image.Image {
	shown := p.shots()[index]
	if large := p.arrived[shown.Address]; large != nil {
		return large
	}
	return p.arrived[shown.Preview]
}

// draw gives everything that is left to the picture. The dialog is as wide as the picture needs, and
// leaves something of the page around it where there is space.
func (p *albumWindow) draw(b brush, size image.Point) widget.Block {
	const enoughRows = 26
	if !p.board.isCompact() || p.board.hasTallBars() {
		size = size.Sub(image.Pt(4, 2))
	}
	total := len(p.shots())
	p.board.list(pictureRow).show(total, total, total)
	if size.Y >= enoughRows {
		if drawn, isWhole := p.drawStageAbove(b, size, p.pictureCard); isWhole {
			return drawn
		}
	}
	drawn, _ := p.drawStageAbove(b, size, p.pictureInShort)
	return drawn
}

// belowPicture is what an album has below its picture. It is not whole where a part of it does not fit.
type belowPicture func(b brush, width int) (drawn widget.Block, isWhole bool)

func (p *albumWindow) drawStageAbove(b brush, space image.Point, below belowPicture) (drawn widget.Block, isWhole bool) {
	const arrowWidth = 7
	measured, _ := below(b, space.X)
	stage := p.fitted(image.Pt(space.X-2*arrowWidth, space.Y-sizeOf(measured).Y))
	words, isWhole := below(b, stage.X+2*arrowWidth)
	if !isWhole {
		return widget.Block{}, false
	}
	beside := func(symbol string, index int) widget.Block {
		return b.pictureArrow(symbol, index, len(p.shots()) > 1, image.Pt(arrowWidth, stage.Y))
	}
	return widget.Stack(widget.Row(0, beside("◂", 0), widget.Text(p.drawStage(b, stage)), beside("▸", 1)), words), true
}

// pictureArrow is in the middle of the side of a picture, or only its place where there is no other.
func (b brush) pictureArrow(symbol string, index int, hasOther bool, size image.Point) widget.Block {
	const margin = 1
	side := widget.Text("")
	if hasOther {
		arrow := b.button(button{id: pictureArrow, index: index, symbol: symbol, width: size.X - 2*margin, isTight: true})
		above := widget.Text(strings.TrimSuffix(strings.Repeat(" \n", max(1, (size.Y-buttonHeight)/2)), "\n"))
		side = widget.Stack(above, widget.Row(0, widget.Text(" "), arrow))
	}
	side.Text = widget.Paint(side.Text, size, b.Text, b.well)
	return side
}

// fitted is the largest space with the shape of a screen, which most of the pictures have.
func (p *albumWindow) fitted(space image.Point) image.Point {
	const wide, tall = 16, 9
	cell := p.cellShape()
	size := image.Pt(space.X, space.X*cell.X*tall/(wide*cell.Y))
	if size.Y > space.Y {
		size = image.Pt(space.Y*cell.Y*wide/(tall*cell.X), space.Y)
	}
	return image.Pt(max(1, size.X), max(1, size.Y))
}

func (p *albumWindow) cellShape() image.Point {
	if p.board.gallery.isOpen() {
		return p.board.gallery.cell
	}
	return image.Pt(1, 2)
}

// drawStage has two pictures beside each other while one takes the place of the other.
func (p *albumWindow) drawStage(b brush, size image.Point) string {
	for i := range p.shots() {
		if art := p.photograph(i); art != nil {
			p.board.gallery.store(nameOfShot(art), size)
		}
	}
	shown := p.drawShot(b, p.shown, size)
	if !p.slide.IsMoving() {
		return shown
	}
	leaving := p.drawShot(b, p.before, size)
	left, right, passed := leaving, shown, size.X*p.slide.Current().Min.X/slideLength
	if p.direction < 0 {
		left, right, passed = shown, leaving, size.X-passed
	}
	passed = max(0, min(passed, size.X))
	rows, others := strings.Split(left, "\n"), strings.Split(right, "\n")
	for i := range rows {
		// Every mark of the gallery is one character.
		rows[i] = string([]rune(rows[i])[passed:]) + string([]rune(others[i])[:passed])
	}
	return strings.Join(rows, "\n")
}

// drawShot says why there is nothing while the picture does not arrive.
func (p *albumWindow) drawShot(b brush, index int, size image.Point) string {
	art := p.photograph(index)
	if art == nil {
		return p.drawAbsent(b, index, size)
	}
	name, source := nameOfShot(art), func() image.Image { return framed(art, size, p.cellShape()) }
	if p.board.gallery.isOpen() {
		return p.board.gallery.hang(name, size, sketched(source))
	}
	return p.board.gallery.hangBlocks(name, size, source)
}

func nameOfShot(art image.Image) string { return fmt.Sprintf("picture %p", art) }

func (p *albumWindow) drawAbsent(b brush, index int, size image.Point) string {
	const enough = 20
	words := p.board.text.Pages.PictureComing
	if _, isAnswered := p.arrived[cmp.Or(p.shots()[index].Preview, p.shots()[index].Address)]; isAnswered {
		words = p.board.text.Pages.PictureMissing
	}
	if size.X < enough {
		words = "·"
	}
	above := strings.Repeat("\n", max(0, (size.Y-1)/2))
	return widget.Paint(above+centered(b.quiet(words), size.X), size, b.Muted, b.StoneDark)
}

// framed has the shape of its place, with a dark margin where the picture has another one.
func framed(art image.Image, cells, cell image.Point) image.Image {
	from, shape := art.Bounds().Size(), image.Pt(cells.X*cell.X, cells.Y*cell.Y)
	size := image.Pt(from.X, from.X*shape.Y/shape.X)
	if size.Y < from.Y {
		size = image.Pt(from.Y*shape.X/shape.Y, from.Y)
	}
	whole := image.NewRGBA(image.Rectangle{Max: image.Pt(max(1, size.X), max(1, size.Y))})
	draw.Draw(whole, whole.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	corner := size.Sub(from).Div(2)
	draw.Draw(whole, image.Rectangle{Min: corner, Max: corner.Add(from)}, art, art.Bounds().Min, draw.Over)
	return whole
}

func (p *albumWindow) titleOf(index int) string { return cmp.Or(p.shots()[index].Title, p.name) }

// pictureCard tells what the picture is, beside all of them, as the slots of an inventory.
func (p *albumWindow) pictureCard(b brush, width int) (drawn widget.Block, isWhole bool) {
	const least = 30
	film := p.film(b, width, least)
	size := image.Pt(width-sizeOf(film).X-gutter, sizeOf(film).Y)
	space := inside(size)
	count := b.quiet(p.board.text.Pages.PictureOf(p.shown+1, len(p.shots())))
	words := between(b.subject(p.titleOf(p.shown)), count, space.X) + "\n" + wrap(p.shots()[p.shown].Description, space.X, space.Y-1)
	drawn = widget.Row(gutter, b.wellOf(widget.Text(words), size), film)
	if p.main != nil {
		drawn = widget.Stack(drawn, b.row(width, *p.main))
	}
	return drawn, size.X >= least
}

// film has the pictures around the one that is shown, where not all of them fit.
func (p *albumWindow) film(b brush, width, words int) widget.Block {
	const roomy, sides = 120, 2
	thumb := image.Pt(10, 3)
	if width >= roomy {
		thumb = image.Pt(14, 4)
	}
	total := len(p.shots())
	fitting := max(1, min(total, (width-words-gutter)/(thumb.X+sides)))
	first := max(0, min(p.shown-fitting/2, total-fitting))
	var slots []widget.Block
	for i := first; i < first+fitting; i++ {
		frame := b.well
		switch {
		case b.has(pictureRow, i):
			frame = b.Selection
		case i == p.shown:
			frame = b.Text
		}
		side := widget.Text(widget.Paint("", image.Pt(1, thumb.Y), b.Text, frame))
		whole := image.Pt(thumb.X+sides, thumb.Y+edges)
		slot := widget.Stack(
			widget.Text(b.edge("▄", whole.X, frame, b.Panel)),
			widget.Row(0, side, widget.Text(p.drawShot(b, i, thumb)), side),
			widget.Text(b.edge("▀", whole.X, frame, b.Panel)),
		)
		slot.Targets = []widget.Target{{ID: pictureRow, Index: i, Area: image.Rectangle{Max: whole}}}
		slots = append(slots, slot)
	}
	return widget.Row(0, slots...)
}

// pictureInShort has a dot for each picture, for small terminals, or only counts where they are many.
func (p *albumWindow) pictureInShort(b brush, width int) (drawn widget.Block, isWhole bool) {
	const dotWidth = 3
	total := len(p.shots())
	count := widget.Text(b.quiet(p.board.text.Pages.PictureOf(p.shown+1, total)))
	count.Targets = []widget.Target{{ID: pictureRow, Index: p.shown, Area: image.Rect(0, 0, sizeOf(count).X, 1)}}
	if total*dotWidth <= width/2 {
		dots := make([]widget.Block, total)
		for i := range dots {
			dot := b.quiet("○")
			if i == p.shown {
				dot = b.subject("●")
			}
			dots[i] = widget.Block{Text: " " + dot + " ", Targets: []widget.Target{{ID: pictureRow, Index: i, Area: image.Rect(0, 0, dotWidth, 1)}}}
		}
		count = widget.Row(0, dots...)
	}
	space := max(1, width-sizeOf(count).X-1)
	return widget.Row(1, widget.Text(fit(b.subject(p.titleOf(p.shown)), space)), count), true
}
