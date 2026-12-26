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
	title   string
	options []string
	cursor  widget.Cursor
	choose  func(position int) response
	// preview shows an option before it is chosen, and is nil where only the name matters.
	preview func(position int) tea.Cmd
	// cancel undoes the previews.
	cancel tea.Cmd
}

func newPicker(title string, options []string, chosen int, choose func(position int) response) *picker {
	created := &picker{title: title, options: options, choose: choose}
	created.cursor.MoveTo(chosen, len(options))
	return created
}

// isScenic gives the place of the windows to the landscape.
func (p *picker) isScenic() bool { return p.preview != nil }

func (p *picker) draw(palette theme.Palette, size image.Point) widget.Block {
	list := widget.List{ID: pickerList, Cursor: &p.cursor}
	width := lipgloss.Width(p.title) + 10
	for _, option := range p.options {
		list.Items = append(list.Items, widget.Item{Title: option})
		width = max(width, lipgloss.Width(option)+4)
	}
	const margins = 2
	chrome := widget.WindowSize(image.Pt(0, margins))
	space := image.Pt(min(width, size.X-chrome.X), max(1, min(len(p.options), size.Y-chrome.Y)))
	window := widget.Window{
		Title: p.title, Focused: true, Controls: widget.OnlyClose, Material: widget.Wood,
		Size: widget.WindowSize(space.Add(image.Pt(0, margins))),
	}
	return window.Draw(palette, widget.Stack(widget.Text(""), list.Draw(palette, space, true)))
}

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
