package tui

import (
	"image"
	"slices"

	tea "charm.land/bubbletea/v2"
)

// isInput tells what a user must not do without seeing the screen. Leaving is allowed.
func isInput(message tea.Msg) bool {
	switch message := message.(type) {
	case tea.KeyPressMsg:
		return message.String() != "ctrl+c"
	case tea.MouseMsg, tea.PasteMsg:
		return true
	}
	return false
}

func (a *App) press(key tea.KeyPressMsg) tea.Cmd {
	// Always available. What is running is cancelled, and deletes its unfinished files.
	if key.String() == "ctrl+c" {
		return tea.Quit
	}
	if a.working {
		a.pressWhileWorking(key.String())
		return nil
	}
	a.toast = nil
	if a.overlay != nil {
		return a.follow(a.overlay.update(key))
	}
	if field, typing := a.typing(); typing && !slices.Contains(keysWhileTyping, key.String()) {
		return field.write(key)
	}
	if action, found := a.shortcuts()[key.String()]; found {
		return a.follow(action())
	}
	return a.pressInFocused(key.String())
}

func (a *App) pressWhileWorking(key string) {
	if key == "esc" || (key == "enter" && a.progress != nil) {
		a.run.work.cancel()
	}
}

// moveFocus goes through the areas of the page and then the sidebar. In the menu, it goes
// through the buttons.
func (a *App) moveFocus(delta int) {
	if a.desktop.IsEmpty() {
		a.home.step(delta)
		return
	}
	if a.desktop.Focused() == "" {
		a.desktop.FocusNext()
		return
	}
	position, areas := 0, 1
	page, isDivided := a.panels[a.trail.current()].(divided)
	if isDivided {
		position, areas = page.areas()
	}
	if a.sidebar.focused {
		position = areas
	}
	stops := areas + 1
	next := (position + delta + stops) % stops
	a.sidebar = sidebar{focused: next == areas, row: a.trail.section()}
	if isDivided && !a.sidebar.focused {
		page.focus(next)
	}
}

func (a *App) openTip() response { return a.focusedTip().open(a.options.Messages) }

func (a *App) focusedTip() tip {
	if page, open := a.focusedPage(); open {
		return page.tip()
	}
	return tip{}
}

func (a *App) typing() (typist, bool) {
	page, _ := a.focusedPage()
	focused, canType := page.(typist)
	return focused, canType && focused.isTyping()
}

// Keys that a text field does not use, so they keep their meaning while typing.
var keysWhileTyping = []string{"esc", "tab", "shift+tab", "enter", "up", "down"}

func (a *App) shortcuts() map[string]func() response {
	arrange := func(change func()) func() response {
		return func() response {
			change()
			return response{}
		}
	}
	move := func(x, y int) func() response { return arrange(func() { a.desktop.Move(image.Pt(x, y)) }) }
	resize := func(x, y int) func() response { return arrange(func() { a.desktop.ResizeWindow(image.Pt(x, y)) }) }
	return map[string]func() response{
		"q":         quit,
		"?":         a.openHelp,
		"t":         a.useNextTheme,
		"i":         a.openTip,
		"tab":       arrange(func() { a.moveFocus(1) }),
		"shift+tab": arrange(func() { a.moveFocus(-1) }),
		"esc":       arrange(a.goBack),
		"x":         arrange(a.desktop.Close),
		"-":         arrange(a.desktop.Minimize),
		"+":         arrange(a.desktop.Maximize),

		"shift+left": move(-2, 0), "shift+right": move(2, 0), "shift+up": move(0, -1), "shift+down": move(0, 1),
		"ctrl+left": resize(-2, 0), "ctrl+right": resize(2, 0), "ctrl+up": resize(0, -1), "ctrl+down": resize(0, 1),
	}
}

func (a *App) pressInFocused(key string) tea.Cmd {
	if page, open := a.focusedPage(); open {
		return a.follow(page.press(key))
	}
	if a.sidebar.focused {
		return a.follow(a.pressInSidebar(key))
	}
	return a.follow(a.home.press(key))
}

// passToOverlay delivers pasted text and the answers to commands of a text field.
func (a *App) passToOverlay(message tea.Msg) tea.Cmd {
	if a.working {
		return nil
	}
	if a.overlay != nil {
		return a.follow(a.overlay.update(message))
	}
	if field, typing := a.typing(); typing {
		return field.write(message)
	}
	return nil
}
