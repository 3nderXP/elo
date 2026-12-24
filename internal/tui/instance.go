package tui

import (
	"cmp"
	"image"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	actionList = "actions"
	addonTable = "addons"

	removeAddonButton = "remove-addon"
	adoptButton       = "adopt"
	restoreAddon      = "restore-addon"

	// A smaller window shows one area at a time.
	widthForAreas  = 70
	heightForAreas = 16

	factsHeight   = 10
	detailsHeight = 10
	heightForIcon = 25
	sideWidth     = 33
)

// Areas of the window of an instance that take the focus.
const (
	actionsArea = iota
	addonsArea
	instanceAreas
)

// instancePanel shows one instance: its data, what can be done with it, its addons,
// and the selected addon.
type instancePanel struct {
	text    i18n.Messages
	run     operations
	icons   *icons
	opened  openedInstance
	area    int
	actions widget.Cursor
	addons  widget.Cursor
	button  int
}

type action struct {
	label  string
	tip    string
	choose func() response
}

func newInstancePanel(text i18n.Messages, run operations, icons *icons) *instancePanel {
	return &instancePanel{text: text, run: run, icons: icons}
}

func (p *instancePanel) show(data loaded) {
	if data.opened.Name != p.opened.Name {
		p.area, p.actions, p.addons, p.button = actionsArea, widget.Cursor{}, widget.Cursor{}, 0
	}
	selected, _ := p.selected()
	p.opened = data.opened
	row := slices.IndexFunc(p.opened.addons, func(found addon.Installed) bool { return found.File == selected.File })
	if row >= 0 {
		p.addons.MoveTo(row, len(p.opened.addons), len(p.opened.addons))
	}
	p.moveAddons(0)
}

// clear makes sure that nothing acts on the last instance while another loads.
func (p *instancePanel) clear() { p.opened = openedInstance{} }

func (p *instancePanel) focus(area int) { p.area = area }

func (p *instancePanel) areas() (focused, total int) { return p.area, instanceAreas }

func (p *instancePanel) tip() tip {
	tips := p.text.Tips
	if p.area == actionsArea {
		if actions := p.actionsOfInstance(); len(actions) > 0 {
			chosen := actions[p.actions.Position()]
			return tip{title: chosen.label, text: chosen.tip}
		}
		return tip{}
	}
	return tip{title: p.text.Interface.Addons, text: tips.AddonStates}
}

func (p *instancePanel) actionsOfInstance() []action {
	text, tips, name := p.text, p.text.Tips, p.opened.Name
	if name == "" {
		return nil
	}
	operation := func(work tea.Cmd) func() response {
		return func() response { return response{operation: work} }
	}
	first := action{text.Interface.Activate, tips.Activate, operation(p.run.activate(name))}
	if p.opened.Active {
		first = action{text.Interface.Deactivate, tips.Deactivate, operation(p.run.deactivate)}
	}
	return []action{
		first,
		{text.Workshop.AddAddons, tips.AddAddons, func() response { return response{effect: browse(name)} }},
		{text.Workshop.AddModpackFile, tips.AddModpackFile, func() response { return response{overlay: newPackFileForm(text, p.run, name)} }},
		{text.Workshop.ChangeVersion, tips.ChangeVersion, func() response {
			return response{overlay: newVersionForm(text, p.run, p.opened.Instance)}
		}},
		{text.Workshop.CleanUp, tips.CleanUp, operation(p.run.cleanUp(name))},
		{text.Interface.RemoveInstance, tips.RemoveInstance, operation(p.run.remove(name))},
	}
}

func (p *instancePanel) selected() (addon.Installed, bool) {
	if len(p.opened.addons) == 0 {
		return addon.Installed{}, false
	}
	return p.opened.addons[p.addons.Position()], true
}

func (p *instancePanel) buttons() []widget.Button {
	selected, found := p.selected()
	if !found {
		return nil
	}
	remove := widget.Button{ID: removeAddonButton, Label: p.text.Interface.Remove}
	if selected.State == addon.External {
		return []widget.Button{{ID: adoptButton, Label: p.text.Workshop.Adopt}, remove}
	}
	if selected.State == addon.Missing && !selected.Key.IsLocal() {
		return []widget.Button{{ID: restoreAddon, Label: p.text.Workshop.DownloadAgain}, remove}
	}
	return []widget.Button{remove}
}

func (p *instancePanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	if size.X < widthForAreas || size.Y < heightForAreas {
		return p.drawOneArea(palette, size, focused)
	}
	const gap = 1
	right := size.X - sideWidth - gap
	facts := factsHeight
	if p.icons.areShown() && size.Y >= heightForIcon {
		facts += largeIcon.Y + 1
	}
	return widget.Row(gap,
		widget.Stack(
			p.drawFacts(palette, image.Pt(sideWidth, facts)),
			p.drawActions(palette, image.Pt(sideWidth, size.Y-facts), focused),
		),
		widget.Stack(
			p.drawAddons(palette, image.Pt(right, size.Y-detailsHeight), focused),
			p.drawSelected(palette, image.Pt(right, detailsHeight), focused),
		),
	)
}

func (p *instancePanel) drawOneArea(palette theme.Palette, size image.Point, focused bool) widget.Block {
	if p.area == actionsArea {
		return p.drawActions(palette, size, focused)
	}
	const shortDetails = 5
	return widget.Stack(
		p.drawAddons(palette, image.Pt(size.X, size.Y-shortDetails), focused),
		p.drawSelected(palette, image.Pt(size.X, shortDetails), focused),
	)
}

func (p *instancePanel) drawFacts(palette theme.Palette, size image.Point) widget.Block {
	text, opened := p.text.Interface, p.opened
	area := widget.Area{Title: p.text.Workshop.About, Size: size}
	situation := text.Inactive
	if opened.Active {
		situation = "● " + text.Active
	}
	facts := widget.Facts{
		{Label: text.SituationLabel, Value: situation},
		{Label: text.VersionLabel, Value: string(cmp.Or(opened.MinecraftVersion, "-"))},
		{Label: text.LoaderLabel, Value: string(cmp.Or(opened.Loader, "-"))},
		{Label: p.text.Modpacks.PackLabel, Value: cmp.Or(opened.modpack, "-")},
		{Label: text.ModsLabel, Value: strconv.Itoa(opened.contents.Mods)},
		{Label: text.ResourcePacksLabel, Value: strconv.Itoa(opened.contents.ResourcePacks)},
		{Label: text.ShadersLabel, Value: strconv.Itoa(opened.contents.Shaders)},
		{Label: text.WorldsLabel, Value: strconv.Itoa(opened.contents.Worlds)},
	}
	content := facts.Draw(palette, area.ContentSize().X)
	if size.Y > factsHeight {
		portrait := p.icons.draw(palette, portraitOf(opened.Instance), largeIcon)
		content = widget.Stack(widget.Centered(area.ContentSize().X, portrait), widget.Text(""), content)
	}
	return area.Draw(palette, content)
}

func (p *instancePanel) drawActions(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focused = focused && p.area == actionsArea
	area := widget.Area{ID: areaTarget, Index: actionsArea, Title: p.text.Workshop.Actions, Size: size, Focused: focused}
	actions := p.actionsOfInstance()
	list := widget.List{ID: actionList}
	for _, action := range actions {
		list.Items = append(list.Items, widget.Item{Title: action.label, HasTip: true})
	}
	p.actions.MoveTo(p.actions.Position(), len(actions), area.ContentSize().Y)
	list.Cursor = p.actions
	return area.Draw(palette, list.Draw(palette, area.ContentSize(), focused))
}

func (p *instancePanel) drawAddons(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focused = focused && p.area == addonsArea
	title := p.text.Workshop.Addons(len(p.opened.addons))
	area := widget.Area{ID: areaTarget, Index: addonsArea, Title: title, Size: size, Focused: focused}
	space := area.ContentSize()
	if p.opened.problem != nil {
		problem := explain.Error(p.opened.problem, p.text)
		return area.Draw(palette, widget.Text(lipgloss.NewStyle().Foreground(palette.Alert).Width(space.X).Render(problem)))
	}
	if len(p.opened.addons) == 0 {
		return area.Draw(palette, widget.Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(space.X).Render(p.text.Workshop.NoAddons)))
	}
	// Modpacks have many addons, so the small icon is better here at any size.
	if cards, _, fits := p.icons.cards(addonTable, space.Y, smallIcon); fits {
		return area.Draw(palette, p.drawCards(palette, cards, space, focused))
	}
	columns := p.text.Addons
	table := widget.Table{ID: addonTable, Columns: []string{columns.NameColumn, columns.VersionColumn, columns.StateColumn}}
	for _, installed := range p.opened.addons {
		table.Rows = append(table.Rows, []string{
			installed.Name, cmp.Or(installed.ReleaseNumber, "-"), explain.AddonState(installed.State, columns),
		})
	}
	p.addons.MoveTo(p.addons.Position(), len(table.Rows), table.VisibleRows(space.Y))
	table.Cursor = p.addons
	return area.Draw(palette, table.Draw(palette, space, focused))
}

func (p *instancePanel) drawCards(palette theme.Palette, cards widget.Cards, size image.Point, focused bool) widget.Block {
	p.addons.MoveTo(p.addons.Position(), len(p.opened.addons), cards.VisibleRows(size.Y))
	cards.Cursor = p.addons
	for _, installed := range p.opened.addons {
		cards.Items = append(cards.Items, widget.Card{
			Picture: p.icons.draw(palette, portrait{key: installed.Key, kind: installed.File.Type}, smallIcon).Text,
			Title:   installed.Name,
			Detail:  explain.AddonState(installed.State, p.text.Addons),
			Text:    cmp.Or(installed.ReleaseNumber, "-"),
		})
	}
	return cards.Draw(palette, size, focused)
}

func (p *instancePanel) drawSelected(palette theme.Palette, size image.Point, focused bool) widget.Block {
	selected, found := p.selected()
	area := widget.Area{Title: cmp.Or(selected.Name, p.text.Workshop.Selected), Size: size}
	if !found {
		return area.Draw(palette, widget.Text(""))
	}
	focusedButton := -1
	if focused && p.area == addonsArea {
		focusedButton = p.button
	}
	facts := widget.Facts{
		{Label: p.text.Workshop.FileLabel, Value: selected.File.String()},
		{Label: p.text.Workshop.SourceLabel, Value: cmp.Or(string(selected.Key), "-")},
		{Label: p.text.Workshop.ReasonLabel, Value: p.reason(selected)},
	}
	buttons := widget.Buttons(palette, widget.ShapeFor(size.Y), focusedButton, p.buttons()...)
	content := facts.Draw(palette, area.ContentSize().X)
	if p.icons.areShown() && size.Y >= detailsHeight {
		const gap = 2
		portrait := p.icons.draw(palette, portrait{key: selected.Key, kind: selected.File.Type}, mediumIcon)
		content = widget.Row(gap, portrait, facts.Draw(palette, area.ContentSize().X-mediumIcon.X-gap))
	}
	return area.Draw(palette, aboveButtons(content, buttons, area.ContentSize().Y))
}

// reason tells why an addon is there, which matters before removing it.
func (p *instancePanel) reason(selected addon.Installed) string {
	if selected.State == addon.External {
		return p.text.Workshop.AddedByHand
	}
	var dependents []string
	for _, other := range p.opened.addons {
		if slices.Contains(other.Dependencies, selected.Key) {
			dependents = append(dependents, other.Name)
		}
	}
	if len(dependents) > 0 {
		return p.text.Workshop.NeededBy(strings.Join(dependents, ", "))
	}
	if selected.IsDependency {
		return p.text.Workshop.NotNeeded
	}
	return p.text.Workshop.ChosenByYou
}

func (p *instancePanel) press(key string) response {
	rows, vertical := rowsOf(key)
	if p.area == actionsArea {
		if vertical {
			p.actions.MoveBy(rows, len(p.actionsOfInstance()), len(p.actionsOfInstance()))
		}
		if actions := p.actionsOfInstance(); key == "enter" && len(actions) > 0 {
			return actions[p.actions.Position()].choose()
		}
		return response{}
	}
	if vertical {
		p.moveAddons(rows)
	}
	return p.pressOnAddon(key)
}

func (p *instancePanel) pressOnAddon(key string) response {
	switch key {
	case "left":
		p.focusButton(p.button - 1)
	case "right":
		p.focusButton(p.button + 1)
	case "enter":
		if buttons := p.buttons(); len(buttons) > 0 {
			return p.choose(buttons[p.button].ID)
		}
	case "delete":
		return p.choose(removeAddonButton)
	}
	return response{}
}

func (p *instancePanel) moveAddons(rows int) {
	p.addons.MoveBy(rows, len(p.opened.addons), len(p.opened.addons))
	p.focusButton(p.button)
}

func (p *instancePanel) focusButton(position int) {
	p.button = max(0, min(position, len(p.buttons())-1))
}

func (p *instancePanel) click(target widget.Target) response {
	switch target.ID {
	case areaTarget:
		p.focus(target.Index)
		return response{}
	case widget.RowTip:
		p.focus(actionsArea)
		p.actions.MoveTo(target.Index, len(p.actionsOfInstance()), len(p.actionsOfInstance()))
		return p.tip().open(p.text)
	case actionList:
		p.area = actionsArea
		p.actions.MoveTo(target.Index, len(p.actionsOfInstance()), len(p.actionsOfInstance()))
		return p.actionsOfInstance()[target.Index].choose()
	case addonTable:
		p.area = addonsArea
		p.addons.MoveTo(target.Index, len(p.opened.addons), len(p.opened.addons))
		p.focusButton(0)
		return response{}
	}
	p.area = addonsArea
	return p.choose(target.ID)
}

func (p *instancePanel) choose(button string) response {
	selected, found := p.selected()
	if !found {
		return response{}
	}
	name := p.opened.Name
	switch button {
	case removeAddonButton:
		return response{operation: p.run.removeAddon(name, selected)}
	case adoptButton:
		return response{operation: p.run.adopt(name, selected.File)}
	case restoreAddon:
		return installOrAsk(p.text, p.run, addon.Order{Instance: name, Addon: selected.Slug}, selected.File.Type)
	}
	return response{}
}

// installOrAsk asks for what Elo cannot guess about a shader.
func installOrAsk(text i18n.Messages, run operations, order addon.Order, kind addon.Type) response {
	if kind == addon.Shader {
		return response{overlay: newShaderForm(text, run, order)}
	}
	return response{operation: run.install(order)}
}

type (
	instanceChosen struct{ name instance.Name }
	// browseRequested opens the search. Without an instance, the active one is used.
	browseRequested struct{ target instance.Name }
)

func openInstance(name instance.Name) tea.Cmd {
	return func() tea.Msg { return instanceChosen{name: name} }
}

func browse(target instance.Name) tea.Cmd {
	return func() tea.Msg { return browseRequested{target: target} }
}
