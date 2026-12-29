// Package concept is a sketch of the next interface that can be used, to decide how it looks
// before it is made. It has sample content, changes no file, and is not part of the program.
package concept

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/tui/desktop"
	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/scene"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// Sections, in the order of the hotbar.
const (
	homeSection = iota
	instancesSection
	addonsSection
	settingsSection
	helpSection
)

const pageWindow = "page"

// Options are the parts of the design that are still to be decided.
type Options struct {
	// IsNew is who opens Elo for the first time.
	IsNew bool
}

type Concept struct {
	text     i18n.Messages
	language i18n.Language
	themes   theme.Catalog
	options  Options

	size      image.Point
	profile   colorprofile.Profile
	wind      int
	landscape *lipgloss.Canvas
	icons     icons
	slots     []slot

	// gallery has the pictures of the terminals that can show them.
	gallery   *gallery
	desktop   *desktop.Desktop
	dock      dock
	isTicking bool
	// drawn is the inside of the window, which stays the same while it only moves.
	drawn    widget.Block
	drawnFor image.Point
	isSteady bool

	section int
	isInOne bool // the page of one instance, inside of the instances
	// waiting is the page that was minimized.
	waiting page

	overlay overlay
	reveal  motion.Area
	menu    *menu // the one that is open, over everything else
	unfold  motion.Area
	album   album
	behind  spot // the focus from before the overlay
	focus   spot
	lists   map[string]*list
	layers  []widget.Placed
	// belowMenu are the layers without the menu, where its field is.
	belowMenu []widget.Placed
	mouse     image.Point
	bar       *widget.ScrollDrag

	lastClick click

	instances []instance
	active    string
	installed map[string][]sampleAddon
	query     string
	target    int // the instance that receives what is installed
	// rooted is the addon of the tree that has the cursor.
	rooted   string
	orders   map[string]int
	values   map[string]int
	form     form
	question question
	shown    tip

	fetching sampleAddon
	download int // frames
	orbs     orbs
	toast    string
	// news is for who is looking at another program.
	news string
}

type page struct {
	section int
	isInOne bool
}

func New(language i18n.Language, themes theme.Catalog, options Options) *Concept {
	c := &Concept{
		themes: themes, options: options, profile: colorprofile.TrueColor, gallery: newGallery(image.Point{}),
		lists: map[string]*list{}, icons: newIcons(), instances: sampleInstances(), installed: map[string][]sampleAddon{},
		orders: map[string]int{}, values: map[string]int{},
	}
	for _, one := range c.instances {
		c.installed[one.name] = slices.Clone(sampleAddons[:one.addons])
	}
	c.active = c.instances[0].name
	c.desktop = desktop.New(true, &desktop.Window{
		ID: pageWindow, Content: c.drawPage, Header: c.drawTabs, Footer: c.drawFooter, IsTall: c.hasTallBars,
		HasTip: func() bool { return c.tip() != tip{} },
	})
	c.desktop.Dock = func(string) image.Rectangle { return c.slotArea(c.waiting.section) }
	c.speak(language)
	c.focusHome()
	return c
}

// speak changes the language of everything at once.
func (c *Concept) speak(language i18n.Language) {
	c.language, c.text = language, i18n.MessagesIn(language)
	c.values[languageSetting] = slices.Index(i18n.Languages(), language)
	text := c.text
	c.slots = []slot{
		{"⌂", text.Concept.Home, house()},
		{"▦", text.Interface.Instances, iconOf(addon.Modpack)},
		{"◈", text.Interface.Addons, iconOf(addon.Mod)},
		{"⚙", text.Concept.Settings, gear()},
		{"?", text.Interface.Help, book()},
	}
	c.rename()
}

func (c *Concept) theme() int { return c.values[themeSetting] }

func (c *Concept) palette() theme.Palette { return c.themes[c.theme()].PaletteFor(c.profile) }

func (c *Concept) brush() brush { return newBrush(c.palette(), c.focused(), c.profile) }

type (
	frame  struct{ started time.Time }
	breeze struct{}
)

const breezePace = 600 * time.Millisecond

func blow() tea.Cmd { return tea.Tick(breezePace, func(time.Time) tea.Msg { return breeze{} }) }

func (c *Concept) Init() tea.Cmd { return tea.Batch(blow(), tea.RequestImageSupport) }

func (c *Concept) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	var watch tea.Cmd
	c.isSteady = c.keepsPage(message)
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		c.size = image.Pt(message.Width, message.Height)
		c.arrange()
	case tea.ColorProfileMsg:
		c.profile = message.Profile
		c.arrange()
	case tea.ImageSupportMsg:
		c.openGallery(message)
	case dwell:
		c.endDwell(message)
	case breeze:
		c.wind++
		c.drawLandscape()
		return c, blow()
	case frame:
		c.isTicking = false
		c.step(motion.StepsIn(time.Since(message.started)))
	case tea.KeyPressMsg:
		if command := c.press(message); command != nil {
			return c, command
		}
	case tea.MouseMotionMsg:
		c.hover(image.Pt(message.X, message.Y))
		if message.Button == tea.MouseNone {
			watch = c.watchDock(c.mouse)
		}
	case tea.MouseReleaseMsg:
		c.bar = nil
		c.desktop.Drop()
	case tea.MouseClickMsg:
		if command := c.click(image.Pt(message.X, message.Y)); command != nil {
			return c, command
		}
	case tea.MouseWheelMsg:
		c.turnWheel(message)
	}
	c.moveDock()
	return c, tea.Batch(c.animate(), c.tellNews(), watch)
}

// keepsPage tells whether a message changes nothing inside of the window. Drawing it again takes most
// of a frame.
func (c *Concept) keepsPage(message tea.Msg) bool {
	switch message.(type) {
	case frame:
		return true
	case breeze:
		return !c.showsLand()
	case tea.MouseMotionMsg:
		return c.bar == nil
	}
	return false
}

// openGallery is called again when the user changes the size of the font.
func (c *Concept) openGallery(support tea.ImageSupportMsg) {
	c.gallery = newGallery(image.Point{})
	if support.Protocol != tea.ImageProtocolHalfBlocks {
		c.gallery = newGallery(image.Pt(support.CellWidth, support.CellHeight))
	}
	c.arrange()
}

// tellNews calls who went to do something else during a download.
func (c *Concept) tellNews() tea.Cmd {
	if c.news == "" {
		return nil
	}
	told := tea.Notification{Title: "Elo", Body: c.news, OnlyWhenUnfocused: true}
	c.news = ""
	return tea.SendNotification(told)
}

func (c *Concept) isMoving() bool {
	return c.desktop.IsMoving() || c.reveal.IsMoving() || c.unfold.IsMoving() || c.album.slide.IsMoving() || c.dock.motion.IsMoving() || c.isFetching() || len(c.orbs) > 0
}

// animate asks for frames only while something moves.
func (c *Concept) animate() tea.Cmd {
	if c.isTicking || !c.isMoving() {
		return nil
	}
	c.isTicking = true
	started := time.Now()
	return tea.Tick(motion.Frame, func(time.Time) tea.Msg { return frame{started} })
}

func (c *Concept) step(frames int) {
	for range frames {
		c.desktop.Step()
		c.reveal.Step()
		c.unfold.Step()
		c.album.slide.Step()
		c.dock.motion.Step()
		c.orbs = c.orbs.step(c.size.Y)
		c.fetch()
	}
}

func (c *Concept) isFetching() bool { return c.fetching.name != "" }

const framesByPercent = 3

// fetch pretends to download, one percent for some frames.
func (c *Concept) fetch() {
	if !c.isFetching() {
		return
	}
	c.download++
	if c.percent() >= 100 {
		c.finishDownload()
	}
}

func (c *Concept) percent() int { return c.download / framesByPercent }

func (c *Concept) drawLandscape() {
	c.landscape = nil
	if c.profile >= colorprofile.ANSI256 {
		c.landscape = scene.Draw(c.themes[c.theme()].Scene, c.size, c.wind)
	}
}

func (c *Concept) arrange() {
	c.desktop.Resize(c.workspace())
	c.desktop.Place(pageWindow, c.windowArea())
	c.reveal.JumpTo(image.Rectangle{})
	c.unfold.JumpTo(image.Rectangle{})
	c.album.slide.JumpTo(image.Rectangle{})
	c.placeDock()
	c.drawLandscape()
	c.keepFocus()
}

func (c *Concept) hotbar() hotbar {
	bar := hotbar{chosen: homeSection, waiting: -1, style: c.hotbarStyle(), slots: c.slots, percent: c.percent(), isSunk: c.isSunk()}
	bar.icon, bar.drawIcon = c.slotIconSize(), c.slotIcon
	if !c.isHome() {
		bar.chosen = c.section
	}
	if c.waiting != (page{}) {
		bar.waiting = c.waiting.section
	}
	bar.isShort = bar.width() > c.size.X
	return bar
}

func (c *Concept) hotbarStyle() hotbarStyle {
	const enoughHeight, enoughWidth = 24, 68
	switch {
	case c.size.Y < enoughHeight || c.size.X < enoughWidth || c.profile < colorprofile.ANSI:
		return inALine
	case c.values[nameSetting] == isOff:
		return iconsOnly
	}
	return named
}

// slotArea is where the window of a section comes from and goes to.
func (c *Concept) slotArea(section int) image.Rectangle {
	bar := c.hotbar()
	bar.isSunk = false
	return bar.draw(c.brush()).Targets[section].Area.Add(c.raisedDock().Min)
}

// workspace is what the hotbar leaves for a window.
func (c *Concept) workspace() image.Point { return image.Pt(c.size.X, c.size.Y-strip) }

// homeSpace is what it leaves for the first screen, where it does not sink if there are rows for it.
func (c *Concept) homeSpace() image.Point {
	if c.hasRoomForDock() {
		return image.Pt(c.size.X, c.raisedDock().Min.Y)
	}
	return c.workspace()
}

// isCompact is a usual terminal on a small screen, such as one with 768 rows of pixels. What is
// only large leaves its place to the content.
func (c *Concept) isCompact() bool {
	const roomy = 48
	return c.size.Y < roomy
}

// hasTallBars gives a row to the title and to the tabs, where there are enough of them.
func (c *Concept) hasTallBars() bool {
	const enough = 32
	return c.size.Y >= enough
}

// windowArea is the same for every page, so nothing jumps from one to another.
func (c *Concept) windowArea() image.Rectangle {
	const cramped, widest, tall, margin = 100, 176, 40, 2
	space := c.workspace()
	if space.X < cramped {
		return image.Rectangle{Max: space}
	}
	width := min(widest, space.X-2*margin)
	left, top := (space.X-width)/2, 0
	if c.size.Y >= tall {
		top = 1
	}
	return image.Rect(left, top, left+width, space.Y-top)
}

func (c *Concept) isHome() bool { return c.desktop.Focused() == "" }

func (c *Concept) View() tea.View {
	text, pictures, writing := c.compose()
	view := tea.NewView(text)
	view.AltScreen, view.ReportFocus = true, true
	view.MouseMode = tea.MouseModeAllMotion
	view.WindowTitle = c.windowTitle()
	view.Images = pictures
	if writing != nil {
		view.Cursor = tea.NewCursor(writing.X, writing.Y)
		view.Cursor.Shape, view.Cursor.Color = tea.CursorBar, c.palette().Selection
	}
	if c.isFetching() {
		view.ProgressBar = tea.NewProgressBar(tea.ProgressBarDefault, c.percent())
	}
	return view
}

func (c *Concept) windowTitle() string {
	if c.isHome() {
		return "Elo"
	}
	return "Elo · " + c.pageTitle()
}

// smallest is the one of the program.
var smallest = image.Pt(48, 16)

func (c *Concept) draw() string {
	text, _, _ := c.compose()
	return text
}

// compose also returns the pictures, and where the user writes.
func (c *Concept) compose() (text string, pictures []tea.Image, writing *image.Point) {
	if c.isTooSmall() {
		return c.askForSpace(), nil, nil
	}
	c.gallery.tidy()
	background := c.arrangeLayers()
	screen := widget.Arrange(c.size, background, c.litAt(c.mouse), c.layers...)
	c.orbs.draw(screen, c.palette().Accent, c.palette().Selection)
	pictures, writing = c.gallery.take(screen)
	c.isSteady = false
	return screen.Render(), pictures, writing
}

func (c *Concept) isTooSmall() bool { return c.size.X < smallest.X || c.size.Y < smallest.Y }

func (c *Concept) askForSpace() string {
	text := c.text.Interface.TooSmall(smallest.X, smallest.Y, c.size.X, c.size.Y)
	return lipgloss.NewStyle().MaxWidth(c.size.X).MaxHeight(c.size.Y).Render(
		lipgloss.Place(c.size.X, c.size.Y, lipgloss.Center, lipgloss.Center, lipgloss.NewStyle().Width(c.size.X).Align(lipgloss.Center).Render(text)))
}

// arrangeLayers puts everything at its place, and returns what is behind.
func (c *Concept) arrangeLayers() (background *lipgloss.Canvas) {
	background, screen := c.landscape, []widget.Placed(nil)
	if c.isTooSmall() {
		c.layers, c.belowMenu = nil, nil
		return background
	}
	if c.isHome() || c.desktop.IsMoving() {
		land, card := c.drawHome()
		background, screen = land, append(screen, card)
	}
	screen = append(screen, c.desktop.Draw(c.palette(), c.overlay == noOverlay)...)
	screen = append(screen, c.drawHotbar()...)
	if c.toast != "" {
		screen = append(screen, c.drawToast())
	}
	if c.overlay != noOverlay {
		screen = append(screen, c.drawMovingOverlay())
	}
	c.belowMenu = screen
	if c.menu != nil {
		screen = append(screen, c.unfolded(c.drawMenu(screen)))
	}
	c.layers = screen
	return background
}

// drawPage is the inside of the window.
func (c *Concept) drawPage(palette theme.Palette, size image.Point, _ bool) widget.Block {
	if !c.isSteady || size != c.drawnFor {
		c.drawn, c.drawnFor = c.drawSection(newBrush(palette, c.focused(), c.profile), size), size
	}
	return c.drawn
}

func (c *Concept) drawSection(b brush, size image.Point) widget.Block {
	switch {
	case c.section == addonsSection:
		return c.drawSearch(b, size)
	case c.section == settingsSection:
		return c.drawSettings(b, size)
	case c.section == helpSection:
		return c.drawHelp(b, size)
	case c.isInOne:
		return c.drawWorkshop(b, size)
	}
	return c.drawInstances(b, size)
}

func (c *Concept) drawHotbar() []widget.Placed {
	bar, area, b := c.hotbar(), c.hotbarArea(), c.brush()
	layers := []widget.Placed{placeAt(bar.draw(b), area.Min)}
	if bar.style != iconsOnly || bar.isSunk || c.focus.id != slotTarget {
		return layers
	}
	// As in the game, the name appears above while the user goes through the slots.
	slot := bar.draw(b).Targets[c.focus.index].Area.Add(area.Min)
	name := widget.Text(ink(b.Text).Background(b.Ink).Bold(true).Render(" " + bar.slots[c.focus.index].label + " "))
	return append(layers, placeAt(name, image.Pt(slot.Min.X+(slot.Dx()-sizeOf(name).X)/2, area.Min.Y-1)))
}

// drawFooter has the keys that work now, and a download, which never stops the user.
func (c *Concept) drawFooter(width int) string {
	b, progress := c.brush(), ""
	if c.isFetching() {
		progress = "↓ " + c.fetching.name + " " + fmt.Sprintf("%d%%", c.percent())
	}
	hints, space := "", width-widget.WidthOf(progress)-1
	if c.overlay != noOverlay {
		space = 0
	}
	for _, hint := range c.hints() {
		next := strings.TrimPrefix(hints+" · "+hint, " · ")
		if widget.WidthOf(next) > space {
			break
		}
		hints = next
	}
	return between(hints, ink(b.Accent).Bold(true).Render(progress), width)
}

func (c *Concept) hints() []string {
	text := c.text.Concept.Hints
	first, last := []string{text.Move, text.Choose}, []string{text.Back}
	if c.menu != nil {
		return append(first, last...)
	}
	switch c.focus.id {
	case searchField:
		first = []string{text.Type}
	case instanceTile, targetField, providerField:
		first = []string{text.Move, text.Open}
	case optionRow:
		first = []string{text.Move, text.Open}
		if option, _ := c.optionAt(c.focus.index); option.isSwitch {
			first = []string{text.Move, text.Change}
		}
	}
	if c.isHome() {
		last = []string{text.Quit}
	}
	if c.section == instancesSection || (c.isHome() && !c.options.IsNew) {
		first = append(first, text.Play)
	}
	if slices.Contains([]string{instanceTile, addonRow, resultRow}, c.focus.id) {
		first = append(first, text.Sort)
	}
	if (c.tip() != tip{}) {
		first = append(first, text.Explain)
	}
	return append(first, last...)
}
