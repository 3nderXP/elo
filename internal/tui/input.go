package tui

import (
	"image"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const doubleClickTime = 400 * time.Millisecond

type lastClick struct {
	point image.Point
	time  time.Time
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

// moveFocus goes to the next area of the window, or the previous one, and past the last to
// another window. Alone, a window starts again, and the menu goes through its buttons.
func (a *App) moveFocus(delta int) {
	if a.desktop.IsEmpty() {
		a.home.step(delta)
		return
	}
	if current, isDivided := a.focusedAreas(); isDivided {
		if focused, total := current.areas(); focused+delta >= 0 && focused+delta < total {
			current.focus(focused + delta)
			return
		}
	}
	a.focusWindow(delta)
	next, isDivided := a.focusedAreas()
	if !isDivided {
		return
	}
	if _, total := next.areas(); delta < 0 {
		next.focus(total - 1)
		return
	}
	next.focus(0)
}

func (a *App) focusWindow(delta int) {
	if delta < 0 {
		a.desktop.FocusPrevious()
		return
	}
	a.desktop.FocusNext()
}

func (a *App) focusedAreas() (divided, bool) {
	focused, isDivided := a.panels[a.desktop.Focused()].(divided)
	return focused, isDivided
}

func (a *App) openTip() response {
	if focused, open := a.panels[a.desktop.Focused()]; open {
		return focused.tip().open(a.options.Messages)
	}
	return a.home.tip().open(a.options.Messages)
}

func (a *App) typing() (typist, bool) {
	focused, canType := a.panels[a.desktop.Focused()].(typist)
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
		"esc":       arrange(a.desktop.Close),
		"x":         arrange(a.desktop.Close),
		"-":         arrange(a.desktop.Minimize),
		"+":         arrange(a.desktop.Maximize),

		"shift+left": move(-2, 0), "shift+right": move(2, 0), "shift+up": move(0, -1), "shift+down": move(0, 1),
		"ctrl+left": resize(-2, 0), "ctrl+right": resize(2, 0), "ctrl+up": resize(0, -1), "ctrl+down": resize(0, 1),
	}
}

func (a *App) pressInFocused(key string) tea.Cmd {
	if focused, open := a.panels[a.desktop.Focused()]; open {
		return a.follow(focused.press(key))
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

// scroll moves the rows under the mouse, even when another area has the focus.
func (a *App) scroll(button tea.MouseButton, point image.Point) tea.Cmd {
	keys := map[tea.MouseButton]string{tea.MouseWheelUp: "up", tea.MouseWheelDown: "down"}
	key, vertical := keys[button]
	if !vertical || a.working {
		return nil
	}
	if open, isQuestion := a.overlay.(*question); isQuestion {
		return a.follow(open.press(key))
	}
	if a.overlay != nil {
		return nil
	}
	focused, isDivided := a.focusedAreas()
	if target, hit := a.desktop.Find(a.look.palette(), areaTarget, point); hit && isDivided {
		focused.focus(target.Index)
	}
	return a.pressInFocused(key)
}

func (a *App) click(point image.Point) tea.Cmd {
	double := a.isDoubleClick(point)
	if a.working {
		a.clickWhileWorking(point)
		return nil
	}
	if a.overlay != nil {
		return a.clickInOverlay(point)
	}
	if a.toast != nil {
		_, area := a.drawToast()
		a.toast = nil
		if point.In(area) {
			return nil
		}
	}
	if bar, area := a.drawTaskbar(); point.In(area) {
		target, _ := bar.TargetAt(point.Sub(area.Min))
		return a.follow(a.clickTask(target.ID))
	}
	if target, hit := a.desktop.Click(a.look.palette(), point, double); hit {
		return a.clickInWindow(target, double)
	}
	block, area := a.drawHome()
	target, _ := block.TargetAt(point.Sub(area.Min))
	if target.ID == widget.TipButton {
		return a.follow(a.openTip())
	}
	return a.follow(a.home.click(target))
}

func (a *App) clickInOverlay(point image.Point) tea.Cmd {
	block, area := a.drawOverlay()
	target, hit := block.TargetAt(point.Sub(area.Min))
	if !hit {
		return nil
	}
	return a.follow(a.overlay.click(target))
}

func (a *App) clickWhileWorking(point image.Point) {
	if a.progress == nil {
		return
	}
	block, area := a.drawProgress()
	if target, hit := block.TargetAt(point.Sub(area.Min)); hit && target.ID != widget.TitleBar {
		a.run.work.cancel()
	}
}

func (a *App) clickInWindow(target widget.Target, double bool) tea.Cmd {
	focused, open := a.panels[a.desktop.Focused()]
	if !open || target.ID == "" {
		return nil
	}
	if target.ID == widget.TipButton {
		return a.follow(a.openTip())
	}
	if rows, hasRows := focused.(opener); hasRows && double {
		return a.follow(rows.doubleClick(target))
	}
	return a.follow(focused.click(target))
}

// clickTask does what taskbars do: the window in use is minimized, and any other
// comes to the front.
func (a *App) clickTask(window string) response {
	if window == "" {
		return response{}
	}
	if window == a.desktop.Focused() {
		a.desktop.Minimize()
		return response{}
	}
	return a.openWindow(window)
}

func (a *App) isDoubleClick(point image.Point) bool {
	now := time.Now()
	double := point == a.lastClick.point && now.Sub(a.lastClick.time) < doubleClickTime
	a.lastClick = lastClick{point: point, time: now}
	if double {
		a.lastClick = lastClick{}
	}
	return double
}
