package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/widget"
)

func (a *App) View() tea.View {
	view := tea.NewView(a.draw())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.ReportFocus = true
	view.WindowTitle = "Elo"
	return view
}

func (a *App) resize(size image.Point) {
	a.look.resize(size)
	a.desktop.Resize(size.Sub(image.Pt(0, hintsHeight)))
	for window, area := range layout(size) {
		a.desktop.Place(window, area)
	}
}

func (a *App) draw() string {
	size := a.look.size
	if size.X == 0 || size.Y == 0 {
		return ""
	}
	layers := []*lipgloss.Layer{lipgloss.NewLayer(a.look.landscape)}
	layers = append(layers, a.desktop.Layers(a.look.palette())...)
	if a.toast != nil {
		layers = append(layers, layerAt(a.drawToast()))
	}
	if a.overlay != nil {
		layers = append(layers, layerAt(a.drawOverlay()))
	}
	layers = append(layers, lipgloss.NewLayer(a.drawHints()).Y(size.Y-hintsHeight))
	for z, layer := range layers {
		layer.Z(z)
	}
	return lipgloss.NewCanvas(size.X, size.Y).Compose(lipgloss.NewCompositor(layers...)).Render()
}

func layerAt(block widget.Block, area image.Rectangle) *lipgloss.Layer {
	return lipgloss.NewLayer(block.Text).X(area.Min.X).Y(area.Min.Y)
}

func (a *App) drawHints() string {
	palette, text := a.look.palette(), a.options.Messages.Interface
	bar := lipgloss.NewStyle().Foreground(palette.Muted).Background(palette.Panel).Width(a.look.size.X)
	content := " " + text.Hints
	if a.working {
		bar = bar.Foreground(palette.Accent)
		content = " " + a.spinner.View() + " " + text.Working
	}
	return bar.Render(lipgloss.NewStyle().MaxWidth(a.look.size.X).Render(content))
}

func (a *App) drawOverlay() (widget.Block, image.Rectangle) {
	block := a.overlay.draw(a.look.palette(), min(overlayWidth, a.look.size.X))
	size := sizeOf(block)
	corner := a.look.size.Sub(size).Div(2)
	return block, image.Rectangle{Min: corner, Max: corner.Add(size)}
}

func (a *App) drawToast() (widget.Block, image.Rectangle) {
	block := a.toast.Draw(a.look.palette(), min(toastWidth, a.look.size.X))
	size := sizeOf(block)
	corner := a.look.size.Sub(size).Sub(image.Pt(1, hintsHeight+1))
	return block, image.Rectangle{Min: corner, Max: corner.Add(size)}
}

func sizeOf(block widget.Block) image.Point {
	return image.Pt(lipgloss.Width(block.Text), lipgloss.Height(block.Text))
}
