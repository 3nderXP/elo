package tui

import (
	"cmp"
	"image"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	actionList = "actions"
	addonTable = "addons"

	removeAddonButton = "remove-addon"
	adoptButton       = "adopt"
	restoreAddon      = "restore-addon"
	pinButton         = "pin"

	// A smaller window shows one area at a time.
	widthForAreas  = 70
	heightForAreas = 16

	// A larger one has the selected addon beside the list, and not below it.
	widthForColumns = 128

	factsHeight       = 9
	detailsHeight     = 12
	installedIcon     = 5 // rows; modpacks have many addons
	sideWidth         = 36
	addonDetailsWidth = 44
)

// Areas of the window of an instance that take the focus.
const (
	actionsArea = iota
	addonsArea
	// relationsArea only takes the focus while the tree is visible.
	relationsArea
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

	order       sorter[addon.Installed]
	preferences func() settings.Preferences

	related related
	branch  widget.Cursor
	hasTree bool
	// rooted is the addon of the tree that the cursor is in.
	rooted addon.File
	// waits is true while there is no Minecraft to play with.
	waits bool
}

type action struct {
	symbol string
	label  string
	tip    string
	choose func() response
}

func newInstancePanel(text i18n.Messages, run operations, icons *icons, preferences func() settings.Preferences) *instancePanel {
	panel := &instancePanel{text: text, run: run, icons: icons, order: addonSorter(text.Sorting), preferences: preferences}
	panel.order.use(preferences().AddonOrder)
	return panel
}

// reorder starts at the top, where the user sees what comes first.
func (p *instancePanel) reorder() response {
	p.opened.addons = p.order.sort(p.opened.addons)
	p.selectAddon(0)
	chosen := p.preferences()
	chosen.AddonOrder = p.order.id()
	return prefer(chosen)
}

func (p *instancePanel) show(data loaded) {
	if data.opened.Name != p.opened.Name {
		p.area, p.actions, p.addons, p.button = actionsArea, widget.Cursor{}, widget.Cursor{}, 0
	}
	selected, _ := p.selected()
	action := p.labelOfAction()
	p.opened, p.waits = data.opened, data.waitsForMinecraft
	p.opened.addons = p.order.sort(data.opened.addons)
	p.keepAction(action)
	row := slices.IndexFunc(p.opened.addons, func(found addon.Installed) bool { return found.File == selected.File })
	if row >= 0 {
		p.addons.MoveTo(row, len(p.opened.addons))
	}
	p.moveAddons(0)
}

func (p *instancePanel) labelOfAction() string {
	actions := p.actionsOfInstance()
	if p.actions.Position() >= len(actions) {
		return ""
	}
	return actions[p.actions.Position()].label
}

// keepAction follows an action that changed its position. When it is gone, another one must
// not be under a key that the user presses again, so the focus goes to the first.
func (p *instancePanel) keepAction(label string) {
	actions := p.actionsOfInstance()
	position := slices.IndexFunc(actions, func(offered action) bool { return offered.label == label })
	if label != "" {
		p.actions.MoveTo(position, len(actions))
	}
}

// clear makes sure that nothing acts on the last instance while another loads.
func (p *instancePanel) clear() { p.opened = openedInstance{} }

func (p *instancePanel) focus(area int) {
	if area == relationsArea && !p.hasTree {
		area = addonsArea
	}
	p.area = area
}

func (p *instancePanel) areas() (focused, total int) {
	if p.hasTree {
		return p.area, instanceAreas
	}
	return p.area, relationsArea
}

func (p *instancePanel) tip() tip {
	tips := p.text.Tips
	if p.area == actionsArea {
		if actions := p.actionsOfInstance(); len(actions) > 0 {
			chosen := actions[p.actions.Position()]
			return tip{title: chosen.label, text: chosen.tip}
		}
		return tip{}
	}
	if p.area == relationsArea {
		return tip{title: p.text.Workshop.Relations, text: tips.Relations}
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
	change := action{activateSymbol, text.Interface.Activate, tips.Activate, operation(p.run.activate(name))}
	if p.opened.Active {
		change = action{deactivateSymbol, text.Interface.Deactivate, tips.Deactivate, operation(p.run.deactivate)}
	}
	actions := []action{{playSymbol, text.Interface.Play, tips.Play, operation(p.run.play(name))}, change}
	if p.waits {
		actions = []action{{folderSymbol, text.Folders.Choose, text.Folders.WaitingPurpose, operation(p.run.changeFolder)}}
	}
	actions = append(actions, []action{
		{createSymbol, text.Workshop.AddAddons, "", func() response { return response{effect: browse(browseRequested{target: name})} }},
		{fileSymbol, text.Workshop.AddModpackFile, tips.AddModpackFile, func() response { return response{overlay: newPackFileForm(text, p.run, name)} }},
	}...)
	actions = append(actions, p.actionsOfAddons()...)
	return append(actions, []action{
		{repeatSymbol, text.Workshop.ChangeVersion, tips.ChangeVersion, func() response {
			return response{overlay: newVersionForm(text, p.run, p.opened.Instance)}
		}},
		{pictureSymbol, text.Workshop.ChangeIcon, "", p.changeIcon},
		{copySymbol, text.Replicas.Duplicate, tips.Duplicate, func() response { return response{overlay: newDuplicateForm(text, p.run, name)} }},
		{exportSymbol, text.Exports.Export, tips.Export, func() response { return response{overlay: newExportPicker(text, p.run, p.opened.Instance)} }},
		{closeSymbol, text.Interface.RemoveInstance, "", operation(p.run.remove(name))},
	}...)
}

// actionsOfAddons are only the ones that have something to work with.
func (p *instancePanel) actionsOfAddons() []action {
	text, tips, name := p.text.Workshop, p.text.Tips, p.opened.Name
	isIn := func(states ...addon.State) bool {
		return slices.ContainsFunc(p.opened.addons, func(installed addon.Installed) bool { return slices.Contains(states, installed.State) })
	}
	operation := func(work tea.Cmd) func() response {
		return func() response { return response{operation: work} }
	}
	var actions []action
	if isIn(addon.Managed) {
		actions = append(actions, action{repeatSymbol, text.UpdateAddons, tips.UpdateAddons, operation(p.run.findUpdates(name))})
	}
	if p.opened.modpack.Modpack != "" {
		actions = append(actions, action{packSymbol, text.UpdateModpack, tips.UpdateModpack, p.updateModpack})
	}
	if len(p.opened.addons) > 0 {
		actions = append(actions, action{searchSymbol, text.CheckProblems, tips.CheckProblems, operation(p.run.check(name))})
	}
	if isIn(addon.External) {
		actions = append(actions, action{acceptSymbol, text.Recognize, tips.Recognize, operation(p.run.recognize(name))})
	}
	if len(p.opened.addons) > 0 {
		actions = append(actions, action{cleanSymbol, text.CleanUp, tips.CleanUp, operation(p.run.cleanUp(name))})
	}
	if p.opened.canUndo {
		actions = append(actions, action{restoreSymbol, text.UndoLast, tips.UndoLast, operation(p.run.undo(name))})
	}
	return actions
}

// updateModpack asks for a file when the modpack did not come from a provider.
func (p *instancePanel) updateModpack() response {
	name := p.opened.Name
	if !modpack.IsFromProvider(p.opened.modpack) {
		return response{overlay: newPackUpdateForm(p.text, p.run, name)}
	}
	return response{operation: p.run.updatePack(modpack.UpdateOrder{Instance: name})}
}

// changeIcon asks what to do only when there is something to undo.
func (p *instancePanel) changeIcon() response {
	text, name := p.text, p.opened.Name
	another := response{overlay: newIconForm(text, p.run, name)}
	if p.opened.iconChosenAt.IsZero() {
		return another
	}
	options := []string{text.Workshop.AnotherImage, text.Workshop.DefaultIcon}
	return response{overlay: newPicker(text.Workshop.ChangeIcon, options, 0, func(position int) response {
		if position == 0 {
			return another
		}
		return response{operation: p.run.removeIcon(name)}
	})}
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
	remove := widget.Button{ID: removeAddonButton, Symbol: closeSymbol, Label: p.text.Interface.Remove}
	if selected.State == addon.External {
		return []widget.Button{{ID: adoptButton, Symbol: acceptSymbol, Label: p.text.Workshop.Adopt}, remove}
	}
	if selected.State == addon.Missing && !selected.Key.IsLocal() {
		return []widget.Button{{ID: restoreAddon, Symbol: repeatSymbol, Label: p.text.Workshop.DownloadAgain}, remove}
	}
	if selected.State == addon.Managed && !selected.Key.IsLocal() {
		pin := widget.Button{ID: pinButton, Symbol: pinSymbol, Label: p.text.Workshop.Pin}
		if selected.IsPinned {
			pin.Label = p.text.Workshop.Unpin
		}
		return []widget.Button{pin, remove}
	}
	return []widget.Button{remove}
}

func (p *instancePanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	if size.X < widthForAreas || size.Y < heightForAreas {
		return p.drawOneArea(palette, size, focused)
	}
	const gap = 1
	side := p.drawSide(palette, image.Pt(sideWidth, size.Y), focused)
	right := size.X - sideWidth - gap
	if size.X >= widthForColumns {
		return widget.Row(gap, side,
			p.drawAddons(palette, image.Pt(right-addonDetailsWidth-gap, size.Y), focused),
			p.drawSelected(palette, image.Pt(addonDetailsWidth, size.Y), focused),
		)
	}
	details := min(detailsHeight, size.Y/2)
	return widget.Row(gap, side, widget.Stack(
		p.drawAddons(palette, image.Pt(right, size.Y-details), focused),
		p.drawSelected(palette, image.Pt(right, details), focused),
	))
}

// drawSide has the instance above what can be done with it. The icon takes what is left.
func (p *instancePanel) drawSide(palette theme.Palette, size image.Point, focused bool) widget.Block {
	const border, gap = 2, 1
	const leastFacts = 5
	actions := min(len(p.actionsOfInstance())+border, max(size.Y/2, size.Y-factsHeight))
	inside := widget.Area{Size: image.Pt(size.X, size.Y-actions)}.ContentSize()
	facts := factsHeight
	if icon, fits := p.icons.largest(image.Pt(inside.X, inside.Y-factsHeight+border-gap)); fits {
		facts += icon.Y + gap
	}
	facts = min(facts, max(leastFacts, size.Y-actions))
	return widget.Stack(
		p.drawFacts(palette, image.Pt(size.X, facts)),
		p.drawActions(palette, image.Pt(size.X, size.Y-facts), focused),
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
	area := widget.Area{Title: cmp.Or(p.opened.modpack.Modpack, p.text.Workshop.About), Size: size}
	space := area.ContentSize()
	content := factsOf(p.opened.listedInstance, p.text, palette, space.X)
	const gap = 1
	if icon, fits := p.icons.largest(image.Pt(space.X, space.Y-lipgloss.Height(content.Text)-gap)); fits {
		portrait := p.icons.draw(palette, portraitOf(p.opened.Instance), icon)
		content = widget.Stack(widget.Centered(space.X, portrait), widget.Text(""), content)
	}
	return area.Draw(palette, content)
}

func (p *instancePanel) drawActions(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focused = focused && p.area == actionsArea
	area := widget.Area{ID: areaTarget, Index: actionsArea, Title: p.text.Workshop.Actions, Size: size, Focused: focused}
	actions := p.actionsOfInstance()
	list := widget.List{ID: actionList, Cursor: &p.actions}
	for _, action := range actions {
		list.Items = append(list.Items, widget.Item{Title: action.symbol + " " + action.label, HasTip: action.tip != ""})
	}
	return area.Draw(palette, list.Draw(palette, area.ContentSize(), focused))
}

func (p *instancePanel) drawAddons(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focused = focused && p.area == addonsArea
	title := p.text.Workshop.Addons(len(p.opened.addons))
	area := widget.Area{ID: areaTarget, Index: addonsArea, Title: title, Size: size, Focused: focused, Corner: p.order.corner()}
	space := area.ContentSize()
	if p.opened.problem != nil {
		problem := explain.Error(p.opened.problem, p.text)
		return area.Draw(palette, widget.Text(lipgloss.NewStyle().Foreground(palette.Alert).Width(space.X).Render(problem)))
	}
	if len(p.opened.addons) == 0 {
		return area.Draw(palette, widget.Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(space.X).Render(p.text.Workshop.NoAddons)))
	}
	if cards, fits := p.icons.cards(addonTable, space.Y, installedIcon); fits {
		return area.Draw(palette, p.drawCards(palette, cards, space, focused))
	}
	columns := p.text.Addons
	table := widget.Table{ID: addonTable, Columns: []string{columns.NameColumn, columns.VersionColumn, columns.StateColumn}}
	for _, installed := range p.opened.addons {
		table.Rows = append(table.Rows, []string{
			installed.Name, cmp.Or(installed.ReleaseNumber, "-"), explain.InstalledState(installed, columns),
		})
	}
	table.Cursor = &p.addons
	return area.Draw(palette, table.Draw(palette, space, focused))
}

func (p *instancePanel) drawCards(palette theme.Palette, cards widget.Cards, size image.Point, focused bool) widget.Block {
	cards.Cursor = &p.addons
	for _, installed := range p.opened.addons {
		cards.Items = append(cards.Items, widget.Card{
			Picture: p.icons.picture(palette, portrait{key: installed.Key, kind: installed.File.Type}, cards.Picture),
			Title:   installed.Name,
			Detail:  p.warning(installed),
			Text:    cmp.Or(installed.ReleaseNumber, "-") + "\n" + kindName(installed.File.Type, p.text),
		})
	}
	return cards.Draw(palette, size, focused)
}

// warning leaves out the state of most addons, so that the others stand out.
func (p *instancePanel) warning(installed addon.Installed) string {
	if installed.State == addon.Managed && !installed.IsPinned {
		return ""
	}
	return explain.InstalledState(installed, p.text.Addons)
}

func (p *instancePanel) drawSelected(palette theme.Palette, size image.Point, focused bool) widget.Block {
	selected, found := p.selected()
	isInTree := focused && p.area == relationsArea
	area := widget.Area{ID: areaTarget, Index: relationsArea, Title: cmp.Or(selected.Name, p.text.Workshop.Selected), Size: size, Focused: isInTree}
	if !found {
		return area.Draw(palette, widget.Text(""))
	}
	focusedButton := -1
	if focused && p.area == addonsArea {
		focusedButton = p.button
	}
	space := area.ContentSize()
	buttons := actionButtons(palette, shapeForTools(size.Y), space.X, focusedButton, p.buttons()...)
	free := image.Pt(space.X, space.Y-lipgloss.Height(buttons.Text))
	described, hasTree := p.describeWithTree(palette, selected, free, isInTree)
	if !hasTree {
		described = p.describe(palette, selected, free)
	}
	p.hasTree = hasTree
	p.focus(p.area)
	return area.Draw(palette, aboveButtons(described, buttons, space.Y))
}

// describe puts the icon above the text or beside it, where it can be larger.
func (p *instancePanel) describe(palette theme.Palette, selected addon.Installed, space image.Point) widget.Block {
	subject, reason := portrait{key: selected.Key, kind: selected.File.Type}, p.reason(selected)
	text := p.describeInWords(palette, selected, space.X, reason)
	const gap, side = 1, 2
	above, _ := p.icons.largest(image.Pt(space.X, space.Y-lipgloss.Height(text.Text)-gap))
	beside, _ := p.icons.largest(image.Pt(space.X/3, space.Y-gap))
	if above.Y+beside.Y == 0 {
		return text
	}
	if above.Y >= beside.Y {
		return widget.Stack(widget.Centered(space.X, p.icons.draw(palette, subject, above)), widget.Text(""), text)
	}
	return widget.Row(side, p.icons.draw(palette, subject, beside), p.describeInWords(palette, selected, space.X-beside.X-side, reason))
}

func (p *instancePanel) describeInWords(palette theme.Palette, selected addon.Installed, width int, reason string) widget.Block {
	labels := p.text.Workshop
	facts := widget.Facts{
		{Label: p.text.Settings.VersionLabel, Value: cmp.Or(selected.ReleaseNumber, "-")},
		{Label: p.text.Interface.SituationLabel, Value: explain.InstalledState(selected, p.text.Addons)},
		{Label: labels.FileLabel, Value: p.fileOf(selected)},
	}
	return widget.Stack(facts.Draw(palette, width), widget.Text(lipgloss.NewStyle().Foreground(palette.Muted).Width(width).Render(reason)))
}

func (p *instancePanel) fileOf(selected addon.Installed) string {
	if selected.State == addon.Missing {
		return selected.File.String()
	}
	return p.text.Replicas.Size(selected.Size) + " · " + selected.File.String()
}

// reason tells why an addon is there, which matters before removing it.
func (p *instancePanel) reason(selected addon.Installed) string {
	var users []string
	for _, user := range p.usersOf(selected.File) {
		users = append(users, p.addonIn(user).Name)
	}
	if len(users) > 0 {
		return p.text.Workshop.NeededBy(strings.Join(users, ", "))
	}
	return p.origin(selected)
}

func (p *instancePanel) origin(selected addon.Installed) string {
	if selected.State == addon.External {
		return p.text.Workshop.AddedByHand
	}
	if selected.Origin == addon.Needed && p.related.needs != nil && len(p.usersOf(selected.File)) == 0 {
		return p.text.Workshop.NotNeeded
	}
	return map[addon.Origin]string{
		addon.Chosen:      p.text.Workshop.ChosenByYou,
		addon.FromModpack: p.text.Workshop.FromModpack,
		addon.Needed:      p.text.Workshop.CameWithAnother,
	}[selected.Origin]
}

func (p *instancePanel) press(key string) response {
	if key == "s" {
		return p.order.pick(p.reorder)
	}
	if p.area == relationsArea {
		return p.pressOnTree(key)
	}
	rows, vertical := rowsOf(key)
	if p.area == actionsArea {
		if vertical {
			p.actions.MoveBy(rows, len(p.actionsOfInstance()))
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
	button := p.button
	p.selectAddon(p.addons.Position() + rows)
	p.focusButton(button)
}

// selectAddon starts at the first branch of its tree, which is below a heading.
func (p *instancePanel) selectAddon(row int) {
	p.addons.MoveTo(row, len(p.opened.addons))
	p.focusButton(0)
	if selected, _ := p.selected(); selected.File != p.rooted {
		p.rooted, p.branch = selected.File, widget.Cursor{}
		p.branch.MoveTo(1, len(p.relationsOf(selected.File)))
	}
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
		p.actions.MoveTo(target.Index, len(p.actionsOfInstance()))
		return p.tip().open(p.text)
	case actionList:
		p.area = actionsArea
		p.actions.MoveTo(target.Index, len(p.actionsOfInstance()))
		return p.actionsOfInstance()[target.Index].choose()
	case addonTable:
		p.area = addonsArea
		p.selectAddon(target.Index)
		return response{}
	case relationTree:
		selected, _ := p.selected()
		p.openRelation(p.relationsOf(selected.File), target.Index)
		return response{}
	}
	p.area = addonsArea
	if target.ID == orderButton {
		return p.order.pick(p.reorder)
	}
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
	case pinButton:
		return response{operation: p.run.pin(name, selected)}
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
	// browseRequested opens the search. Without a kind, it keeps the last one.
	browseRequested struct {
		target instance.Name
		kind   addon.Type
	}
)

func openInstance(name instance.Name) tea.Cmd {
	return func() tea.Msg { return instanceChosen{name: name} }
}

func browse(wanted browseRequested) tea.Cmd {
	return func() tea.Msg { return wanted }
}
