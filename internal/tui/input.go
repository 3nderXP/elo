package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
)

func (a *App) press(key tea.KeyPressMsg) tea.Cmd {
	// Always available, because every operation can be interrupted and continued.
	if key.String() == "ctrl+c" {
		return tea.Quit
	}
	if a.working {
		return nil
	}
	a.toast = nil
	if a.overlay != nil {
		return a.follow(a.overlay.update(key))
	}
	if action, found := a.shortcuts()[key.String()]; found {
		return a.follow(action())
	}
	return a.pressInPanel(key.String())
}

func (a *App) shortcuts() map[string]func() response {
	arrange := func(change func()) func() response {
		return func() response {
			change()
			return response{}
		}
	}
	return map[string]func() response{
		"q":   quit,
		"?":   a.openHelp,
		"t":   a.useNextTheme,
		"tab": arrange(a.desktop.FocusNext),
		"esc": arrange(func() { a.desktop.Open(menuWindow) }),
		"-":   arrange(a.desktop.Minimize),
		"+":   arrange(a.desktop.Maximize),
		"x":   arrange(a.desktop.Close),
	}
}

func (a *App) pressInPanel(key string) tea.Cmd {
	focused, open := a.panels[a.desktop.Focused()]
	if !open {
		return nil
	}
	return a.follow(focused.press(key))
}

func (a *App) paste(message tea.PasteMsg) tea.Cmd {
	if a.working || a.overlay == nil {
		return nil
	}
	return a.follow(a.overlay.update(message))
}

func (a *App) scroll(button tea.MouseButton) tea.Cmd {
	keys := map[tea.MouseButton]string{tea.MouseWheelUp: "up", tea.MouseWheelDown: "down"}
	key, vertical := keys[button]
	if !vertical || a.working || a.overlay != nil {
		return nil
	}
	return a.pressInPanel(key)
}

func (a *App) click(point image.Point) tea.Cmd {
	if a.working {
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
	target, hit := a.desktop.Click(a.look.palette(), point)
	if !hit {
		return nil
	}
	return a.follow(a.panels[a.desktop.Focused()].click(target))
}

func (a *App) clickInOverlay(point image.Point) tea.Cmd {
	block, area := a.drawOverlay()
	target, hit := block.TargetAt(point.Sub(area.Min))
	if !hit {
		return nil
	}
	return a.follow(a.overlay.click(target))
}
