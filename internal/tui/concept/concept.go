// Package concept is a sketch of the next interface that can be used, to decide how it looks
// before it is made. It has sample content, changes no file, and is not part of the program.
package concept

import (
	"image"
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

type overlay int

const (
	noOverlay overlay = iota
	moreOverlay
	playOverlay
)

// Options are the parts of the design that are still to be decided.
type Options struct {
	// KeepsHotbar shows it also in the first screen, which then has no menu.
	KeepsHotbar bool
	// OnlyIcons is the hotbar of the game, without names.
	OnlyIcons bool
	// IsNew is who opens Elo for the first time.
	IsNew bool
}

type Concept struct {
	text    i18n.Messages
	themes  theme.Catalog
	theme   int
	options Options
	hasKeys bool

	size      image.Point
	profile   colorprofile.Profile
	wind      int
	landscape *lipgloss.Canvas
	icons     icons
	slots     []slot

	desktop   *desktop.Desktop
	dock      motion.Area // the menu on its way to the hotbar, or back
	isDocked  bool
	isTicking bool

	section int
	isInOne bool // the page of one instance, inside of the instances
	overlay overlay
	focus   spot
	behind  spot // the focus from before the overlay
	chosen  map[string]int
	lists   map[string]list
	layers  []widget.Placed
	mouse   image.Point

	download   int // percent
	isFetching bool
	hasToast   bool
}

// list is what a drawing learned about rows that may not be visible.
type list struct{ total, columns, first int }

func New(text i18n.Messages, themes theme.Catalog, options Options) *Concept {
	c := &Concept{
		text: text, themes: themes, options: options, hasKeys: true,
		profile: colorprofile.TrueColor,
		chosen:  map[string]int{}, lists: map[string]list{},
		icons: newIcons(),
		slots: []slot{
			{"⌂", text.Concept.Home, house},
			{"▦", text.Interface.Instances, iconOf(addon.Modpack)},
			{"◈", text.Interface.Addons, iconOf(addon.Mod)},
			{"⚙", text.Interface.Settings, gear},
			{"?", text.Interface.Help, book},
		},
	}
	c.desktop = desktop.New(true, &desktop.Window{ID: pageWindow, Content: c.drawPage})
	c.focusHome()
	return c
}

func (c *Concept) palette() theme.Palette { return c.themes[c.theme].PaletteFor(c.profile) }

func (c *Concept) brush() brush { return newBrush(c.palette(), c.focus) }

type (
	frame  struct{ started time.Time }
	breeze struct{}
)

const breezePace = 600 * time.Millisecond

func blow() tea.Cmd { return tea.Tick(breezePace, func(time.Time) tea.Msg { return breeze{} }) }

func (c *Concept) Init() tea.Cmd { return blow() }

func (c *Concept) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		c.size = image.Pt(message.Width, message.Height)
		c.arrange()
	case tea.ColorProfileMsg:
		c.profile = message.Profile
		c.drawLandscape()
	case breeze:
		c.wind++
		c.drawLandscape()
		return c, blow()
	case frame:
		c.isTicking = false
		c.step(message)
	case tea.KeyPressMsg:
		if command := c.press(message.String()); command != nil {
			return c, command
		}
	case tea.MouseMotionMsg:
		c.mouse = image.Pt(message.X, message.Y)
		c.desktop.Drag(c.mouse)
	case tea.MouseReleaseMsg:
		c.desktop.Drop()
	case tea.MouseClickMsg:
		c.click(image.Pt(message.X, message.Y))
	case tea.MouseWheelMsg:
		c.turnWheel(message.Button)
	}
	return c, c.animate()
}

// animate asks for frames only while something moves.
func (c *Concept) animate() tea.Cmd {
	isMoving := c.desktop.IsMoving() || c.dock.IsMoving() || c.isFetching
	if c.isTicking || !isMoving {
		return nil
	}
	c.isTicking = true
	started := time.Now()
	return tea.Tick(motion.Frame, func(time.Time) tea.Msg { return frame{started} })
}

func (c *Concept) step(last frame) {
	for range motion.StepsIn(time.Since(last.started)) {
		c.desktop.Step()
		c.dock.Step()
		c.fetch()
	}
}

// fetch pretends to download, one percent for some frames.
func (c *Concept) fetch() {
	const framesByPercent = 3
	if !c.isFetching {
		return
	}
	c.download++
	if c.download >= 100*framesByPercent {
		c.isFetching, c.download, c.hasToast = false, 0, true
	}
}

func (c *Concept) percent() int { return c.download / 3 }

func (c *Concept) drawLandscape() {
	c.landscape = nil
	if c.profile >= colorprofile.ANSI256 {
		c.landscape = scene.Draw(c.themes[c.theme].Scene, c.size, c.wind)
	}
}

func (c *Concept) arrange() {
	c.desktop.Resize(c.workspace())
	c.desktop.Place(pageWindow, c.windowArea())
	c.drawLandscape()
}

func (c *Concept) hotbar() hotbar {
	bar := hotbar{chosen: c.section, style: c.hotbarStyle(), slots: c.slots}
	if c.desktop.Focused() == "" {
		bar.chosen = homeSection
	}
	if bar.style == named && bar.width() > c.size.X {
		bar.style = inARow
	}
	bar.isShort = bar.width() > c.size.X
	return bar
}

func (c *Concept) hotbarStyle() hotbarStyle {
	const enoughForIcons, enoughForRow = 33, 27
	switch {
	case c.size.Y < enoughForRow:
		return inALine
	case c.size.Y < enoughForIcons:
		return inARow
	case c.options.OnlyIcons:
		return iconsOnly
	}
	return named
}

func (c *Concept) hotbarArea() image.Rectangle {
	bar := c.hotbar()
	left := max(0, (c.size.X-bar.width())/2)
	return image.Rect(left, c.size.Y-bar.style.height(), left+bar.width(), c.size.Y)
}

// workspace is what the hotbar leaves. The row above it is for a download.
func (c *Concept) workspace() image.Point {
	space := image.Pt(c.size.X, c.hotbarArea().Min.Y)
	if c.hotbar().style != inALine {
		space.Y--
	}
	return space
}

// windowArea is the same for every page, so nothing jumps from one to another.
func (c *Concept) windowArea() image.Rectangle {
	const cramped, widest, margin = 100, 156, 2
	space := c.workspace()
	if space.X < cramped {
		return image.Rectangle{Max: space}
	}
	width := min(widest, space.X-2*margin)
	left := (space.X - width) / 2
	return image.Rect(left, 1, left+width, space.Y)
}

func (c *Concept) hasHotbar() bool {
	return c.options.KeepsHotbar || (c.isDocked && !c.dock.IsMoving())
}

func (c *Concept) isHome() bool { return c.desktop.Focused() == "" }

func (c *Concept) View() tea.View {
	view := tea.NewView(c.draw())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	view.WindowTitle = "Elo"
	return view
}

func (c *Concept) draw() string {
	if c.size.X < smallest.X || c.size.Y < smallest.Y {
		return ""
	}
	background, screen := c.landscape, []widget.Placed(nil)
	if c.isHome() || c.desktop.IsMoving() {
		card, logo := c.drawHome()
		background, screen = c.withLogo(logo), append(screen, card)
	}
	if c.dock.IsMoving() {
		screen = append(screen, c.drawFlight())
	}
	screen = append(screen, c.desktop.Draw(c.palette(), c.overlay == noOverlay)...)
	if c.hasHotbar() {
		screen = append(screen, c.drawHotbar()...)
	}
	if c.isFetching {
		screen = append(screen, c.drawDownload())
	}
	if c.hasToast {
		screen = append(screen, c.drawToast())
	}
	if c.overlay != noOverlay {
		screen = append(screen, c.drawOverlay())
	}
	c.layers = screen
	lit := c.litAt(c.mouse)
	if c.hasKeys {
		screen = append(screen, c.drawKeys())
	}
	return widget.Compose(c.size, background, lit, screen...)
}

// smallest is the one of the program.
var smallest = image.Pt(48, 16)

func (c *Concept) withLogo(logo placedLogo) *lipgloss.Canvas {
	canvas := lipgloss.NewCanvas(c.size.X, c.size.Y)
	if c.landscape != nil {
		c.landscape.Draw(canvas, canvas.Bounds())
	}
	logo.art.stamp(canvas, logo.corner)
	return canvas
}

func (c *Concept) drawHotbar() []widget.Placed {
	bar, area := c.hotbar(), c.hotbarArea()
	layers := []widget.Placed{placeAt(bar.draw(c.brush()), area.Min)}
	if bar.style != iconsOnly || c.isFetching {
		return layers
	}
	marked := bar.chosen
	if c.focus.id == slotTarget {
		marked = c.focus.index
	}
	b := c.brush()
	name := widget.Text(ink(b.Text).Background(b.Ink).Bold(true).Render(" " + bar.slots[marked].label + " "))
	return append(layers, placeAt(name, image.Pt((c.size.X-sizeOf(name).X)/2, area.Min.Y-1)))
}

// drawFlight is the menu while it becomes the hotbar: the same slots, still empty, behind the
// window that opens.
func (c *Concept) drawFlight() widget.Placed {
	b, area := c.brush(), c.dock.Current()
	const edges = 2
	size := image.Pt(area.Dx(), max(edges+1, area.Dy()))
	slot := max(1, (size.X-1)/len(c.slots)-1)
	line := strings.Repeat(ink(b.Stone).Background(b.StoneDark).Render("▌"+strings.Repeat(" ", slot)), len(c.slots))
	inside := strings.TrimSuffix(strings.Repeat(line+"\n", size.Y-edges), "\n")
	flying := widget.Stack(
		widget.Text(ink(b.Ink).Background(b.Stone).Render(strings.Repeat("▀", size.X))),
		widget.Text(paint(inside, image.Pt(size.X, size.Y-edges), b.Text, b.StoneDark)),
		widget.Text(ink(b.Stone).Background(b.Ink).Render(strings.Repeat("▀", size.X))),
	)
	return placeAt(flying, area.Min)
}
