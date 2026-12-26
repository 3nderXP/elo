package tui

import (
	"cmp"
	"image"
	"slices"
	"strconv"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	instanceList = "instances"

	playButton       = "play"
	activateButton   = "activate"
	deactivateButton = "deactivate"
	createButton     = "create"
	captureButton    = "capture"
	openButton       = "open"
	importFileButton = "import-file"
	removeButton     = "remove"
	findPackButton   = "find-pack"

	instanceDetailsWidth = 42
)

// Areas of the instances that take the focus.
const (
	toolsArea = iota
	libraryArea
	detailsArea
	libraryAreas
)

// instancesPanel is the library: the instances as tiles, what can be added to it above
// them, and the selected one beside them.
type instancesPanel struct {
	text      i18n.Messages
	run       operations
	icons     *icons
	instances []listedInstance
	problem   string
	cursor    widget.Cursor
	area      int
	tool      int
	button    int

	order       sorter[listedInstance]
	preferences func() settings.Preferences
	// waits is true while there is no Minecraft to play with.
	waits bool
}

func newInstancesPanel(text i18n.Messages, run operations, icons *icons, preferences func() settings.Preferences) *instancesPanel {
	panel := &instancesPanel{text: text, run: run, icons: icons, area: libraryArea, order: instanceSorter(text.Sorting), preferences: preferences}
	panel.order.use(preferences().InstanceOrder)
	return panel
}

func (p *instancesPanel) show(data loaded) {
	selected := cmp.Or(data.selected, p.selected().Name)
	p.instances = p.order.sort(data.instances)
	p.problem, p.waits = "", data.waitsForMinecraft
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

// reorder starts at the top, where the user sees what comes first.
func (p *instancesPanel) reorder() response {
	p.instances = p.order.sort(p.instances)
	p.cursor.MoveTo(0, len(p.instances))
	chosen := p.preferences()
	chosen.InstanceOrder = p.order.id()
	return prefer(chosen)
}

// selectInstance follows an instance to its new row.
func (p *instancesPanel) selectInstance(name instance.Name) {
	row := slices.IndexFunc(p.instances, func(listed listedInstance) bool { return listed.Name == name })
	if row >= 0 {
		p.cursor.MoveTo(row, len(p.instances))
	}
}

// tools do not depend on what is selected.
func (p *instancesPanel) tools() []widget.Button {
	text := p.text.Interface
	copying := widget.Button{ID: captureButton, Symbol: copySymbol, Label: p.text.Replicas.FromMinecraft}
	if p.waits {
		copying = widget.Button{ID: folderButton, Symbol: folderSymbol, Label: p.text.Folders.Choose}
	}
	return []widget.Button{
		{ID: createButton, Symbol: createSymbol, Label: text.Create},
		copying,
		{ID: findPackButton, Symbol: searchSymbol, Label: text.FindModpack},
		{ID: importFileButton, Symbol: fileSymbol, Label: text.Import},
	}
}

// buttons act on the selected instance.
func (p *instancesPanel) buttons() []widget.Button {
	if len(p.instances) == 0 {
		return nil
	}
	text := p.text.Interface
	always := []widget.Button{
		{ID: openButton, Symbol: openSymbol, Label: text.Open},
		{ID: removeButton, Symbol: closeSymbol, Label: text.RemoveInstance},
	}
	if p.waits {
		return append([]widget.Button{{ID: folderButton, Symbol: folderSymbol, Label: p.text.Folders.Choose}}, always...)
	}
	change := widget.Button{ID: activateButton, Symbol: activateSymbol, Label: text.Activate}
	if p.selected().Active {
		change = widget.Button{ID: deactivateButton, Symbol: deactivateSymbol, Label: text.Deactivate}
	}
	return append([]widget.Button{{ID: playButton, Symbol: playSymbol, Label: text.Play}, change}, always...)
}

func (p *instancesPanel) areas() (focused, total int) { return p.area, libraryAreas }

func (p *instancesPanel) focus(area int) { p.area = area }

func (p *instancesPanel) tip() tip {
	tips := p.text.Tips
	switch p.area {
	case toolsArea:
		return tipOfButton(p.tools(), p.tool, map[string]string{
			captureButton: tips.FromMinecraft, importFileButton: tips.Import, folderButton: p.text.Folders.WaitingPurpose,
		})
	case detailsArea:
		return tipOfButton(p.buttons(), p.button, map[string]string{
			playButton: tips.Play, activateButton: tips.Activate, deactivateButton: tips.Deactivate, folderButton: p.text.Folders.WaitingPurpose,
		})
	}
	return tip{}
}

func (p *instancesPanel) focusButton(position int) {
	p.button = max(0, min(position, len(p.buttons())-1))
}

func (p *instancesPanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	tools := p.drawTools(palette, size, focused)
	above := []widget.Block{tools, widget.Text("")}
	if shapeForTools(size.Y) == widget.Flat {
		above = above[:1]
	}
	below := image.Pt(size.X, max(0, size.Y-lipgloss.Height(widget.Stack(above...).Text)))
	return widget.Stack(append(above, p.drawLibrary(palette, below, focused))...)
}

func (p *instancesPanel) drawTools(palette theme.Palette, size image.Point, focused bool) widget.Block {
	position := -1
	if focused && p.area == toolsArea {
		position = p.tool
	}
	onlyNames, onlySymbols := p.tools(), p.tools()
	for i := range onlyNames {
		onlyNames[i].Symbol, onlySymbols[i].Label = "", ""
	}
	for _, tools := range [][]widget.Button{p.tools(), onlyNames} {
		block := widget.Buttons(palette, shapeForTools(size.Y), position, tools...)
		if lipgloss.Width(block.Text) <= size.X {
			return block
		}
	}
	return widget.Buttons(palette, shapeForTools(size.Y), position, onlySymbols...)
}

// shapeForTools leaves the height of a small window for the content.
func shapeForTools(height int) widget.Shape {
	const enough = 26
	if height < enough {
		return widget.Flat
	}
	return widget.Tall
}

func (p *instancesPanel) drawLibrary(palette theme.Palette, size image.Point, focused bool) widget.Block {
	if len(p.instances) == 0 || size.X < widthForAreas && p.area != detailsArea {
		return p.drawInstances(palette, size, focused)
	}
	if size.X < widthForAreas {
		return p.drawDetails(palette, size, focused)
	}
	const gap = 1
	details := min(instanceDetailsWidth, size.X/2)
	return widget.Row(gap,
		p.drawInstances(palette, image.Pt(size.X-details-gap, size.Y), focused),
		p.drawDetails(palette, image.Pt(details, size.Y), focused),
	)
}

func (p *instancesPanel) drawInstances(palette theme.Palette, size image.Point, focused bool) widget.Block {
	focused = focused && p.area == libraryArea
	area := widget.Area{
		ID: areaTarget, Index: libraryArea,
		Title: p.text.Interface.Library(len(p.instances)), Size: size, Focused: focused,
		Corner: p.order.corner(),
	}
	space := area.ContentSize()
	paragraph := lipgloss.NewStyle().Width(space.X)
	if p.problem != "" {
		return area.Draw(palette, widget.Text(paragraph.Foreground(palette.Alert).Render(p.problem)))
	}
	if len(p.instances) == 0 {
		return area.Draw(palette, widget.Text(paragraph.Foreground(palette.Muted).Render(p.invitation())))
	}
	if grid, fits := p.icons.grid(instanceList, make([]widget.Tile, len(p.instances)), space); fits {
		return area.Draw(palette, p.fill(palette, grid).Draw(palette, space, focused))
	}
	list := widget.List{ID: instanceList, Cursor: &p.cursor}
	for _, listed := range p.instances {
		list.Items = append(list.Items, widget.Item{Title: p.marked(listed) + string(listed.Name), Detail: string(listed.MinecraftVersion)})
	}
	return area.Draw(palette, list.Draw(palette, space, focused))
}

// invitation tells a new user how to start.
func (p *instancesPanel) invitation() string {
	if p.waits {
		return p.text.Folders.EmptyLibrary
	}
	return p.text.Interface.EmptyLibrary
}

func (p *instancesPanel) marked(listed listedInstance) string {
	if listed.Active {
		return activateSymbol + " "
	}
	return ""
}

func (p *instancesPanel) fill(palette theme.Palette, grid widget.Grid) widget.Grid {
	grid.Cursor = &p.cursor
	for i, listed := range p.instances {
		grid.Items[i] = widget.Tile{
			Picture: p.icons.picture(palette, portraitOf(listed.Instance), grid.Picture),
			Title:   p.marked(listed) + string(listed.Name),
			Detail:  targetOf(listed.Instance),
		}
	}
	return grid
}

// targetOf leaves out what is not known.
func targetOf(listed instance.Instance) string {
	version, loader := string(listed.MinecraftVersion), string(listed.Loader)
	if version == "" || version == unknownVersion {
		return loader
	}
	return version + " · " + loader
}

const unknownVersion = "unknown"

func (p *instancesPanel) drawDetails(palette theme.Palette, size image.Point, focused bool) widget.Block {
	selected := p.selected()
	focused = focused && p.area == detailsArea
	area := widget.Area{ID: areaTarget, Index: detailsArea, Title: string(selected.Name), Size: size, Focused: focused}
	space := area.ContentSize()
	position := -1
	if focused {
		position = p.button
	}
	facts := factsOf(selected, p.text, palette, space.X)
	shape := shapeForTools(size.Y)
	buttons := widget.Column(palette, shape, space.X, position, p.buttons()...)
	const gaps = 2
	left := image.Pt(space.X, space.Y-lipgloss.Height(buttons.Text)-lipgloss.Height(facts.Text)-gaps)
	content := facts
	if icon, fits := p.icons.largest(left); fits {
		picture := p.icons.draw(palette, portraitOf(selected.Instance), icon)
		content = widget.Stack(widget.Centered(space.X, picture), widget.Text(""), facts)
	}
	return area.Draw(palette, aboveButtons(content, buttons, space.Y))
}

// factsOf describes an instance in every window that shows one.
func factsOf(listed listedInstance, messages i18n.Messages, palette theme.Palette, width int) widget.Block {
	text := messages.Interface
	situation := lipgloss.NewStyle().Foreground(palette.Muted).Render(deactivateSymbol + " " + text.Inactive)
	if listed.Active {
		situation = lipgloss.NewStyle().Foreground(palette.Accent).Render(activateSymbol + " " + text.Active)
	}
	return widget.Facts{
		{Label: text.SituationLabel, Value: situation},
		{Label: text.VersionLabel, Value: string(cmp.Or(listed.MinecraftVersion, "-"))},
		{Label: text.LoaderLabel, Value: string(cmp.Or(listed.Loader, "-"))},
		{Label: text.ModsLabel, Value: strconv.Itoa(listed.contents.Mods)},
		{Label: text.ResourcePacksLabel, Value: strconv.Itoa(listed.contents.ResourcePacks)},
		{Label: text.ShadersLabel, Value: strconv.Itoa(listed.contents.Shaders)},
		{Label: text.WorldsLabel, Value: strconv.Itoa(listed.contents.Worlds)},
	}.Draw(palette, width)
}

func (p *instancesPanel) press(key string) response {
	shortcuts := map[string]string{"n": createButton, "p": playButton, "o": openButton, "a": p.switchButton(), "s": orderButton, "delete": removeButton}
	if button, found := shortcuts[key]; found {
		return p.choose(button)
	}
	switch p.area {
	case toolsArea:
		return p.pressOnTools(key)
	case detailsArea:
		return p.pressOnDetails(key)
	}
	switch key {
	case "left":
		p.moveBy(-1)
	case "right":
		p.moveBy(1)
	case "enter":
		return p.open()
	}
	if rows, vertical := rowsOf(key); vertical {
		p.cursor.MoveRows(rows, len(p.instances))
	}
	return response{}
}

// switchButton is what the button beside Play does at this moment.
func (p *instancesPanel) switchButton() string {
	if p.selected().Active {
		return deactivateButton
	}
	return activateButton
}

// open starts the library of a new user with its first instance.
func (p *instancesPanel) open() response {
	if len(p.instances) == 0 {
		return p.choose(createButton)
	}
	return p.choose(openButton)
}

func (p *instancesPanel) pressOnTools(key string) response {
	switch key {
	case "left":
		p.tool = max(0, p.tool-1)
	case "right":
		p.tool = min(len(p.tools())-1, p.tool+1)
	case "down":
		p.area = libraryArea
	case "enter":
		return p.choose(p.tools()[p.tool].ID)
	}
	return response{}
}

func (p *instancesPanel) pressOnDetails(key string) response {
	switch key {
	case "up":
		p.focusButton(p.button - 1)
	case "down":
		p.focusButton(p.button + 1)
	case "left":
		p.area = libraryArea
	case "enter":
		if buttons := p.buttons(); len(buttons) > 0 {
			return p.choose(buttons[p.button].ID)
		}
	}
	return response{}
}

func (p *instancesPanel) moveBy(items int) {
	p.cursor.MoveBy(items, len(p.instances))
}

func (p *instancesPanel) click(target widget.Target) response {
	switch target.ID {
	case areaTarget:
		p.area = target.Index
		return response{}
	case instanceList:
		p.area = libraryArea
		p.cursor.MoveTo(target.Index, len(p.instances))
		return response{}
	}
	return p.choose(target.ID)
}

// doubleClick opens an instance, as in any file manager.
func (p *instancesPanel) doubleClick(target widget.Target) response {
	if target.ID != instanceList {
		return p.click(target)
	}
	p.cursor.MoveTo(target.Index, len(p.instances))
	return p.choose(openButton)
}

func (p *instancesPanel) choose(button string) response {
	// The keys work without the buttons.
	if p.waits && (button == playButton || button == activateButton) {
		button = folderButton
	}
	switch button {
	case folderButton:
		return response{operation: p.run.changeFolder}
	case createButton:
		return response{overlay: newInstanceForm(p.text, p.run)}
	case captureButton:
		return response{operation: p.run.findInMinecraft}
	case importFileButton:
		return response{overlay: newPackFileForm(p.text, p.run, "")}
	case findPackButton:
		return response{effect: browse(browseRequested{kind: addon.Modpack})}
	case orderButton:
		return p.order.pick(p.reorder)
	}
	selected := p.selected().Name
	if selected == "" {
		return response{}
	}
	switch button {
	case openButton:
		return response{effect: openInstance(selected)}
	case playButton:
		return response{operation: p.run.play(selected)}
	case activateButton:
		return response{operation: p.run.activate(selected)}
	case deactivateButton:
		return response{operation: p.run.deactivate}
	case removeButton:
		return response{operation: p.run.remove(selected)}
	}
	return response{}
}
