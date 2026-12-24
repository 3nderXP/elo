package tui

import (
	"cmp"
	"image"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	instanceList = "instances"

	activateButton   = "activate"
	deactivateButton = "deactivate"
	createButton     = "create"
	openButton       = "open"
	importFileButton = "import-file"
	removeButton     = "remove"

	// Below this width there is space only for the list.
	widthForDetails = 54
	listWidth       = 30
	panelGap        = 3
)

// instancesPanel has the list on the left and, on the right, what the selected
// instance has. The buttons change with the selection.
type instancesPanel struct {
	text      i18n.Messages
	run       operations
	icons     *icons
	instances []listedInstance
	problem   string
	cursor    widget.Cursor
	button    int
}

func newInstancesPanel(text i18n.Messages, run operations, icons *icons) *instancesPanel {
	return &instancesPanel{text: text, run: run, icons: icons}
}

func (p *instancesPanel) show(data loaded) {
	selected := cmp.Or(data.selected, p.selected().Name)
	p.instances = data.instances
	p.problem = ""
	if data.libraryProblem != nil {
		p.problem = explain.Error(data.libraryProblem, p.text)
	}
	p.moveBy(0)
	p.selectInstance(selected)
	p.focusButton(p.button)
}

// selected returns the instance in the current row, or an empty one when there are
// no rows.
func (p *instancesPanel) selected() listedInstance {
	if len(p.instances) == 0 {
		return listedInstance{}
	}
	return p.instances[p.cursor.Position()]
}

// selectInstance follows an instance to its new row.
func (p *instancesPanel) selectInstance(name instance.Name) {
	row := slices.IndexFunc(p.instances, func(listed listedInstance) bool { return listed.Name == name })
	if row >= 0 {
		p.cursor.MoveTo(row, len(p.instances), len(p.instances))
	}
}

func (p *instancesPanel) buttons() []widget.Button {
	text := p.text.Interface
	create := widget.Button{ID: createButton, Label: text.Create}
	importFile := widget.Button{ID: importFileButton, Label: text.Import}
	if len(p.instances) == 0 {
		return []widget.Button{create, importFile}
	}
	first := widget.Button{ID: activateButton, Label: text.Activate}
	if p.selected().Active {
		first = widget.Button{ID: deactivateButton, Label: text.Deactivate}
	}
	return []widget.Button{first, {ID: openButton, Label: text.Open}, create, importFile, {ID: removeButton, Label: text.Remove}}
}

func (p *instancesPanel) tip() tip {
	tips := p.text.Tips
	return tipOfButton(p.buttons(), p.button, map[string]string{
		activateButton: tips.Activate, deactivateButton: tips.Deactivate, openButton: tips.Open,
		createButton: tips.Create, importFileButton: tips.Import, removeButton: tips.RemoveInstance,
	})
}

func (p *instancesPanel) focusButton(position int) {
	p.button = max(0, min(position, len(p.buttons())-1))
}

func (p *instancesPanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focusedButton := -1
	if focused {
		focusedButton = p.button
	}
	buttons := widget.Buttons(palette, widget.ShapeFor(size.Y), focusedButton, p.buttons()...)
	above := image.Pt(size.X, max(0, size.Y-lipgloss.Height(buttons.Text)-1))
	content := p.drawContent(palette, above, focused)
	content.Text = lipgloss.NewStyle().Height(above.Y).MaxHeight(max(1, above.Y)).Render(content.Text)
	return widget.Stack(content, widget.Text(""), buttons)
}

func (p *instancesPanel) drawContent(palette theme.Palette, size image.Point, focused bool) widget.Block {
	paragraph := lipgloss.NewStyle().Width(size.X)
	if p.problem != "" {
		return widget.Text(paragraph.Foreground(palette.Alert).Render(p.problem))
	}
	if len(p.instances) == 0 {
		return widget.Text(paragraph.Foreground(palette.Muted).Render(p.text.Interface.EmptyLibrary))
	}
	if size.X < widthForDetails {
		return p.drawList(palette, size, focused)
	}
	return widget.Row(panelGap,
		p.drawList(palette, image.Pt(listWidth, size.Y), focused),
		p.drawDetails(palette, size.X-listWidth-panelGap),
	)
}

func (p *instancesPanel) drawList(palette theme.Palette, size image.Point, focused bool) widget.Block {
	if cards, icon, fits := p.icons.cards(instanceList, size.Y, mediumIcon, smallIcon); fits {
		return p.drawCards(palette, cards, icon, size, focused)
	}
	// Only here is it known how many rows fit, so the scroll is settled here.
	p.cursor.MoveTo(p.cursor.Position(), len(p.instances), size.Y)
	list := widget.List{ID: instanceList, Cursor: p.cursor}
	for _, listed := range p.instances {
		marker := "  "
		if listed.Active {
			marker = "● "
		}
		list.Items = append(list.Items, widget.Item{Title: marker + string(listed.Name), Detail: string(listed.MinecraftVersion)})
	}
	return list.Draw(palette, size, focused)
}

func (p *instancesPanel) drawCards(palette theme.Palette, cards widget.Cards, icon, size image.Point, focused bool) widget.Block {
	p.cursor.MoveTo(p.cursor.Position(), len(p.instances), cards.VisibleRows(size.Y))
	cards.Cursor = p.cursor
	for _, listed := range p.instances {
		card := widget.Card{
			Picture: p.icons.draw(palette, portraitOf(listed.Instance), icon).Text,
			Title:   string(listed.Name),
			Text:    strings.TrimSpace(string(listed.MinecraftVersion) + " " + string(listed.Loader)),
		}
		if listed.Active {
			card.Detail = "●"
		}
		cards.Items = append(cards.Items, card)
	}
	return cards.Draw(palette, size, focused)
}

func (p *instancesPanel) drawDetails(palette theme.Palette, width int) widget.Block {
	selected, text := p.selected(), p.text.Interface
	status := lipgloss.NewStyle().Foreground(palette.Muted).Render(text.Inactive)
	if selected.Active {
		status = lipgloss.NewStyle().Foreground(palette.Accent).Render("● " + text.Active)
	}
	facts := widget.Facts{
		{Label: text.VersionLabel, Value: string(cmp.Or(selected.MinecraftVersion, "-"))},
		{Label: text.LoaderLabel, Value: string(cmp.Or(selected.Loader, "-"))},
		{Label: text.ModsLabel, Value: strconv.Itoa(selected.contents.Mods)},
		{Label: text.ResourcePacksLabel, Value: strconv.Itoa(selected.contents.ResourcePacks)},
		{Label: text.ShadersLabel, Value: strconv.Itoa(selected.contents.Shaders)},
		{Label: text.WorldsLabel, Value: strconv.Itoa(selected.contents.Worlds)},
	}
	name := lipgloss.NewStyle().Bold(true).MaxWidth(width).Render(string(selected.Name))
	heading := widget.Stack(widget.Text(name), widget.Text(status))
	if p.icons.areShown() {
		heading = widget.Row(2, p.icons.draw(palette, portraitOf(selected.Instance), mediumIcon), heading)
	}
	return widget.Stack(heading, widget.Text(""), facts.Draw(palette, width))
}

func (p *instancesPanel) press(key string) response {
	switch key {
	case "up":
		p.moveBy(-1)
	case "down":
		p.moveBy(1)
	case "left":
		p.focusButton(p.button - 1)
	case "right":
		p.focusButton(p.button + 1)
	case "enter":
		return p.choose(p.buttons()[p.button].ID)
	case "delete":
		return p.choose(removeButton)
	case "n":
		return p.choose(createButton)
	case "o":
		return p.choose(openButton)
	}
	return response{}
}

func (p *instancesPanel) moveBy(rows int) {
	p.cursor.MoveBy(rows, len(p.instances), len(p.instances))
}

func (p *instancesPanel) click(target widget.Target) response {
	if target.ID == instanceList {
		p.cursor.MoveTo(target.Index, len(p.instances), len(p.instances))
		return response{}
	}
	position := slices.IndexFunc(p.buttons(), func(button widget.Button) bool { return button.ID == target.ID })
	if position < 0 {
		return response{}
	}
	p.focusButton(position)
	return p.choose(target.ID)
}

// doubleClick opens an instance, as in any file manager.
func (p *instancesPanel) doubleClick(target widget.Target) response {
	if target.ID != instanceList {
		return response{}
	}
	p.cursor.MoveTo(target.Index, len(p.instances), len(p.instances))
	return p.choose(openButton)
}

func (p *instancesPanel) choose(button string) response {
	switch button {
	case createButton:
		return response{overlay: newInstanceForm(p.text, p.run)}
	case importFileButton:
		return response{overlay: newPackFileForm(p.text, p.run, "")}
	}
	selected := p.selected().Name
	if selected == "" {
		return response{}
	}
	switch button {
	case openButton:
		return response{effect: openInstance(selected)}
	case activateButton:
		return response{operation: p.run.activate(selected)}
	case deactivateButton:
		return response{operation: p.run.deactivate}
	case removeButton:
		return response{operation: p.run.remove(selected)}
	}
	return response{}
}
