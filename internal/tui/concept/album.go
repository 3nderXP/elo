package concept

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"golang.org/x/image/draw"

	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/scene"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	pictureRow = "picture"
	// pictureArrow has the index 0 on the left and 1 on the right.
	pictureArrow = "picture-arrow"
)

// slideLength is how far a picture goes, in parts of its width.
const slideLength = 1000

// album has the pictures of the page of an addon, which tell faster than words if it is what somebody
// wants.
type album struct {
	of sampleAddon
	// over is what the album covers, and comes back after it.
	over overlay
	// before is the picture that leaves while another one comes, from the side of the step.
	before int
	step   int
	slide  motion.Area
	// photographs are used twice, large and small.
	photographs map[shot]image.Image
}

// hasPictures is false for many addons, as libraries, and where a picture would not be recognized.
func (c *Concept) hasPictures(shown sampleAddon) bool {
	canShow := c.profile >= colorprofile.ANSI256 || c.gallery.isOpen()
	return canShow && len(samplePictures[shown.name]) > 0
}

// withPictures adds the button of the album after the main one, or nothing.
func (c *Concept) withPictures(shown sampleAddon, buttons ...button) []button {
	if !c.hasPictures(shown) {
		return buttons
	}
	return slices.Insert(buttons, 1, button{id: albumButton, symbol: "▨", label: c.text.Concept.Gallery, isExtra: true})
}

// inFocus is the addon that the page is about.
func (c *Concept) inFocus() (shown sampleAddon, found bool) {
	switch {
	case c.section == addonsSection:
		return c.selectedResult()
	case c.section == instancesSection && c.isInOne:
		return c.selectedAddon()
	}
	return sampleAddon{}, false
}

func (c *Concept) openAlbum() {
	shown, found := c.inFocus()
	if !found || !c.hasPictures(shown) {
		return
	}
	c.album, c.lists[pictureRow] = album{of: shown, over: c.overlay, photographs: map[shot]image.Image{}}, &list{columns: 1}
	c.ask(albumOverlay, spot{id: pictureRow})
}

// turnPicture starts again after the last one.
func (c *Concept) turnPicture(step int) {
	total := len(samplePictures[c.album.of.name])
	c.showPicture((c.list(pictureRow).chosen()+step+total)%total, step)
}

// showPicture brings a picture from the side of the step.
func (c *Concept) showPicture(next, step int) {
	before := c.list(pictureRow).chosen()
	c.list(pictureRow).choose(next)
	c.focus = spot{pictureRow, next}
	if c.values[animationSetting] != isOn || next == before {
		return
	}
	c.album.before, c.album.step = before, step
	c.album.slide.JumpTo(image.Rectangle{})
	c.album.slide.LeaveTo(image.Rect(slideLength, 0, slideLength, 0))
}

// turnWith answers the arrows of the keyboard, where the pictures have no end.
func (c *Concept) turnWith(key string) (turned bool) {
	step := map[string]int{"left": -1, "right": 1}[key]
	if step == 0 || c.overlay != albumOverlay || c.focus.id != pictureRow {
		return false
	}
	c.turnPicture(step)
	return true
}

// albumSpace leaves something of the page around the album, where there is space for it.
func (c *Concept) albumSpace() image.Point {
	const margin = 2
	if c.isCompact() && !c.hasTallBars() {
		return image.Pt(c.dialogWidth(c.size.X), c.dialogHeight())
	}
	return image.Pt(c.dialogWidth(c.size.X-2*margin), c.dialogHeight()-margin)
}

// drawAlbum gives everything that is left to the picture. The dialog is as wide as the picture needs.
func (c *Concept) drawAlbum(b brush) widget.Block {
	const enoughRows = 26
	shots := samplePictures[c.album.of.name]
	c.list(pictureRow).show(len(shots), len(shots), len(shots))
	if c.albumSpace().Y >= enoughRows {
		if drawn, isWhole := c.drawStageAbove(b, shots, c.pictureCard); isWhole {
			return drawn
		}
	}
	drawn, _ := c.drawStageAbove(b, shots, c.pictureInShort)
	return drawn
}

// belowPicture is what an album has below its picture. It is not whole where a part of it does not fit.
type belowPicture func(b brush, shots []shot, width int) (drawn widget.Block, isWhole bool)

func (c *Concept) drawStageAbove(b brush, shots []shot, below belowPicture) (drawn widget.Block, isWhole bool) {
	const arrowWidth = 7
	space := c.albumSpace()
	measured, _ := below(b, shots, space.X)
	stage := c.fitted(image.Pt(space.X-2*arrowWidth, space.Y-sizeOf(measured).Y))
	words, isWhole := below(b, shots, stage.X+2*arrowWidth)
	if !isWhole {
		return widget.Block{}, false
	}
	beside := func(symbol string, index int) widget.Block {
		return b.pictureArrow(symbol, index, len(shots) > 1, image.Pt(arrowWidth, stage.Y))
	}
	return widget.Stack(widget.Row(0, beside("◂", 0), widget.Text(c.drawStage(shots, stage)), beside("▸", 1)), words), true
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
	side.Text = paint(side.Text, size, b.Text, b.well)
	return side
}

// fitted is the largest space with the shape of a screen, which most of the pictures have.
func (c *Concept) fitted(space image.Point) image.Point {
	const wide, tall = 16, 9
	cell := c.cellShape()
	size := image.Pt(space.X, space.X*cell.X*tall/(wide*cell.Y))
	if size.Y > space.Y {
		size = image.Pt(space.Y*cell.Y*wide/(tall*cell.X), space.Y)
	}
	return image.Pt(max(1, size.X), max(1, size.Y))
}

func (c *Concept) cellShape() image.Point {
	if c.gallery.isOpen() {
		return c.gallery.cell
	}
	return image.Pt(1, 2)
}

// drawStage has two pictures beside each other while one takes the place of the other.
func (c *Concept) drawStage(shots []shot, size image.Point) string {
	shown := c.drawShot(shots[c.list(pictureRow).chosen()], size)
	if !c.album.slide.IsMoving() {
		return shown
	}
	leaving := c.drawShot(shots[c.album.before], size)
	left, right, passed := leaving, shown, size.X*c.album.slide.Current().Min.X/slideLength
	if c.album.step < 0 {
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

func (c *Concept) drawShot(shown shot, size image.Point) string {
	name, source := shown.name(), func() image.Image { return c.photograph(shown) }
	if c.gallery.isOpen() {
		return c.gallery.hang(name, size, stretched(source))
	}
	return c.gallery.hangBlocks(name, size, source)
}

func stretched(source func() image.Image) painter {
	return func(box image.Point) image.Image {
		art, drawn := source(), image.NewRGBA(image.Rectangle{Max: box})
		draw.NearestNeighbor.Scale(drawn, drawn.Bounds(), art, art.Bounds(), draw.Src, nil)
		return drawn
	}
}

// pictureCard tells what the picture is, beside all of them, as the slots of an inventory.
func (c *Concept) pictureCard(b brush, shots []shot, width int) (drawn widget.Block, isWhole bool) {
	const least = 30
	film := c.film(b, shots, width)
	chosen, size := c.list(pictureRow).chosen(), image.Pt(width-sizeOf(film).X-gutter, sizeOf(film).Y)
	space := inside(size)
	count := b.quiet(c.text.Concept.PictureOf(chosen+1, len(shots)))
	words := between(b.subject(shots[chosen].title()), count, space.X) + "\n" + wrap(shots[chosen].about(), space.X, space.Y-1)
	drawn = widget.Row(gutter, b.wellOf(widget.Text(words), size), film)
	if install, canInstall := c.installAction(c.album.of); canInstall && c.section == addonsSection {
		drawn = widget.Stack(drawn, b.row(width, install))
	}
	return drawn, size.X >= least
}

func (c *Concept) film(b brush, shots []shot, width int) widget.Block {
	const roomy, sides = 120, 2
	thumb := image.Pt(10, 3)
	if width >= roomy {
		thumb = image.Pt(14, 4)
	}
	slots := make([]widget.Block, len(shots))
	for i, one := range shots {
		frame := b.well
		switch {
		case b.has(pictureRow, i):
			frame = b.Selection
		case i == c.list(pictureRow).chosen():
			frame = b.Text
		}
		side := widget.Text(paint("", image.Pt(1, thumb.Y), b.Text, frame))
		whole := image.Pt(thumb.X+sides, thumb.Y+edges)
		slots[i] = widget.Stack(
			widget.Text(b.edge("▄", whole.X, frame, b.Panel)),
			widget.Row(0, side, widget.Text(c.drawShot(one, thumb)), side),
			widget.Text(b.edge("▀", whole.X, frame, b.Panel)),
		)
		slots[i].Targets = []widget.Target{{ID: pictureRow, Index: i, Area: image.Rectangle{Max: whole}}}
	}
	return widget.Row(0, slots...)
}

// pictureInShort has a dot for each picture, for small terminals.
func (c *Concept) pictureInShort(b brush, shots []shot, width int) (drawn widget.Block, isWhole bool) {
	const dotWidth = 3
	chosen := c.list(pictureRow).chosen()
	dots := make([]widget.Block, len(shots))
	for i := range shots {
		dot := b.quiet("○")
		if i == chosen {
			dot = b.subject("●")
		}
		dots[i] = widget.Block{Text: " " + dot + " ", Targets: []widget.Target{{ID: pictureRow, Index: i, Area: image.Rect(0, 0, dotWidth, 1)}}}
	}
	space := max(1, width-dotWidth*len(shots)-1)
	return widget.Row(1, widget.Text(fit(b.subject(shots[chosen].title()), space)), widget.Row(0, dots...)), true
}

// shot is a picture of the sketch. It is a landscape of Elo, because the ones of the addons belong to
// their authors.
type shot struct {
	land string
	// size is in cells of the landscape. A smaller one looks nearer.
	size image.Point
	wind int
}

func (s shot) name() string { return fmt.Sprint("shot ", s.land, s.size, s.wind) }

var (
	near = image.Pt(64, 18)
	far  = image.Pt(128, 36)
	afar = image.Pt(192, 54)
)

// captions have the title and the description that an author would write, for each landscape.
var captions = map[string][2]string{
	"Overworld":       {"Morning in the valley", "Sheep, bees, and birches, with the mountains behind them."},
	"Nether":          {"Down in the heat", "Lava falls from the ceiling, and somebody floats over it."},
	"End":             {"The last island", "Pale ground below a sky without a sun."},
	"Cherry Grove":    {"The grove in bloom", "Pink trees, and petals in the wind."},
	"Lush Caves":      {"A garden below the ground", "Vines with fruits that shine, and a pond for who swims."},
	"Deep Dark":       {"Where the light ends", "Walk slowly, because the ground listens."},
	"Ocean Monument":  {"Under the sea", "Old walls that only the fish visit."},
	"Aether":          {"Islands in the sky", "Golden trees above the clouds."},
	"Twilight Forest": {"It is always dusk", "Fireflies, and mushrooms as tall as a house."},
	"Betweenlands":    {"The swamp", "Mist, roots, and water that nobody drinks."},
	"Undergarden":     {"Another garden", "Plants that never saw the day."},
}

func (s shot) title() string { return captions[s.land][0] }
func (s shot) about() string { return captions[s.land][1] }

// samplePictures leaves out some addons, because many of the real ones have no pictures.
var samplePictures = map[string][]shot{
	"Create Fabric":         {{"Overworld", far, 3}, {"Lush Caves", far, 1}, {"Twilight Forest", near, 5}, {"Nether", far, 2}, {"Aether", afar, 8}},
	"Xaero's Minimap":       {{"Overworld", afar, 1}, {"Cherry Grove", far, 4}, {"Deep Dark", far, 2}},
	"Jade":                  {{"Cherry Grove", near, 2}, {"Overworld", near, 6}},
	"Simple Voice Chat":     {{"Twilight Forest", far, 1}, {"End", far, 3}, {"Ocean Monument", far, 2}},
	"Sodium":                {{"Overworld", afar, 12}, {"Lush Caves", far, 7}, {"Aether", far, 4}},
	"Iris Shaders":          {{"Cherry Grove", afar, 3}, {"Deep Dark", afar, 3}},
	"Waystones":             {{"Overworld", near, 9}, {"Nether", far, 5}, {"End", afar, 1}},
	"Farmer's Delight":      {{"Overworld", near, 1}, {"Betweenlands", far, 2}},
	"Complementary Shaders": {{"Overworld", afar, 5}, {"Ocean Monument", afar, 4}, {"Cherry Grove", afar, 6}, {"Aether", afar, 2}, {"Nether", afar, 7}},
	"Faithful 32x":          {{"Overworld", near, 4}, {"Lush Caves", near, 2}},
	"Bliss Shader":          {{"Aether", afar, 9}, {"Overworld", afar, 15}, {"Betweenlands", afar, 1}},
	"Fresh Animations":      {{"Overworld", near, 7}, {"End", near, 2}},
	"Quiet Farms":           {{"Overworld", far, 5}, {"Cherry Grove", afar, 2}, {"Twilight Forest", far, 4}},
	"Rails and Engines":     {{"Overworld", afar, 7}, {"Deep Dark", far, 5}, {"Aether", far, 3}, {"Nether", near, 1}},
	"Smooth Start":          {{"Overworld", afar, 10}},
}

// photograph makes an image of a landscape. A cell is twice as tall as it is wide, and has two blocks on
// each side.
func (c *Concept) photograph(shown shot) image.Image {
	if taken := c.album.photographs[shown]; taken != nil {
		return taken
	}
	const across, tall = 2, 4
	land := scene.Draw(c.themes.Named(shown.land).Scene, shown.size, shown.wind)
	drawn := image.NewRGBA(image.Rect(0, 0, shown.size.X*across, shown.size.Y*tall))
	for i := range shown.size.X * shown.size.Y {
		at := image.Pt(i%shown.size.X, i/shown.size.X)
		cell := land.CellAt(at.X, at.Y)
		inks := [2]color.Color{cell.Style.Bg, cell.Style.Fg}
		lit := max(0, slices.Index(quadrants, []rune(cell.Content)[0]))
		for corner := range across * across {
			pixel := image.Pt(at.X*across+corner%across, at.Y*tall+corner/across*across)
			drawn.Set(pixel.X, pixel.Y, inks[lit>>corner&1])
			drawn.Set(pixel.X, pixel.Y+1, inks[lit>>corner&1])
		}
	}
	c.album.photographs[shown] = drawn
	return drawn
}

// quadrants has the block for each set of corners. The bits go from the top left to the bottom right.
var quadrants = []rune(" ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█")
