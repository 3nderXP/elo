package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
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

// place is what the window shows.
type place struct {
	section int
	isInOne bool // the page of one instance, inside of the instances
}

type (
	// instanceChosen opens the page of an instance, at one of its addons if there is a key.
	instanceChosen struct {
		name instance.Name
		key  addon.Key
	}
	// browseRequested opens the search. Without a kind, it keeps the last one.
	browseRequested struct {
		target instance.Name
		kind   addon.Type
	}
	sectionChosen struct{ section int }
)

func openInstance(name instance.Name) tea.Cmd {
	return func() tea.Msg { return instanceChosen{name: name} }
}

func browse(wanted browseRequested) tea.Cmd {
	return func() tea.Msg { return wanted }
}

func openSection(section int) tea.Cmd {
	return func() tea.Msg { return sectionChosen{section} }
}

func (a *App) isHome() bool { return a.desktop.Focused() == "" }

// page is the one that has the input while nothing is open over it.
func (a *App) page() page {
	if a.isHome() {
		return a.home
	}
	if a.at.isInOne {
		return a.workshop
	}
	return map[int]page{
		homeSection: a.home, instancesSection: a.instances, addonsSection: a.search, settingsSection: a.settings, helpSection: a.help,
	}[a.at.section]
}

// content is what has the input now.
func (a *App) content() content {
	if a.overlay != nil {
		return a.overlay
	}
	return a.page()
}

// isOnPage is when nothing is open over the page.
func (a *App) isOnPage() bool { return a.overlay == nil && a.menu == nil }

// openSection goes to a section. The first one is the title screen, which is behind the window.
func (a *App) openSection(section int) {
	a.open(nil)
	if section == homeSection {
		a.closePage()
		return
	}
	wasHome, isNew := a.isHome(), a.at.section != section
	next := place{section: section}
	if a.waiting.section == section {
		next = a.waiting
	}
	a.at, a.waiting = next, place{}
	a.rename()
	if wasHome {
		a.desktop.Open(pageWindow, a.slotArea(section))
	}
	a.focusOn(a.page().first())
	a.load()
	if section == addonsSection && isNew && !a.search.hasStarted() {
		a.do(a.search.open(browseRequested{target: a.home.last().Name}))
	}
}

func (a *App) openInstance(name instance.Name, wanted addon.Key) {
	if name != a.opened {
		a.workshop.clear()
	}
	a.opened, a.workshop.name = name, name
	a.instances.choose(name)
	a.workshop.wanted = wanted
	if a.at.section != instancesSection || a.isHome() {
		a.openSection(instancesSection)
	}
	a.at.isInOne = true
	a.rename()
	a.focusOn(a.workshop.first())
	a.load()
}

// forgetInstance leaves the page of an instance that does not exist anymore.
func (a *App) forgetInstance() {
	a.waiting.isInOne = false
	if a.at.isInOne {
		a.leaveInstance()
	}
}

func (a *App) leaveInstance() {
	a.at.isInOne = false
	a.rename()
	a.focusOn(a.instances.first())
}

func (a *App) rename() { a.desktop.Rename(pageWindow, a.pageTitle()) }

func (a *App) pageTitle() string {
	title := a.slots[a.at.section].label
	if a.at.isInOne {
		title += " › " + string(a.opened)
	}
	return title
}

func (a *App) closePage() {
	if !a.isHome() {
		a.desktop.Close()
	}
	a.settle()
}

func (a *App) minimize() {
	if !a.isHome() {
		a.desktop.Minimize()
	}
	a.settle()
}

// settle follows a window that was closed or minimized, also by its own buttons.
func (a *App) settle() {
	if !a.isHome() || a.at.section == homeSection {
		return
	}
	if a.desktop.IsRunning(pageWindow) {
		a.waiting = a.at
	}
	a.at = place{}
	a.focus = a.home.first()
}

func (a *App) back() {
	switch {
	case a.menu != nil:
		a.leaveMenu()
	case a.overlay != nil:
		a.follow(a.overlay.leave())
	case a.at.isInOne:
		a.leaveInstance()
	default:
		a.closePage()
	}
}

// dialogLists start again in each dialog, at the row that it asks for.
var dialogLists = []string{formField, guideRow, listingRow, moreRow, pickerRow}

// open shows an overlay, or closes the current one with nil. A new one grows from its middle.
func (a *App) open(next overlay) {
	before := a.overlay
	if next == before {
		return
	}
	a.overlay, a.menu = next, nil
	if next == nil {
		a.focus = a.behind
		return
	}
	if before == nil {
		a.behind = a.focus
	}
	for _, id := range dialogLists {
		a.lists[id] = &list{columns: 1}
	}
	a.focusOn(next.first())
	if a.size == (image.Point{}) || a.isTooSmall() {
		return
	}
	area := a.drawOverlay().Area
	middle := (area.Min.Y + area.Max.Y) / 2
	a.slide(&a.reveal, image.Rect(area.Min.X, middle, area.Max.X, middle+1), area)
}

func (a *App) focusedTip() tip {
	if a.overlay != nil {
		return tip{}
	}
	return a.page().tip(a.focus)
}

func (a *App) explain() {
	if shown := a.focusedTip(); shown.exists() {
		a.open(newNotice(a.text, shown.title, shown.text))
	}
}
