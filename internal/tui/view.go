package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	taskbarHeight = 1
	overlayWidth  = 58
	toastWidth    = 44
)

// smallest is the terminal where every window still shows its buttons.
var smallest = image.Pt(48, 16)

func (a *App) isTooSmall() bool {
	size := a.look.size
	return size != image.Point{} && (size.X < smallest.X || size.Y < smallest.Y)
}

func (a *App) View() tea.View {
	if a.isStale {
		a.frame, a.isStale = a.draw(), false
	}
	view := tea.NewView(a.frame)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	view.ReportFocus = true
	view.WindowTitle = "Elo"
	return view
}

func (a *App) resize(size image.Point) {
	a.look.resize(size)
	a.desktop.Resize(a.desktopSize())
	for window, area := range layout(a.desktopSize()) {
		a.desktop.Place(window, area)
	}
}

func (a *App) desktopSize() image.Point { return a.look.size.Sub(image.Pt(0, taskbarHeight)) }

func (a *App) draw() string {
	size := a.look.size
	if size.X == 0 || size.Y == 0 {
		return ""
	}
	if a.isTooSmall() {
		a.reactive = nil
		return a.askForSpace()
	}
	screen := []widget.Placed{placed(a.drawHome())}
	screen = append(screen, a.desktop.Draw(a.look.palette(), a.overlay == nil)...)
	if a.toast != nil {
		block, _ := a.drawToast()
		screen = append(screen, placed(block, a.toastMotion.Current()))
	}
	taskbar, blocked := placed(a.drawTaskbar()), 0
	if a.overlay != nil {
		blocked = len(screen)
		screen = append(screen, a.drawMovingOverlay())
	}
	if a.working {
		blocked = len(screen)
	}
	if a.progress != nil {
		screen = append(screen, placed(a.drawProgress()))
	}
	a.reactive = screen[blocked:]
	if blocked == 0 {
		a.reactive = append(screen, taskbar)
	}
	a.mouse.lit = a.litAt(a.mouse.point)
	return widget.Compose(size, a.look.landscape, a.mouse.lit, append(screen, taskbar)...)
}

// askForSpace also fits where only a few words do.
func (a *App) askForSpace() string {
	size := a.look.size
	text := a.options.Messages.Interface.TooSmall(smallest.X, smallest.Y, size.X, size.Y)
	return lipgloss.NewStyle().MaxWidth(size.X).MaxHeight(size.Y).Render(
		lipgloss.Place(size.X, size.Y, lipgloss.Center, lipgloss.Center, lipgloss.NewStyle().Width(size.X).Align(lipgloss.Center).Render(text)))
}

func placed(block widget.Block, area image.Rectangle) widget.Placed {
	return widget.Placed{Block: block, Area: area}
}

func (a *App) drawHome() (widget.Block, image.Rectangle) {
	focused := a.desktop.Focused() == "" && a.overlay == nil
	return a.home.draw(a.look.palette(), a.desktopSize(), focused)
}

func (a *App) drawMovingOverlay() widget.Placed {
	block, area := a.drawOverlay()
	if a.overlayMotion.IsMoving() {
		visible := a.overlayMotion.Current()
		return placed(widget.Reveal(block, visible.Dy()), visible)
	}
	return placed(block, area)
}

func (a *App) drawOverlay() (widget.Block, image.Rectangle) {
	space := a.desktopSize()
	return a.inTheMiddle(a.overlay.draw(a.look.palette(), image.Pt(min(overlayWidth, space.X), space.Y)))
}

func (a *App) drawProgress() (widget.Block, image.Rectangle) {
	text := a.options.Messages.Interface
	return a.inTheMiddle(a.progress.draw(a.look.palette(), text.Downloading, text.Cancel, min(overlayWidth, a.look.size.X)))
}

func (a *App) inTheMiddle(block widget.Block) (widget.Block, image.Rectangle) {
	space := a.desktopSize()
	size := sizeOf(block)
	corner := space.Sub(size).Div(2)
	corner.Y = max(0, corner.Y)
	return block, image.Rectangle{Min: corner, Max: corner.Add(size)}
}

func (a *App) drawToast() (widget.Block, image.Rectangle) {
	const margin = 1
	block := a.toast.Draw(a.look.palette(), min(toastWidth, a.look.size.X))
	size := sizeOf(block)
	corner := a.desktopSize().Sub(size).Sub(image.Pt(margin, margin))
	return block, image.Rectangle{Min: corner, Max: corner.Add(size)}
}

func (a *App) drawTaskbar() (widget.Block, image.Rectangle) {
	bar := widget.Taskbar{Hint: a.hint()}
	for _, window := range windows {
		if a.desktop.IsRunning(window) {
			bar.Tasks = append(bar.Tasks, widget.Task{ID: window, Title: a.titleOf(window), Focused: window == a.desktop.Focused()})
		}
	}
	size := a.look.size
	return bar.Draw(a.look.palette(), size.X), image.Rect(0, size.Y-taskbarHeight, size.X, size.Y)
}

func (a *App) hint() string {
	text := a.options.Messages.Interface
	switch {
	case a.working:
		return lipgloss.NewStyle().Foreground(a.look.palette().Accent).Render(a.spinner.View() + " " + text.Working)
	case a.overlay != nil:
		return text.DialogHints
	case a.focusedTip().exists():
		return a.windowHint() + text.TipHint
	}
	return a.windowHint()
}

func (a *App) windowHint() string {
	text := a.options.Messages.Interface
	switch a.desktop.Focused() {
	case "":
		return text.HomeHints
	case instancesWindow:
		return text.InstancesHints
	}
	if _, isDivided := a.panels[a.desktop.Focused()].(divided); isDivided {
		return text.AreaHints
	}
	return text.WindowHints
}

func sizeOf(block widget.Block) image.Point {
	return image.Pt(lipgloss.Width(block.Text), lipgloss.Height(block.Text))
}
