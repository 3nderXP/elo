package tui

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	kindTab       = "kind"
	searchField   = "search"
	targetField   = "target"
	providerField = "provider"
	resultRow     = "result"

	installButton    = "install"
	fromPackButton   = "from-pack"
	addModpackButton = "add-modpack"
	seeButton        = "see"

	resultsByPage = 20
	// The next page is asked before the user gets to the end of this one.
	rowsBeforeNextPage = 5
)

var kinds = []addon.Type{addon.Mod, addon.ResourcePack, addon.Shader, addon.Modpack}

// searchPage searches a provider. The kinds are tabs, the filters are above the results, and the
// chosen result is beside them.
type searchPage struct {
	*board
	run       operations
	query     *textField
	kind      addon.Type
	target    instance.Name // empty for any version
	provider  int
	providers []string // the ones with modpacks
	instances []listedInstance

	requested addon.Search
	requests  int // only the answer of the last one counts
	loading   bool
	problem   string
	results   []addon.Result
	// answered counts what the provider sent. The results may also have what Elo recommends.
	answered int
	total    int

	order       sorter[addon.Result]
	preferences func() settings.Preferences
	prospects   prospects
}

func newSearchPage(s *board, run operations, preferences func() settings.Preferences) *searchPage {
	made := &searchPage{
		board: s, run: run, query: newTextField(description{name: s.text.Browser.Search}, ""), kind: kinds[s.list(kindTab).chosen()],
		providers: run.core.Addons.Providers().NamesFor(addon.Modpack), order: resultSorter(s.text.Sorting), preferences: preferences,
		prospects: newProspects(),
	}
	preferred, _ := run.core.Addons.PreferredProvider()
	made.provider = max(0, slices.Index(made.providers, preferred))
	made.order.use(preferences().SearchOrder)
	return made
}

func (p *searchPage) show(data loaded) {
	p.instances = data.instances
	if _, exists := p.chosenTarget(); !exists {
		p.target = ""
	}
}

func (p *searchPage) chosenTarget() (listedInstance, bool) {
	at := slices.IndexFunc(p.instances, func(listed listedInstance) bool { return listed.Name == p.target })
	if at < 0 {
		return listedInstance{}, false
	}
	return p.instances[at], true
}

func (p *searchPage) targetName() instance.Name { return p.target }

// has tells whether the chosen instance already has a result.
func (p *searchPage) has(result addon.Result) bool {
	target, _ := p.chosenTarget()
	return target.addons[result.Key]
}

func (p *searchPage) hasStarted() bool { return p.requests > 0 }

func (p *searchPage) offersProviders() bool {
	return p.kind == addon.Modpack && len(p.providers) > 1
}

// chosenProvider is empty for the preferred one.
func (p *searchPage) chosenProvider() string {
	if !p.offersProviders() {
		return ""
	}
	return p.providers[p.provider]
}

// open prepares the search for an instance, and shows what is popular.
func (p *searchPage) open(wanted browseRequested) tea.Cmd {
	p.target = wanted.target
	if at := slices.Index(kinds, wanted.kind); at >= 0 {
		p.kind = wanted.kind
		p.list(kindTab).choose(at)
	}
	return p.search()
}

func (p *searchPage) search() tea.Cmd {
	p.results, p.answered, p.total, p.problem = nil, 0, 0, ""
	p.list(resultRow).cursor = widget.Cursor{}
	return p.request(addon.Search{
		Text: p.query.value(), Type: p.kind, Instance: p.target, AnyVersion: p.target == "", Limit: resultsByPage,
		Order: addon.SearchOrder(p.order.id()), Provider: p.chosenProvider(),
	})
}

func (p *searchPage) reorder() response {
	chosen := p.preferences()
	chosen.SearchOrder = p.order.id()
	return response{effect: tea.Batch(p.search(), prefer(chosen).effect)}
}

func (p *searchPage) request(search addon.Search) tea.Cmd {
	p.requests++
	p.requested, p.loading = search, true
	return p.run.search(p.requests, search)
}

// receive returns a problem that would hide results if it were shown in their place.
func (p *searchPage) receive(answer found) (problem string) {
	if answer.request != p.requests {
		return ""
	}
	p.loading, p.problem = false, ""
	if answer.problem == nil {
		p.add(answer)
		p.goToResults()
		return ""
	}
	problem = explain.Error(answer.problem, p.text)
	if len(p.results) > 0 {
		return problem
	}
	p.problem = problem
	return ""
}

// add leaves out what is already in the list, because something recommended may also be popular.
func (p *searchPage) add(answer found) {
	p.answered += len(answer.page.Results)
	p.total = answer.page.Total
	for _, result := range answer.results() {
		isListed := slices.ContainsFunc(p.results, func(listed addon.Result) bool { return listed.Key == result.Key })
		if !isListed {
			p.results = append(p.results, result)
		}
	}
}

func (p *searchPage) isRecommended(result addon.Result) bool {
	return p.run.core.Recommended.Has(result.Key)
}

// goToResults follows a search that was typed, unless the user went on typing.
func (p *searchPage) goToResults() {
	hasTyped := p.requested.Text != "" && p.query.value() == p.requested.Text
	if hasTyped && p.focus.id == searchField && len(p.results) > 0 {
		p.focus = spot{id: resultRow}
	}
}

func (p *searchPage) nextPage() tea.Cmd {
	cursor := &p.list(resultRow).cursor
	if p.loading || p.answered >= p.total || max(cursor.Position(), cursor.End()) < len(p.results)-rowsBeforeNextPage {
		return nil
	}
	next := p.requested
	next.Offset = p.answered
	return p.request(next)
}

// goesOnAfter also counts a page that failed, which is asked for again.
func (p *searchPage) goesOnAfter(at spot) bool { return at.id == resultRow && p.answered < p.total }

func (p *searchPage) tabs() (id string, parts []slot) {
	text := p.text.Browser
	return kindTab, []slot{
		{symbol: addonsSymbol, label: text.Mods}, {symbol: resourceSymbol, label: text.ResourcePacks},
		{symbol: shaderSymbol, label: text.Shaders}, {symbol: blockSymbol, label: text.Modpacks},
	}
}

func (p *searchPage) first() spot { return spot{id: searchField} }

func (p *searchPage) keys() map[string]spot { return map[string]spot{"s": {id: sortButton}} }

func (p *searchPage) fieldAt(at spot) *textField {
	if at.id != searchField {
		return nil
	}
	return p.query
}

// focused searches again as soon as another tab has the focus.
func (p *searchPage) focused(at spot) tea.Cmd {
	if chosen := kinds[p.list(kindTab).chosen()]; chosen != p.kind {
		p.kind = chosen
		return p.search()
	}
	if at.id == resultRow {
		return tea.Batch(p.nextPage(), p.watch())
	}
	return nil
}

func (p *searchPage) wheeled() tea.Cmd { return tea.Batch(p.nextPage(), p.watch()) }

func (p *searchPage) choiceAt(at spot) (choice, bool) {
	switch at.id {
	case sortButton:
		return p.order.choice(p.reorder), true
	case targetField:
		return p.targets(), true
	case providerField:
		return p.offered(), true
	}
	return choice{}, false
}

// targets starts with no instance, for who only wants to look around.
func (p *searchPage) targets() choice {
	options := []string{p.text.Browser.AnyVersion}
	chosen := 0
	for i, listed := range p.instances {
		options = append(options, targetLabel(listed))
		if listed.Name == p.target {
			chosen = i + 1
		}
	}
	return choice{options: options, chosen: chosen, choose: func(position int) response {
		p.target = ""
		if position > 0 {
			p.target = p.instances[position-1].Name
		}
		return response{effect: p.search()}
	}}
}

// targetLabel marks the instance that the game is using.
func targetLabel(listed listedInstance) string {
	if listed.Active {
		return activateSymbol + " " + string(listed.Name)
	}
	return string(listed.Name)
}

func (p *searchPage) offered() choice {
	known, options := p.run.core.Addons.Providers(), make([]string, len(p.providers))
	for i, name := range p.providers {
		options[i] = known[name].About().Title
	}
	return choice{options: options, chosen: p.provider, choose: func(position int) response {
		p.provider = position
		return response{effect: p.search()}
	}}
}

func (p *searchPage) selected() (addon.Result, bool) {
	if len(p.results) == 0 {
		return addon.Result{}, false
	}
	return p.results[max(0, min(p.list(resultRow).chosen(), len(p.results)-1))], true
}

func (p *searchPage) buttons() []button {
	text := p.text.Browser
	if p.kind == addon.Modpack {
		buttons := []button{{id: fromPackButton, symbol: createSymbol, label: text.NewInstance, weight: primary}}
		if p.target != "" {
			buttons = append(buttons, button{id: addModpackButton, symbol: fileSymbol, label: text.AddHere})
		}
		return buttons
	}
	if p.target == "" {
		return nil
	}
	if selected, found := p.selected(); found && p.has(selected) {
		return []button{{id: seeButton, symbol: openSymbol, label: p.text.Pages.SeeInstance}}
	}
	return []button{{id: installButton, symbol: fileSymbol, label: text.Install, weight: primary}}
}

func (p *searchPage) tip(at spot) tip {
	if at.id == relationRow {
		return tip{p.text.Workshop.Relations, p.text.Tips.Companions}
	}
	if selected, found := p.selected(); found && at.id == resultRow && p.isRecommended(selected) {
		return tip{p.text.Browser.RecommendedByElo, p.text.Tips.Recommended}
	}
	return tipOf(p.buttons(), at, map[string]string{fromPackButton: p.text.Tips.NewInstance, addModpackButton: p.text.Tips.AddHere})
}

func (p *searchPage) use(at spot) response {
	if at.id == searchField {
		return response{effect: p.search()}
	}
	selected, found := p.selected()
	if !found {
		return response{}
	}
	switch at.id {
	case resultRow:
		return p.goToResult()
	case relationRow:
		return p.lookFor(at.index)
	case seeButton:
		return response{effect: func() tea.Msg { return instanceChosen{name: p.target, key: selected.Key} }}
	case installButton:
		return installOrAsk(p.text, p.run, addon.Order{Instance: p.target, Addon: selected.ID}, selected.Type)
	case fromPackButton:
		return response{overlay: newImportForm(p.text, p.run, selected)}
	case addModpackButton:
		return response{operation: p.run.addPack(p.target, sourceOf(selected))}
	case albumButton:
		return p.openAlbum(selected)
	}
	return response{}
}

// openAlbum has the button to install below the pictures, for who liked them.
func (p *searchPage) openAlbum(selected addon.Result) response {
	answer := p.albums.open(selected.Key, selected.Name)
	if buttons := p.buttons(); len(buttons) > 0 {
		opened := answer.overlay.(*albumWindow)
		opened.main, opened.act = &buttons[0], p.use
	}
	return answer
}

// goToResult goes on to what can be done with the result, or to who will receive it.
func (p *searchPage) goToResult() response {
	next := spot{id: targetField}
	if buttons := p.buttons(); len(buttons) > 0 {
		next.id = buttons[0].id
	}
	if !p.isNarrow() {
		return response{focus: next}
	}
	return response{overlay: &aloneWindow{
		heading: p.text.Workshop.Selected, start: next, act: p.use,
		subject: func(b brush, size image.Point) subject {
			selected, _ := p.selected()
			return p.subjectOf(b, selected, size)
		},
	}}
}

func (p *searchPage) draw(b brush, size image.Point) widget.Block {
	filters := p.drawFilters(b, size)
	height := size.Y - sizeOf(filters).Y
	if size.X < narrow {
		return widget.Stack(filters, p.drawResults(b, image.Pt(size.X, height)))
	}
	side := sideWidth(size.X)
	return widget.Stack(filters, widget.Row(gutter,
		p.drawResults(b, image.Pt(size.X-side-gutter, height)),
		p.drawResult(b, image.Pt(side, height)),
	))
}

// drawFilters has fields that look like the wells, because they receive something, and how the
// results are sorted. The fields go below the search where they do not fit beside it.
func (p *searchPage) drawFilters(b brush, size image.Point) widget.Block {
	const targetWidth, providerWidth, leastSearch, enoughRows = 34, 26, 30, 14
	target := func(width int) widget.Block {
		name := p.text.Browser.AnyVersion
		if chosen, exists := p.chosenTarget(); exists {
			name = targetLabel(chosen)
		}
		return b.choiceField(spot{id: targetField}, p.text.Browser.Target, name, width)
	}
	provider := func(width int) widget.Block {
		offered := p.offered()
		return b.choiceField(spot{id: providerField}, p.text.Browser.Provider, offered.options[offered.chosen], width)
	}
	free := size.X - targetWidth - gutter
	switch {
	case !p.offersProviders() && free >= leastSearch:
		return widget.Row(gutter, p.drawQuery(b, free), target(targetWidth))
	case free-providerWidth-gutter >= leastSearch:
		return widget.Row(gutter, p.drawQuery(b, free-providerWidth-gutter), provider(providerWidth), target(targetWidth))
	}
	below := target(size.X)
	if p.offersProviders() {
		half := (size.X - gutter) / 2
		below = widget.Row(gutter, provider(half), target(size.X-half-gutter))
	}
	if size.Y < enoughRows {
		below = withoutTop(below)
	}
	return widget.Stack(p.drawQuery(b, size.X), below)
}

// drawQuery is the search, with the button that sorts what it finds.
func (p *searchPage) drawQuery(b brush, width int) widget.Block {
	const leastField = 40
	sorter := p.order.button()
	if width-sorter.natural()-buttonGap < leastField {
		sorter.label = ""
	}
	order := b.button(sorter)
	return widget.Row(buttonGap, p.drawField(b, width-sizeOf(order).X-buttonGap), order)
}

func (p *searchPage) drawField(b brush, width int) widget.Block {
	const around = 8
	at := spot{id: searchField}
	found := ""
	if p.total > 0 {
		found = b.quiet(p.text.Pages.Found(p.total))
	}
	typed := p.query.shown(b, width-around, b.focus == at)
	if p.query.value() == "" {
		typed += b.quiet(p.text.Pages.SearchHere)
	}
	if widget.WidthOf(typed)+widget.WidthOf(found)+around > width {
		found = ""
	}
	return b.field(at, searchSymbol+" "+typed, found, width)
}

func (p *searchPage) drawResults(b brush, size image.Point) widget.Block {
	space := inside(size)
	if notice := p.notice(b, space); notice != "" {
		return b.wellOf(widget.Text("\n"+notice), size)
	}
	icon := p.listIcon(space.Y)
	return b.wellOf(p.rows(b, resultRow, space, len(p.results), icon.Y, p.resultRow(b, icon)), size)
}

// notice explains why there are no results to show.
func (p *searchPage) notice(b brush, space image.Point) string {
	shown := func(words string) string { return wrap(words, space.X, space.Y-1) }
	switch {
	case p.problem != "":
		return ink(b.Alert).Render(shown(p.problem))
	case len(p.results) > 0:
		return ""
	case p.loading:
		return b.quiet(shown(p.text.Browser.Searching))
	}
	return b.quiet(shown(p.text.Addons.NoneFound))
}

func (p *searchPage) resultRow(b brush, iconSize image.Point) rowDrawing {
	return func(index, width int, isChosen bool) []string {
		shown, face, name := p.results[index], b.well, b.title
		if isChosen {
			face, name = b.lifted, b.subject
		}
		detail := p.detail(b, shown)
		icon := p.small(portraitOfResult(shown), iconSize, face)
		space := width
		if icon.Text != "" {
			space -= sizeOf(icon).X + gutter
		}
		about := b.quiet(wrap(shown.Description, space, iconSize.Y-1))
		words := widget.Text(between(name(shown.Name), detail, space) + "\n" + about)
		return strings.Split(withIcon(icon, gutter, words).Text, "\n")
	}
}

func (p *searchPage) detail(b brush, shown addon.Result) string {
	switch {
	case p.has(shown):
		return b.done(p.text.Browser.AlreadyInstalled)
	case p.isRecommended(shown):
		return ink(b.Structure).Render(recommendedSymbol + " " + p.text.Browser.Recommended)
	}
	return b.quiet(fileSymbol + " " + compact(shown.Downloads))
}

func portraitOfResult(shown addon.Result) portrait { return portrait{key: shown.Key, kind: shown.Type} }

func (p *searchPage) drawResult(b brush, size image.Point) widget.Block {
	selected, found := p.selected()
	if !found {
		return b.wellOf(widget.Text(b.heading(p.text.Workshop.Selected)), size)
	}
	space := inside(size)
	return b.wellOf(p.drawSubject(b, p.subjectOf(b, selected, space), space), size)
}

func (p *searchPage) subjectOf(b brush, shown addon.Result, space image.Point) subject {
	text := p.text.Browser
	lines := []string{b.quiet(kindName(shown.Type, p.text)), b.quiet(text.Downloads(compact(shown.Downloads)))}
	if p.isRecommended(shown) {
		lines = append(lines, ink(b.Structure).Render(recommendedSymbol+" "+text.RecommendedByElo))
	}
	if p.has(shown) {
		lines = append(lines, b.done(text.AlreadyInstalled))
	}
	actions := b.withAlbum(p.albums.has(shown.Key), space, p.buttons()...)
	if len(p.buttons()) == 0 {
		const lines = 3
		why := widget.Text(ink(b.Structure).Render(wrap(text.ChooseTarget, space.X, lines)))
		actions = stacked(why, actions)
	}
	return p.relate(subject{portrait: portraitOfResult(shown), name: shown.Name, about: cmp.Or(shown.Description, "-"), lines: lines, actions: actions})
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
