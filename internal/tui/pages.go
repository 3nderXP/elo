package tui

import (
	"image"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	instancesPage = "instances"
	instancePage  = "instance"
	browserPage   = "browser"
	settingsPage  = "settings"
)

// sections are the pages that the sidebar opens.
var sections = []string{instancesPage, browserPage, settingsPage}

// trail has the pages that led to the visible one, which is the last.
type trail []string

func (t trail) current() string {
	if len(t) == 0 {
		return ""
	}
	return t[len(t)-1]
}

// to goes back to a page of the trail, or adds a new one.
func (t trail) to(page string) trail {
	if at := slices.Index(t, page); at >= 0 {
		return t[:at+1]
	}
	return append(t, page)
}

func (t trail) without(page string) trail {
	return slices.DeleteFunc(t, func(visited string) bool { return visited == page })
}

// section returns the position in the sidebar of where the trail started.
func (t trail) section() int {
	if len(t) == 0 || t[0] == instancePage {
		return slices.Index(sections, instancesPage)
	}
	return slices.Index(sections, t[0])
}

// sidebar is the focus on the sections.
type sidebar struct {
	focused bool
	row     int
}

func (s *sidebar) moveBy(rows int) { s.row = max(0, min(s.row+rows, len(sections)-1)) }

// focusedPage returns what takes the input, if it is a page.
func (a *App) focusedPage() (panel, bool) {
	if a.desktop.Focused() == "" || a.sidebar.focused {
		return nil, false
	}
	page, open := a.panels[a.trail.current()]
	return page, open
}

// openSection starts a new trail, unless the section is already visible.
func (a *App) openSection(page string) response {
	if a.desktop.Focused() != "" && len(a.trail) == 1 && a.trail.current() == page {
		a.sidebar.focused = false
		return response{}
	}
	a.trail = nil
	if page == browserPage {
		return response{effect: a.openBrowser(browseRequested{target: a.data.status.Active})}
	}
	return a.openPage(page)
}

func (a *App) openPage(page string) response { return a.openFrom(page, page) }

// openFrom shows a page. A closed window grows from a target of the menu. Another source is
// a small area, never the whole menu, or the menu would seem to become the window.
func (a *App) openFrom(source, page string) response {
	if !a.desktop.IsRunning(programWindow) {
		a.trail = nil
	}
	origin := centered(a.desktopSize(), image.Pt(homeWidth, widget.Tall.Height()))
	block, area := a.drawHome()
	for _, target := range block.Targets {
		if target.ID == source {
			origin = target.Area.Add(area.Min)
		}
	}
	a.goTo(a.trail.to(page))
	a.desktop.Open(programWindow, origin)
	return response{effect: a.load()}
}

func (a *App) goTo(pages trail) {
	a.trail, a.sidebar.focused = pages, false
	a.nameWindow()
}

// goBack returns to the previous page, and closes the window at the first one.
func (a *App) goBack() {
	if a.desktop.Focused() == "" {
		return
	}
	if len(a.trail) < 2 {
		a.desktop.Close()
		return
	}
	a.goTo(a.trail[:len(a.trail)-1])
}

// forget leaves a page whose content does not exist anymore.
func (a *App) forget(page string) {
	remaining := a.trail.without(page)
	if len(remaining) == 0 {
		a.desktop.Dismiss(programWindow)
	}
	a.goTo(remaining)
}

// nameWindow tells where the user is, such as "Instances › fabric".
func (a *App) nameWindow() {
	titles := make([]string, len(a.trail))
	for i, page := range a.trail {
		titles[i] = a.titleOf(page)
	}
	a.desktop.Rename(programWindow, strings.Join(titles, " › "))
}

func (a *App) titleOf(page string) string {
	text := a.options.Messages.Interface
	return map[string]string{
		instancesPage: text.Instances,
		instancePage:  string(a.opened),
		browserPage:   text.Addons,
		settingsPage:  text.Settings,
	}[page]
}

func (a *App) drawWindow(palette theme.Palette, size image.Point, focused bool) widget.Block {
	symbols := map[string]string{instancesPage: instancesSymbol, browserPage: addonsSymbol, settingsPage: settingsSymbol}
	bar := widget.Sidebar{Chosen: a.trail.section(), Cursor: a.sidebar.row, Focused: focused && a.sidebar.focused}
	for _, page := range sections {
		bar.Items = append(bar.Items, widget.TabItem{Symbol: symbols[page], Label: a.titleOf(page)})
	}
	const gap = 1
	side := bar.Draw(palette, size)
	space := image.Pt(max(0, size.X-sizeOf(side).X-gap), size.Y)
	return widget.Row(gap, side, drawWithMargin(a.panels[a.trail.current()], palette, space, focused && !a.sidebar.focused))
}

// drawWithMargin separates the content from the title bar where there is space for it.
func drawWithMargin(content panel, palette theme.Palette, size image.Point, focused bool) widget.Block {
	const enough, margin = 20, 1
	if size.Y < enough {
		return content.draw(palette, size, focused)
	}
	return widget.Stack(widget.Text(""), content.draw(palette, size.Sub(image.Pt(0, margin)), focused))
}

func (a *App) pressInSidebar(key string) response {
	if rows, vertical := rowsOf(key); vertical {
		a.sidebar.moveBy(rows)
		return response{}
	}
	switch key {
	case "enter":
		return a.openSection(sections[a.sidebar.row])
	case "right":
		a.sidebar.focused = false
	}
	return response{}
}
