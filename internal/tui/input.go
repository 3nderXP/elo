package tui

import (
	"image"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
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

func (a *App) press(message tea.KeyPressMsg) {
	key := message.String()
	// Always available. What is running is cancelled, and deletes its unfinished files.
	if key == "ctrl+c" {
		a.do(tea.Quit)
		return
	}
	if a.isWorking {
		a.pressWhileWorking(key)
		return
	}
	a.toast = nil
	if a.write(message) {
		return
	}
	before := a.focus
	a.act(key)
	if a.isAnotherRow(before, key) {
		return
	}
	kept := a.focus
	a.keepFocus()
	a.isArranged = a.overlay == nil && a.focus == kept && a.size != image.Point{}
}

// isAnotherRow is an arrow that stayed in its list, which always shows the chosen row. Nobody has to
// arrange the screen to look for it, and this is what a held key does.
func (a *App) isAnotherRow(before spot, key string) bool {
	isArrow := slices.Contains([]string{"up", "down", "left", "right"}, key)
	return isArrow && a.focus != before && a.focus.id == before.id && a.isList(a.focus.id)
}

func (a *App) pressWhileWorking(key string) {
	if key == "esc" || (key == "enter" && a.progress != nil) {
		a.run.work.cancel()
	}
}

func (a *App) act(key string) {
	switch key {
	case "up", "down", "left", "right":
		a.arrow(key)
		return
	case "enter", "space":
		a.activate(a.focus)
		return
	case "esc":
		a.back()
		return
	case "tab":
		a.walk(1)
		return
	case "shift+tab":
		a.walk(-1)
		return
	}
	if rows := map[string]int{"pgup": -rowsByPage, "pgdown": rowsByPage}[key]; rows != 0 {
		a.jump(rows)
		return
	}
	if a.isOnPage() {
		a.pressOnPage(key)
	}
}

const rowsByPage = 10

func (a *App) arrow(key string) {
	if a.flip(key) || a.turnPage(key) {
		return
	}
	before := a.focus
	a.move(key)
	if a.focus != before {
		return
	}
	// A long text has only its answer below.
	if long, isLong := a.overlay.(readable); isLong {
		long.view().By(map[string]int{"up": -1, "down": 1}[key])
	}
}

// readable is an overlay with a text that may not fit.
type readable interface{ view() *widget.Scroll }

// pageable is an overlay where the arrows at the sides go to another page.
type pageable interface{ turn(pages int) tea.Cmd }

func (a *App) turnPage(key string) (turned bool) {
	pages := map[string]int{"left": -1, "right": 1}[key]
	open, hasPages := a.overlay.(pageable)
	if !hasPages || pages == 0 {
		return false
	}
	a.do(open.turn(pages))
	return true
}

func (a *App) jump(rows int) {
	if !a.isList(a.focus.id) {
		return
	}
	shown := a.list(a.focus.id)
	if shown.tree == nil && shown.total > 0 {
		a.focusOn(spot{a.focus.id, max(0, min(shown.total-1, a.focus.index+rows*shown.columns))})
	}
}

func (a *App) pressOnPage(key string) {
	if section, err := strconv.Atoi(key); err == nil && section >= 1 && section <= len(a.slots) {
		a.openSection(section - 1)
		return
	}
	arrows := map[string]image.Point{"up": {0, -1}, "down": {0, 1}, "left": {-2, 0}, "right": {2, 0}}
	if arrow, isMove := strings.CutPrefix(key, "shift+"); isMove {
		a.desktop.Move(arrows[arrow])
		return
	}
	if arrow, isResize := strings.CutPrefix(key, "ctrl+"); isResize {
		a.desktop.ResizeWindow(arrows[arrow])
		return
	}
	if keys, hasKeys := a.page().(keyed); hasKeys {
		if used, works := keys.keys()[key]; works {
			a.useFromAnywhere(used)
			return
		}
	}
	shortcuts := map[string]func(){
		"q": func() { a.do(tea.Quit) },
		"?": func() { a.openSection(helpSection) },
		"t": a.useNextTheme,
		"i": a.explain,
		"h": a.flipNames,
		"x": a.closePage,
		"-": a.minimize,
		"+": a.desktop.Maximize,
	}
	if change, found := shortcuts[key]; found {
		change()
	}
}

// useFromAnywhere does what a button does, and leaves the focus where it is.
func (a *App) useFromAnywhere(at spot) {
	before := a.focus
	a.activate(at)
	if a.focus == at {
		a.focus = before
	}
	if a.behind == at {
		a.behind = before
	}
}

func (a *App) flipNames() {
	chosen := a.preferences
	chosen.HotbarNames = !chosen.HotbarNames
	a.prefer(chosen)
}

// activate is enter, or a click, on something.
func (a *App) activate(at spot) {
	a.focus = at
	if at.id == slotTarget {
		a.openSection(at.index)
		return
	}
	if at.id == menuRow {
		a.chooseInMenu(at.index)
		return
	}
	if field, isChoice := a.choiceAt(at); isChoice {
		a.useChoice(at, field)
		return
	}
	a.follow(a.content().use(at))
}

func (a *App) fieldAt(at spot) *textField {
	fields, hasFields := a.content().(typist)
	if !hasFields || a.menu != nil {
		return nil
	}
	return fields.fieldAt(at)
}

// Keys that a text field does not use, so they keep their meaning while typing.
var keysWhileTyping = []string{"esc", "tab", "shift+tab", "enter", "up", "down"}

// write gives a key to the field with the focus. An arrow leaves the field at its end.
func (a *App) write(message tea.KeyPressMsg) (written bool) {
	field, key := a.fieldAt(a.focus), message.String()
	if field == nil || slices.Contains(keysWhileTyping, key) {
		return false
	}
	before := field.input.Position()
	a.do(field.update(message))
	isSideways := key == "left" || key == "right"
	return !isSideways || field.input.Position() != before
}

// passOn delivers pasted text and the answers to commands of a dialog.
func (a *App) passOn(message tea.Msg) {
	if a.isWorking {
		return
	}
	if field := a.fieldAt(a.focus); field != nil {
		a.do(field.update(message))
	}
	if waiting, isWaiting := a.overlay.(listener); isWaiting {
		a.follow(waiting.receive(message))
	}
}
