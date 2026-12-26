package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const pickerList = "picker"

// picker is a menu with every option of a choice.
type picker struct {
	title string
	// introduction is for a choice that the title does not explain.
	introduction string
	options      []widget.Item
	cursor       widget.Cursor
	choose       func(position int) response
	// preview shows an option before it is chosen, and is nil where only the name matters.
	preview func(position int) tea.Cmd
	// cancel undoes the previews.
	cancel tea.Cmd
}

func newPicker(title string, options []string, chosen int, choose func(position int) response) *picker {
	return newDetailedPicker(title, itemsOf(options), chosen, choose)
}

func newDetailedPicker(title string, options []widget.Item, chosen int, choose func(position int) response) *picker {
	created := &picker{title: title, options: options, choose: choose}
	created.cursor.MoveTo(chosen, len(options))
	return created
}

func itemsOf(names []string) []widget.Item {
	items := make([]widget.Item, len(names))
	for i, name := range names {
		items[i].Title = name
	}
	return items
}

// isScenic gives the place of the windows to the landscape.
func (p *picker) isScenic() bool { return p.preview != nil }

func (p *picker) draw(palette theme.Palette, size image.Point) widget.Block {
	const markAndBar, spaceForButtons, margins = 4, 10, 2
	chrome := widget.WindowSize(image.Pt(0, margins))
	width := max(lipgloss.Width(p.title)+spaceForButtons, min(widthOfIntroduction, lipgloss.Width(p.introduction)))
	for _, option := range p.options {
		width = max(width, lipgloss.Width(option.Title+"  "+option.Detail)+markAndBar)
	}
	width = min(width, size.X-chrome.X)
	above := widget.Text("")
	if p.introduction != "" {
		words := lipgloss.NewStyle().Foreground(palette.Muted).Width(width).Render(p.introduction)
		above = widget.Text("\n" + words + "\n")
	}
	space := image.Pt(width, max(1, min(len(p.options), size.Y-chrome.Y-lipgloss.Height(above.Text))))
	list := widget.List{ID: pickerList, Items: p.options, Cursor: &p.cursor}
	content := widget.Stack(above, list.Draw(palette, space, true))
	window := widget.Window{
		Title: p.title, Focused: true, Controls: widget.OnlyClose, Material: widget.Wood,
		Size: widget.WindowSize(image.Pt(width, lipgloss.Height(content.Text)+1)),
	}
	return window.Draw(palette, content)
}

const widthOfIntroduction = 60

func (p *picker) update(message tea.Msg) response {
	key, pressed := message.(tea.KeyPressMsg)
	if !pressed {
		return response{overlay: p}
	}
	if rows, vertical := rowsOf(key.String()); vertical {
		p.cursor.MoveBy(rows, len(p.options))
		return response{overlay: p, effect: p.look()}
	}
	switch key.String() {
	case "esc":
		return response{effect: p.cancel}
	case "enter", "space":
		return p.choose(p.cursor.Position())
	}
	return response{overlay: p}
}

func (p *picker) click(target widget.Target) response {
	switch target.ID {
	case pickerList:
		return p.choose(target.Index)
	case widget.CloseButton:
		return response{effect: p.cancel}
	}
	return response{overlay: p}
}

func (p *picker) look() tea.Cmd {
	if p.preview == nil {
		return nil
	}
	return p.preview(p.cursor.Position())
}
