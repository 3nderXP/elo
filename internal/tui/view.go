package tui

import (
	"image"
	"maps"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// smallest is the terminal where every page still shows its buttons.
var smallest = image.Pt(48, 16)

func (s *board) isTooSmall() bool {
	return s.size != image.Point{} && (s.size.X < smallest.X || s.size.Y < smallest.Y)
}

// keepsPage tells whether a message changes nothing inside of the window. Drawing it again takes most
// of a frame.
func (a *App) keepsPage(message tea.Msg) bool {
	_, isMotion := message.(tea.MouseMotionMsg)
	return isMotion && a.mouse.bar == nil
}

// keepsLayers tells whether a message changes only what is lit.
func (a *App) keepsLayers(message tea.Msg) bool {
	return a.keepsPage(message) && !a.desktop.IsDragging()
}

// disarrange is for what changes after the message that it came from.
func (a *App) disarrange() { a.isArranged, a.isPageDrawn = false, false }

func (a *App) keepArranged() {
	if !a.isArranged {
		a.arrangeLayers()
	}
}

// openGallery is called again when the user changes the size of the font.
func (a *App) openGallery(support tea.ImageSupportMsg) {
	a.forgetMarks()
	a.gallery = newGallery(image.Point{})
	if support.Protocol != tea.ImageProtocolHalfBlocks {
		a.gallery = newGallery(image.Pt(support.CellWidth, support.CellHeight))
	}
	a.arrange()
}

// arrange puts everything where it goes in a terminal of this size, without any movement.
func (a *App) arrange() {
	a.desktop.Resize(a.workspace())
	a.desktop.Place(pageWindow, a.windowArea())
	a.reveal.JumpTo(image.Rectangle{})
	a.unfold.JumpTo(image.Rectangle{})
	a.placeDock()
	a.keepFocus()
}

func (a *App) hotbar() hotbar {
	bar := hotbar{chosen: homeSection, waiting: -1, style: a.hotbarStyle(), slots: a.slots, percent: a.percent(), isSunk: a.isSunk()}
	bar.icon, bar.drawIcon = a.slotIconSize(), a.slotIcon
	if !a.isHome() {
		bar.chosen = a.at.section
	}
	if a.waiting != (place{}) {
		bar.waiting = a.waiting.section
	}
	bar.isShort = bar.width() > a.size.X
	return bar
}

func (a *App) hotbarStyle() hotbarStyle {
	const enoughHeight, enoughWidth = 24, 68
	switch {
	case a.size.Y < enoughHeight || a.size.X < enoughWidth || a.profile < colorprofile.ANSI:
		return inALine
	case !a.preferences.HotbarNames:
		return iconsOnly
	}
	return named
}

// slotArea is where the window of a section comes from and goes to.
func (a *App) slotArea(section int) image.Rectangle {
	bar := a.hotbar()
	bar.isSunk = false
	return a.drawBar(bar).Targets[section].Area.Add(a.raisedDock().Min)
}

// workspace is what the hotbar leaves for a window.
func (s *board) workspace() image.Point { return image.Pt(s.size.X, s.size.Y-strip) }

// homeSpace is what it leaves for the first screen, where it does not sink if there are rows for it.
func (a *App) homeSpace() image.Point {
	if a.hasRoomForDock() {
		return image.Pt(a.size.X, a.raisedDock().Min.Y)
	}
	return a.workspace()
}

// hasTallBars gives a row to the title and to the tabs, where there are enough of them.
func (s *board) hasTallBars() bool {
	const enough = 32
	return s.size.Y >= enough
}

// windowArea is the same for every page, so nothing jumps from one to another.
func (s *board) windowArea() image.Rectangle {
	const cramped, widest, tall, margin = 100, 176, 40, 2
	space := s.workspace()
	if space.X < cramped {
		return image.Rectangle{Max: space}
	}
	width := min(widest, space.X-2*margin)
	left, top := (space.X-width)/2, 0
	if s.size.Y >= tall {
		top = 1
	}
	return image.Rect(left, top, left+width, space.Y-top)
}

func (a *App) View() tea.View {
	if a.isStale && !a.pace.isEarly {
		a.pace.started = time.Now()
		a.frame, a.isStale = a.compose(), false
		a.pace.ended = time.Now()
	}
	return a.frame
}

func (a *App) compose() tea.View {
	text, pictures, writing := a.drawScreen()
	view := tea.NewView(text)
	view.AltScreen, view.ReportFocus = true, true
	view.MouseMode = tea.MouseModeAllMotion
	view.WindowTitle = a.windowTitle()
	view.Images = pictures
	if writing != nil {
		view.Cursor = tea.NewCursor(writing.X, writing.Y)
		view.Cursor.Shape, view.Cursor.Color = tea.CursorBar, a.palette().Selection
	}
	if a.progress != nil {
		view.ProgressBar = tea.NewProgressBar(tea.ProgressBarDefault, a.percent())
	}
	return view
}

func (a *App) windowTitle() string {
	if a.isHome() {
		return "Elo"
	}
	return "Elo · " + a.pageTitle()
}

// drawScreen also returns the pictures, and where the user writes.
func (a *App) drawScreen() (text string, pictures []tea.Image, writing *image.Point) {
	if a.size.X == 0 || a.size.Y == 0 {
		return "", nil, nil
	}
	if a.isTooSmall() {
		a.layers, a.belowMenu = nil, nil
		return a.askForSpace(), nil, nil
	}
	if a.gallery.isFull() {
		a.gallery.clear()
		a.forgetMarks()
	}
	a.keepArranged()
	a.mouse.over = a.answerAt(a.mouse.point)
	text, marks := a.screen.Draw(widget.Frame{
		Size: a.size, Behind: a.background, Blocks: a.layers, Lit: a.litAt(a.mouse.point),
		Dots: a.orbs.dots(a.palette().Accent, a.palette().Selection), Fill: a.gallery.fill,
	})
	pictures, writing = a.gallery.take(marks)
	return text, pictures, writing
}

// forgetMarks is for a gallery that starts again, where the same marks are of other pictures.
func (a *App) forgetMarks() {
	a.disarrange()
	a.screen.Forget()
	a.bar = drawnBar{}
}

// askForSpace also fits where only a few words do.
func (s *board) askForSpace() string {
	text := s.text.Interface.TooSmall(smallest.X, smallest.Y, s.size.X, s.size.Y)
	return lipgloss.NewStyle().MaxWidth(s.size.X).MaxHeight(s.size.Y).Render(
		lipgloss.Place(s.size.X, s.size.Y, lipgloss.Center, lipgloss.Center, lipgloss.NewStyle().Width(s.size.X).Align(lipgloss.Center).Render(text)))
}

func (a *App) isScenic() bool {
	open, isAble := a.overlay.(scenic)
	return isAble && open.isScenic()
}

// arrangeLayers puts everything at its place.
func (a *App) arrangeLayers() {
	a.background, a.isArranged = a.landscape, true
	a.gallery.stored = nil
	if a.size == (image.Point{}) || a.isTooSmall() {
		a.layers, a.belowMenu = nil, nil
		return
	}
	var screen []widget.Placed
	if !a.isScenic() {
		a.background, screen = a.arrangePage()
	}
	if a.toast != nil {
		screen = append(screen, a.drawToast())
	}
	if a.overlay != nil {
		screen = append(screen, a.drawMovingOverlay())
	}
	if a.progress != nil {
		screen = append(screen, a.drawProgress())
	}
	a.belowMenu = screen
	if a.menu != nil {
		a.menuAtRest = a.drawMenu(screen)
		screen = append(screen, a.unfolded(a.menuAtRest))
	}
	a.layers = screen
}

func (a *App) arrangePage() (background *lipgloss.Canvas, screen []widget.Placed) {
	background = a.landscape
	if a.isHome() || a.desktop.IsMoving() {
		land, card := a.home.arrange(a.brushWith(a.palette(), a.focused()), a.homeSpace(), a.isHome() && a.overlay == nil, a.drawFooter)
		background, screen = land, append(screen, card)
	}
	screen = append(screen, a.desktop.Draw(a.palette(), a.overlay == nil)...)
	return background, append(screen, a.drawHotbar()...)
}

// drawPage is the inside of the window.
func (a *App) drawPage(palette theme.Palette, size image.Point, _ bool) widget.Block {
	if a.isPageDrawn && size == a.drawnFor {
		return a.drawn
	}
	a.pageWidth = size.X
	shown := map[bool]content{true: a.workshop, false: a.sectionPage()}[a.at.isInOne]
	a.drawn, a.drawnFor, a.isPageDrawn = shown.draw(a.brushWith(palette, a.focused()), size), size, true
	return a.drawn
}

// sectionPage is also what a window that is closing shows.
func (a *App) sectionPage() page {
	section := a.at.section
	if section == homeSection {
		section = max(instancesSection, a.waiting.section)
	}
	return a.pages()[map[int]int{instancesSection: 1, addonsSection: 3, settingsSection: 4, helpSection: 5}[section]]
}

func (a *App) drawHotbar() []widget.Placed {
	bar, area, b := a.hotbar(), a.hotbarArea(), a.brush()
	drawn := a.drawBar(bar)
	layers := []widget.Placed{placeAt(drawn, area.Min)}
	if bar.style != iconsOnly || bar.isSunk || a.focus.id != slotTarget {
		return layers
	}
	// As in the game, the name appears above while the user goes through the slots.
	slot := drawn.Targets[a.focus.index].Area.Add(area.Min)
	name := widget.Text(ink(b.Text).Background(b.Ink).Bold(true).Render(" " + bar.slots[a.focus.index].label + " "))
	return append(layers, placeAt(name, image.Pt(slot.Min.X+(slot.Dx()-sizeOf(name).X)/2, area.Min.Y-1)))
}

// drawnBar keeps the hotbar, which every screen has and almost nothing changes.
type drawnBar struct {
	barKey
	block widget.Block
}

// barKey is everything that the hotbar depends on.
type barKey struct {
	palette                  theme.Palette
	gallery                  *gallery
	slots                    *slot
	icon                     image.Point
	style                    hotbarStyle
	focused                  spot
	chosen, waiting, percent int
	isSunk, isShort          bool
}

func (a *App) drawBar(bar hotbar) widget.Block {
	key := barKey{
		palette: a.palette(), gallery: a.gallery, slots: &a.slots[0], icon: bar.icon, style: bar.style,
		chosen: bar.chosen, waiting: bar.waiting, percent: bar.percent, isSunk: bar.isSunk, isShort: bar.isShort,
	}
	if a.focus.id == slotTarget {
		key.focused = a.focus
	}
	if a.bar.block.Text == "" || a.bar.barKey != key {
		a.bar = drawnBar{key, bar.draw(a.brush())}
	}
	return a.bar.block
}

// percent of the operation that is running.
func (a *App) percent() int {
	if a.progress == nil || a.progress.Total <= 0 {
		return 0
	}
	return max(0, min(100, 100*a.progress.Done/a.progress.Total))
}

// drawFooter has the keys that work now, or what Elo is doing.
func (a *App) drawFooter(width int) string {
	b, state := a.brush(), ""
	if a.isWorking {
		state = a.spinner.View() + " " + a.text.Interface.Working
	}
	hints, space := "", width-widget.WidthOf(state)-1
	if a.overlay != nil || a.isWorking {
		space = 0
	}
	for _, hint := range a.hints() {
		next := strings.TrimPrefix(hints+" · "+hint, " · ")
		if widget.WidthOf(next) > space {
			break
		}
		hints = next
	}
	return between(hints, ink(b.Accent).Bold(true).Render(state), width)
}

// hints go from the most to the least useful.
func (a *App) hints() []string {
	text := a.text.Pages.Hints
	first, last := []string{text.Move, text.Choose}, []string{text.Back}
	if a.menu != nil {
		return append(first, last...)
	}
	if a.fieldAt(a.focus) != nil {
		// The letters are written, so no key of the page works.
		return append([]string{text.Type, text.Move}, last...)
	}
	field, isChoice := a.choiceAt(a.focus)
	switch {
	case isChoice && field.isSwitch:
		first = []string{text.Move, text.Change}
	case isChoice || a.isList(a.focus.id):
		first = []string{text.Move, text.Open}
	}
	if keys, hasKeys := a.page().(keyed); hasKeys {
		first = append(first, hintsOf(keys.keys(), map[string]string{"p": text.Play, "s": text.Sort})...)
	}
	if a.focusedTip().exists() {
		first = append(first, text.Explain)
	}
	return append(first, last...)
}

func hintsOf(keys map[string]spot, texts map[string]string) []string {
	var hints []string
	for _, key := range slices.Sorted(maps.Keys(texts)) {
		if _, works := keys[key]; works {
			hints = append(hints, texts[key])
		}
	}
	return hints
}

func (a *App) drawToast() widget.Placed {
	const width, margin = 44, 2
	toast := a.toast.Draw(a.palette(), min(width, a.size.X))
	return placeAt(toast, image.Pt(max(0, a.size.X-sizeOf(toast).X-margin), 1))
}
