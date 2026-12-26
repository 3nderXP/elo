package tui

import (
	"image"
	"slices"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// filesPage chooses what each instance has for itself beside the standard folders.
type filesPage struct {
	text   i18n.Messages
	run    operations
	files  []link.ExtraFile
	cursor widget.Cursor
	// empty explains why there are no files.
	empty string
}

func newFilesPage(text i18n.Messages, run operations) *filesPage {
	return &filesPage{text: text, run: run}
}

// show keeps the focus on the same file, because a choice may change its position.
func (p *filesPage) show(data loaded) {
	focused, hasFocus := p.focused()
	p.files, p.empty = data.files, p.text.Files.None
	if data.waitsForMinecraft {
		p.empty = p.text.Folders.WaitingPurpose
	}
	position := slices.IndexFunc(p.files, func(file link.ExtraFile) bool { return hasFocus && file.Path == focused.Path })
	p.cursor.MoveTo(max(0, position), len(p.files))
}

func (p *filesPage) focused() (file link.ExtraFile, found bool) {
	if p.cursor.Position() >= len(p.files) {
		return link.ExtraFile{}, false
	}
	return p.files[p.cursor.Position()], true
}

func (p *filesPage) tip() tip {
	return tip{title: p.text.Settings.Files, text: p.text.Tips.Files}
}

func (p *filesPage) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	if len(p.files) == 0 {
		return widget.Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(size.X).Render(p.empty))
	}
	options := widget.Options{Cursor: &p.cursor}
	for _, file := range p.files {
		value, purpose := p.describe(file.Ownership)
		options.Items = append(options.Items, widget.Option{Label: string(file.Path), Purpose: purpose, Value: value})
	}
	return options.Draw(palette, size, focused)
}

func (p *filesPage) describe(owner instance.Ownership) (value, purpose string) {
	text := p.text.Settings
	switch owner {
	case instance.Own:
		return text.Separate, text.SeparatePurpose
	case instance.Common:
		return text.Shared, text.SharedPurpose
	}
	return text.NotChosen, text.NotChosenPurpose
}

func (p *filesPage) press(key string) response {
	if rows, vertical := rowsOf(key); vertical {
		p.cursor.MoveBy(rows, len(p.files))
		return response{}
	}
	if slices.Contains([]string{"left", "right", "space", "enter"}, key) {
		return p.change()
	}
	return response{}
}

func (p *filesPage) change() response {
	file, found := p.focused()
	if !found {
		return response{}
	}
	return response{effect: p.run.chooseOwnership(file.Path, file.Ownership != instance.Own)}
}

func (p *filesPage) click(target widget.Target) response {
	changes := []string{widget.OptionPrevious, widget.OptionValue, widget.OptionNext}
	isChange := slices.Contains(changes, target.ID)
	if isChange || target.ID == widget.OptionRow {
		p.cursor.MoveTo(target.Index, len(p.files))
	}
	if isChange {
		return p.change()
	}
	return response{}
}
