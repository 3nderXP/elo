package tui

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	tea "charm.land/bubbletea/v2"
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
	resultList  = "results"
	filterField = "filter"

	installButton    = "install"
	importButton     = "import"
	addModpackButton = "add-modpack"

	resultsByPage = 20
	// The next page is asked before the user gets to the end of this one.
	rowsBeforeNextPage = 5

	filterHeight = 3
	targetWidth  = 34
	resultIcon   = 6 // rows
)

// Areas of the search that take the focus.
const (
	kindArea = iota
	textArea
	targetArea
	resultsArea
	browserAreas
)

var kinds = []addon.Type{addon.Mod, addon.ResourcePack, addon.Shader, addon.Modpack}

// browserPanel searches the provider. The kinds are tabs, the filters are above the results, and the
// selected result is beside them.
type browserPanel struct {
	text      i18n.Messages
	run       operations
	icons     *icons
	query     *textField
	kind      *choiceField
	target    *choiceField // the first option is no instance
	instances []instance.Name
	installed map[instance.Name]map[addon.Key]bool
	area      int

	requested addon.Search
	requests  int // only the answer of the last one counts
	loading   bool
	problem   string
	results   []addon.Result
	total     int
	cursor    widget.Cursor
	button    int

	order       sorter[addon.Result]
	preferences func() settings.Preferences
}

func newBrowserPanel(text i18n.Messages, run operations, icons *icons, preferences func() settings.Preferences) *browserPanel {
	labels := text.Browser
	panel := &browserPanel{
		icons:  icons,
		text:   text,
		run:    run,
		query:  newTextField(description{name: labels.Search}, ""),
		kind:   &choiceField{description: description{name: labels.Kind}, options: []string{labels.Mods, labels.ResourcePacks, labels.Shaders, labels.Modpacks}},
		target: &choiceField{description: description{name: labels.Target}, options: []string{labels.AnyVersion}},

		order:       resultSorter(text.Sorting),
		preferences: preferences,
	}
	panel.order.use(preferences().SearchOrder)
	panel.focus(textArea)
	return panel
}

func (p *browserPanel) show(data loaded) {
	chosen := p.targetName()
	p.instances, p.installed = nil, map[instance.Name]map[addon.Key]bool{}
	for _, listed := range data.instances {
		p.instances = append(p.instances, listed.Name)
		p.installed[listed.Name] = listed.addons
	}
	p.target.options = []string{p.text.Browser.AnyVersion}
	for _, name := range p.instances {
		p.target.options = append(p.target.options, string(name))
	}
	p.chooseTarget(chosen)
	p.focusButton(p.button)
}

func (p *browserPanel) targetName() instance.Name {
	if p.target.chosen == 0 {
		return ""
	}
	return p.instances[p.target.chosen-1]
}

// has tells whether the chosen instance already has a result.
func (p *browserPanel) has(result addon.Result) bool { return p.installed[p.targetName()][result.Key] }

// detailOf shows what matters most about a result.
func (p *browserPanel) detailOf(result addon.Result) string {
	if p.has(result) {
		return acceptSymbol + " " + p.text.Browser.AlreadyInstalled
	}
	return compact(result.Downloads)
}

func (p *browserPanel) chooseTarget(name instance.Name) {
	p.target.chosen = slices.Index(p.instances, name) + 1
}

func (p *browserPanel) chosenKind() addon.Type { return kinds[p.kind.chosen] }

// open prepares the search for an instance, and shows what is popular.
func (p *browserPanel) open(wanted browseRequested) tea.Cmd {
	p.chooseTarget(wanted.target)
	if kind := slices.Index(kinds, wanted.kind); kind >= 0 {
		p.kind.chosen = kind
	}
	p.focus(textArea)
	return p.search()
}

func (p *browserPanel) search() tea.Cmd {
	p.results, p.total, p.problem = nil, 0, ""
	p.cursor, p.button = widget.Cursor{}, 0
	target := p.targetName()
	return p.request(addon.Search{
		Text: p.query.value(), Type: p.chosenKind(), Instance: target, AnyVersion: target == "", Limit: resultsByPage,
		Order: addon.SearchOrder(p.order.id()),
	})
}

func (p *browserPanel) reorder() response {
	chosen := p.preferences()
	chosen.SearchOrder = p.order.id()
	return response{effect: tea.Batch(p.search(), prefer(chosen).effect)}
}

func (p *browserPanel) request(search addon.Search) tea.Cmd {
	p.requests++
	p.requested, p.loading = search, true
	return p.run.search(p.requests, search)
}

// receive returns a problem that would hide results if it were shown in their place.
func (p *browserPanel) receive(answer found) (problem string) {
	if answer.request != p.requests {
		return ""
	}
	p.loading, p.problem = false, ""
	if answer.problem == nil {
		p.results = append(p.results, answer.page.Results...)
		p.total = answer.page.Total
		return ""
	}
	problem = explain.Error(answer.problem, p.text)
	if len(p.results) > 0 {
		return problem
	}
	p.problem = problem
	return ""
}

func (p *browserPanel) nextPage() tea.Cmd {
	if p.loading || len(p.results) >= p.total || max(p.cursor.Position(), p.cursor.End()) < len(p.results)-rowsBeforeNextPage {
		return nil
	}
	next := p.requested
	next.Offset = len(p.results)
	return p.request(next)
}

func (p *browserPanel) focus(area int) {
	p.area = area
	p.query.setFocus(area == textArea)
}

func (p *browserPanel) areas() (focused, total int) { return p.area, browserAreas }

func (p *browserPanel) tip() tip {
	switch p.area {
	case textArea, kindArea, targetArea:
		return tip{}
	}
	return tipOfButton(p.buttons(), p.button, map[string]string{
		importButton: p.text.Tips.NewInstance, addModpackButton: p.text.Tips.AddHere,
	})
}

func (p *browserPanel) isTyping() bool { return p.area == textArea }

func (p *browserPanel) write(message tea.Msg) tea.Cmd { return p.query.update(message) }

func (p *browserPanel) selected() (addon.Result, bool) {
	if len(p.results) == 0 {
		return addon.Result{}, false
	}
	return p.results[p.cursor.Position()], true
}

func (p *browserPanel) buttons() []widget.Button {
	text, target := p.text.Browser, p.targetName()
	var buttons []widget.Button
	if p.chosenKind() == addon.Modpack {
		buttons = append(buttons, widget.Button{ID: importButton, Symbol: createSymbol, Label: text.NewInstance})
		if target != "" {
			buttons = append(buttons, widget.Button{ID: addModpackButton, Symbol: fileSymbol, Label: text.AddHere})
		}
		return buttons
	}
	if target == "" {
		return nil
	}
	if selected, found := p.selected(); found && p.has(selected) {
		return []widget.Button{{ID: installButton, Symbol: acceptSymbol, Label: text.AlreadyInstalled}}
	}
	return []widget.Button{{ID: installButton, Symbol: fileSymbol, Label: text.Install}}
}

func (p *browserPanel) draw(palette theme.Palette, size image.Point, focused bool) widget.Block {
	const gap = 1
	target := min(targetWidth, size.X/2)
	filters := widget.Stack(
		p.kindTabs().Draw(palette, size.X, focused && p.area == kindArea),
		widget.Row(gap,
			p.drawFilter(palette, textArea, p.query, size.X-target-gap, focused),
			p.drawFilter(palette, targetArea, p.target, target, focused)),
	)
	below := max(0, size.Y-lipgloss.Height(filters.Text))
	if size.X < widthForAreas {
		return widget.Stack(filters, p.drawResults(palette, image.Pt(size.X, below), focused, true))
	}
	results := (size.X - gap) * 11 / 20
	return widget.Stack(filters, widget.Row(gap,
		p.drawResults(palette, image.Pt(results, below), focused, false),
		p.drawSelected(palette, image.Pt(size.X-results-gap, below), focused)))
}

func (p *browserPanel) kindTabs() widget.Tabs {
	symbols := map[addon.Type]string{addon.Mod: addonsSymbol, addon.ResourcePack: resourceSymbol, addon.Shader: shaderSymbol, addon.Modpack: blockSymbol}
	tabs := widget.Tabs{Chosen: p.kind.chosen}
	for i, kind := range kinds {
		tabs.Items = append(tabs.Items, widget.TabItem{Symbol: symbols[kind], Label: p.kind.options[i]})
	}
	return tabs
}

func (p *browserPanel) drawFilter(palette theme.Palette, index int, filter field, width int, focused bool) widget.Block {
	area := widget.Area{Title: filter.label(), Size: image.Pt(width, filterHeight), Focused: focused && p.area == index}
	space := area.ContentSize()
	return area.Draw(palette, widget.Block{
		Text:    filter.draw(palette, space.X),
		Targets: []widget.Target{{ID: filterField, Index: index, Area: image.Rectangle{Max: space}}},
	})
}

func (p *browserPanel) drawResults(palette theme.Palette, size image.Point, focused, withButtons bool) widget.Block {
	focused = focused && p.area == resultsArea
	area := widget.Area{
		ID: areaTarget, Index: resultsArea,
		Title: p.text.Browser.Results(len(p.results), p.total), Size: size, Focused: focused,
		Corner: p.order.corner(),
	}
	space := area.ContentSize()
	if notice, style := p.notice(palette); notice != "" {
		return area.Draw(palette, widget.Text(style.Width(space.X).Render(notice)))
	}
	buttons := widget.Text("")
	if withButtons {
		buttons = p.drawButtons(palette, widget.Flat, space.X, focused)
		space.Y = max(0, space.Y-lipgloss.Height(buttons.Text)-1)
	}
	content := p.drawList(palette, space, focused)
	if withButtons {
		content = aboveButtons(content, buttons, area.ContentSize().Y)
	}
	return area.Draw(palette, content)
}

func (p *browserPanel) drawList(palette theme.Palette, size image.Point, focused bool) widget.Block {
	if cards, fits := p.icons.cards(resultList, size.Y, resultIcon); fits {
		return p.drawCards(palette, cards, size, focused)
	}
	list := widget.List{ID: resultList, Cursor: &p.cursor}
	for _, result := range p.results {
		list.Items = append(list.Items, widget.Item{Title: result.Name, Detail: p.detailOf(result)})
	}
	return list.Draw(palette, size, focused)
}

func (p *browserPanel) drawCards(palette theme.Palette, cards widget.Cards, size image.Point, focused bool) widget.Block {
	cards.Cursor = &p.cursor
	for _, result := range p.results {
		cards.Items = append(cards.Items, widget.Card{
			Picture: p.icons.picture(palette, portrait{key: result.Key, kind: result.Type}, cards.Picture),
			Title:   result.Name,
			Detail:  p.detailOf(result),
			Text:    result.Description,
		})
	}
	return cards.Draw(palette, size, focused)
}

// notice explains why there are no results to show.
func (p *browserPanel) notice(palette theme.Palette) (string, lipgloss.Style) {
	style := lipgloss.NewStyle().Foreground(palette.Muted)
	switch {
	case p.problem != "":
		return p.problem, style.Foreground(palette.Alert)
	case len(p.results) > 0:
		return "", style
	case p.loading:
		return p.text.Browser.Searching, style
	}
	return p.text.Addons.NoneFound, style
}

func (p *browserPanel) drawSelected(palette theme.Palette, size image.Point, focused bool) widget.Block {
	selected, found := p.selected()
	area := widget.Area{Title: cmp.Or(selected.Name, p.text.Workshop.Selected), Size: size}
	if !found {
		return area.Draw(palette, widget.Text(""))
	}
	space := area.ContentSize()
	buttons := widget.Text(lipgloss.NewStyle().Foreground(palette.Structure).Width(space.X).Render(p.text.Browser.ChooseTarget))
	if len(p.buttons()) > 0 {
		buttons = p.drawButtons(palette, shapeForTools(size.Y), space.X, focused && p.area == resultsArea)
	}
	muted := lipgloss.NewStyle().Foreground(palette.Muted)
	content := widget.Stack(
		widget.Text(muted.Render(p.text.Browser.Downloads(compact(selected.Downloads)))),
		widget.Text(""),
		widget.Text(lipgloss.NewStyle().Width(space.X).Render(selected.Description)),
	)
	const gaps = 2
	free := image.Pt(space.X, space.Y-lipgloss.Height(content.Text)-lipgloss.Height(buttons.Text)-gaps)
	if icon, fits := p.icons.largest(free); fits {
		picture := p.icons.draw(palette, portrait{key: selected.Key, kind: selected.Type}, icon)
		content = widget.Stack(widget.Centered(space.X, picture), widget.Text(""), content)
	}
	return area.Draw(palette, aboveButtons(content, buttons, space.Y))
}

func (p *browserPanel) drawButtons(palette theme.Palette, shape widget.Shape, width int, focused bool) widget.Block {
	position := -1
	if focused {
		position = p.button
	}
	return actionButtons(palette, shape, width, position, p.buttons()...)
}

func (p *browserPanel) press(key string) response {
	if key == "s" {
		return p.order.pick(p.reorder)
	}
	if p.area != resultsArea {
		return p.pressOnFilter(key)
	}
	if rows, vertical := rowsOf(key); vertical {
		if rows < 0 && p.cursor.Position() == 0 {
			p.focus(textArea)
			return response{}
		}
		p.cursor.MoveBy(rows, len(p.results))
		return response{effect: p.nextPage()}
	}
	switch key {
	case "left":
		p.focusButton(p.button - 1)
	case "right":
		p.focusButton(p.button + 1)
	case "enter":
		if buttons := p.buttons(); len(buttons) > 0 {
			return p.choose(buttons[p.button].ID)
		}
	}
	return response{}
}

func (p *browserPanel) pressOnFilter(key string) response {
	switch key {
	case "enter":
		if p.area == targetArea {
			return p.pickTarget()
		}
		p.focus(resultsArea)
		return response{effect: p.search()}
	case "down":
		p.focus(resultsArea)
	case "left", "right":
		return response{effect: p.change(key)}
	}
	return response{}
}

// pickTarget shows every instance, because going through many of them is slow.
func (p *browserPanel) pickTarget() response {
	return response{overlay: newPicker(p.text.Browser.Target, p.target.options, p.target.chosen, func(position int) response {
		p.target.chosen = position
		return response{effect: p.search()}
	})}
}

// change picks another option of a filter and searches again.
func (p *browserPanel) change(key string) tea.Cmd {
	filter := map[int]*choiceField{kindArea: p.kind, targetArea: p.target}[p.area]
	if filter == nil {
		return nil
	}
	filter.move(key)
	return p.search()
}

func (p *browserPanel) focusButton(position int) {
	p.button = max(0, min(position, len(p.buttons())-1))
}

func (p *browserPanel) click(target widget.Target) response {
	switch target.ID {
	case filterField:
		p.focus(target.Index)
		if target.Index == targetArea {
			return p.pickTarget()
		}
		return response{}
	case widget.Tab:
		p.focus(kindArea)
		p.kind.chosen = target.Index
		return response{effect: p.search()}
	case areaTarget:
		p.focus(target.Index)
		return response{}
	case orderButton:
		return p.order.pick(p.reorder)
	case resultList:
		p.focus(resultsArea)
		p.cursor.MoveTo(target.Index, len(p.results))
		return response{effect: p.nextPage()}
	}
	return p.choose(target.ID)
}

// doubleClick on a result does what its first button does.
func (p *browserPanel) doubleClick(target widget.Target) response {
	if target.ID != resultList {
		return p.click(target)
	}
	selection := p.click(target)
	if buttons := p.buttons(); len(buttons) > 0 {
		return p.choose(buttons[0].ID)
	}
	return selection
}

func (p *browserPanel) choose(button string) response {
	selected, found := p.selected()
	if !found {
		return response{}
	}
	switch button {
	case installButton:
		order := addon.Order{Instance: p.targetName(), Addon: selected.ID}
		if selected.Type == addon.Shader && p.has(selected) {
			// It is kept as it is, so there is no reason to ask for its mod again.
			order.Platform = addon.Iris
			return response{operation: p.run.install(order)}
		}
		return installOrAsk(p.text, p.run, order, selected.Type)
	case importButton:
		return response{overlay: newImportForm(p.text, p.run, selected)}
	case addModpackButton:
		return response{operation: p.run.addPack(p.targetName(), packSource{project: selected.ID, name: selected.Name})}
	}
	return response{}
}

// kindName calls a kind of addon by its name in the tabs.
func kindName(kind addon.Type, text i18n.Messages) string {
	labels := text.Browser
	return map[addon.Type]string{
		addon.Mod: labels.Mod, addon.ResourcePack: labels.ResourcePack, addon.Shader: labels.Shader, addon.Modpack: text.Modpacks.PackLabel,
	}[kind]
}

// compact shortens a large number, such as 12.3M.
func compact(number int) string {
	switch {
	case number >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(number)/1_000_000)
	case number >= 1_000:
		return fmt.Sprintf("%.1fk", float64(number)/1_000)
	}
	return fmt.Sprint(number)
}
